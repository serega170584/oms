package mountebank

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// ConfigureClient makes request to Mock-server:
// 1. Create initializes mock endpoint of mock server
// 2. Clear removes mock server.
type ConfigureClient struct {
	mbPort int
	scheme string
	host   string
	client *http.Client
}

func (c *ConfigureClient) buildURI() string {
	return fmt.Sprintf("%s://%s:%d", c.scheme, c.host, c.mbPort)
}

// NewConfigureClient creates new instance of ConfigureClient to Mock-server.
func NewConfigureClient(opts ...Params) *ConfigureClient {
	test := ConfigureClient{
		client: &http.Client{},
	}

	for _, opt := range opts {
		opt(&test)
	}

	return &test
}

// Clear removes mock server.
func (c *ConfigureClient) Clear(ejs *EJS) (err error) {
	endpoint := fmt.Sprintf("%s/imposters/%d", c.buildURI(), ejs.Port)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodDelete, endpoint, http.NoBody)
	if err != nil {
		return fmt.Errorf("Clear.http.NewRequest: %w", err)
	}

	res, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("Clear.client.Do: %w", err)
	}
	defer func() {
		//nolint:revive
		err_ := res.Body.Close()
		//nolint:revive
		if err_ != nil {
			//nolint:revive
			err = err_
		}
	}()

	if res.StatusCode != http.StatusOK {
		return ErrDeleted
	}

	_, err = io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("Clear.io.ReadAll: %w", err)
	}

	return nil
}

// Create initializes mock endpoint of mock server
//
//nolint:wrapcheck
func (c *ConfigureClient) Create(ejs *EJS) (err error) {
	bytes, err := ejs.Marshall()

	if err != nil {
		return err
	}

	payload := strings.NewReader(string(bytes))
	endpoint := fmt.Sprintf("%s/imposters", c.buildURI())

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, endpoint, payload)

	if err != nil {
		return err
	}

	req.Header.Add("Content-Type", "application/json")

	res, err := c.client.Do(req)
	defer func(body io.ReadCloser) {
		_ = body.Close()
	}(res.Body)

	if err != nil {
		return err
	}
	defer func() {
		//nolint:revive
		err_ := res.Body.Close()
		//nolint:revive
		if err_ != nil {
			//nolint:revive
			err = err_
		}
	}()

	if res.StatusCode != http.StatusCreated {
		body, rErr := io.ReadAll(res.Body)
		if rErr != nil {
			return fmt.Errorf("cannot parse mountebank response: %w", rErr)
		}

		return fmt.Errorf("%w: status: %q - %q, message: %s", ErrCreated, res.StatusCode, res.Status, body)
	}

	_, err = io.ReadAll(res.Body)

	if err != nil {
		return err
	}

	return nil
}
