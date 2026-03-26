package interceptor

import (
	"errors"
	"fmt"
	"github.com/avast/retry-go"
	"net/http"
	"net/http/httputil"
	"oms_project/internal/pkg/camunda/metrics"
	"regexp"
	"strings"
	"time"

	camundaclientgo "github.com/citilinkru/camunda-client-go/v3"
)

const (
	MaxAttempts                 = uint(3)
	RequestRetryDelay           = 2 * time.Second
	CamundaRestFetchAndLockPath = "/engine-rest/external-task/fetchAndLock"
	codeStartFrom               = http.StatusInternalServerError
)

var (
	ErrNotFound       = camundaclientgo.ErrorNotFound
	ErrFourHundredths = errors.New("4** error")
	ErrFiveHundredths = errors.New("5** error")
)

var problemRegexp = regexp.MustCompile(`/engine-rest/external-task/(.*)/(.*)`)

type RoundTripper struct {
	Proxied http.RoundTripper
}

func (rt *RoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	urlPathModified := problemRegexp.ReplaceAllString(req.URL.Path, "/engine-rest/external-task/*/$2")

	var (
		resp       *http.Response
		multiError error
	)

	retryError := retry.Do(
		func() error {
			var err error

			// "копирование" Body чтобы не перетиралось при ретраи
			if req.GetBody != nil {
				bodyReadCloser, err := req.GetBody()
				if err != nil {
					multiError = errors.Join(multiError, fmt.Errorf("req.GetBody: %w", err))

					return multiError
				}

				req.Body = bodyReadCloser
			}

			startTime := time.Now()               // время перед началом запроса
			resp, err = rt.Proxied.RoundTrip(req) //nolint:bodyclose

			rt.pushMetrics(req, resp, startTime, urlPathModified)

			if err != nil {
				multiError = errors.Join(multiError, fmt.Errorf("camunda api request error: %w", err))

				return multiError
			}

			// retry only on 5** http status code and not for fetch or integration tests
			// https://github.com/citilinkru/camunda-client-go/blob/v3.5.0/processor/processor.go#L170 fetch has own retries
			if urlPathModified == CamundaRestFetchAndLockPath {
				return nil
			}

			// OMS-1629 ретраим 404 ответ от камунда сервера
			if resp.StatusCode == http.StatusNotFound {
				multiError = errors.Join(multiError, fmt.Errorf("message: %s; response code: %d : %w",
					rt.dumpResponseBody(resp), resp.StatusCode, ErrNotFound))

				return multiError
			}

			if resp.StatusCode >= codeStartFrom {
				multiError = errors.Join(multiError, fmt.Errorf("message: %s; response code: %d : %w",
					rt.dumpResponseBody(resp), resp.StatusCode, ErrFiveHundredths))

				return multiError
			}

			return nil
		},
		retry.Attempts(MaxAttempts),
		retry.Delay(RequestRetryDelay),
	)

	if retryError != nil {
		return nil, fmt.Errorf("retry do: %w", multiError)
	}

	// проблема в том, что при 4**, 5**, err == nil
	if resp.StatusCode >= http.StatusBadRequest && resp.StatusCode < http.StatusInternalServerError {
		return nil, errors.Join(multiError, fmt.Errorf("response code %d, message %s: %w",
			resp.StatusCode, rt.dumpResponseBody(resp), ErrFourHundredths))
	}

	return resp, nil
}

func (rt *RoundTripper) dumpResponseBody(req *http.Response) string {
	if req == nil {
		return ""
	}

	dump, err := httputil.DumpResponse(req, true)
	if err != nil {
		return fmt.Sprintf("httputil.DumpRequest error %v", err)
	}

	return rt.extractJSON(string(dump))
}

func (rt *RoundTripper) extractJSON(input string) string {
	start := strings.Index(input, "{")
	end := strings.LastIndex(input, "}")

	if start == -1 || end == -1 || start > end {
		return fmt.Sprintf("not find substring. raw string %s", input)
	}

	return fmt.Sprintf("response body %s", input[start:end+1])
}

func (rt *RoundTripper) pushMetrics(req *http.Request, resp *http.Response, startTime time.Time, urlPathModified string) {
	statusCode := http.StatusServiceUnavailable
	if resp != nil {
		statusCode = resp.StatusCode
	}

	metrics.GetCamundaMetrics().HTTPClientRequestsCamundaInc(
		metrics.NewCamundaClientLabels(
			urlPathModified,
			req,
			statusCode,
		),
		time.Since(startTime),
	)
}
