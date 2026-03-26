package metrics

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

var httpClientLabels = []string{"http_method", "http_host", "http_target", "http_status_code"}

func NewCamundaClientLabels(path string, req *http.Request, statusCode int) prometheus.Labels {
	return prometheus.Labels{
		httpClientLabels[0]: strings.ToLower(req.Method),
		httpClientLabels[1]: strings.ToLower(req.URL.Host),
		httpClientLabels[2]: path,
		httpClientLabels[3]: strings.ToLower(strconv.Itoa(statusCode)),
	}
}
