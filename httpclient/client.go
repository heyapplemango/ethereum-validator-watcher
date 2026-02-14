package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	log "github.com/sirupsen/logrus"
)

type HTTPClient struct {
	baseURL    string
	authToken  string
	logger     *log.Logger
	httpClient *http.Client
}

func NewHTTPClient(baseURL string, logger *log.Logger) *HTTPClient {
	return &HTTPClient{
		baseURL: baseURL,
		logger:  logger,
		httpClient: &http.Client{
			Timeout: time.Second * 120,
		},
	}
}

func (c *HTTPClient) SetAuthorizationToken(authToken string) {
	c.authToken = authToken
}

func (c *HTTPClient) buildURL(path string) string {
	endpointURL := c.baseURL + path
	if c.authToken != "" {
		endpointURL += "?apikey=" + c.authToken
	}
	return endpointURL
}

func (c *HTTPClient) doRequest(ctx context.Context, method, path string, body io.Reader) ([]byte, error) {
	endpointURL := c.buildURL(path)
	logger := c.logger.WithFields(log.Fields{
		"method": method,
		"url":    endpointURL,
	})

	req, err := http.NewRequestWithContext(ctx, method, endpointURL, body)
	if err != nil {
		logger.WithError(err).Error("failed to create request")
		return nil, fmt.Errorf("create request: %w", err)
	}

	if method == http.MethodPost {
		req.Header.Add("Content-Type", "application/json")
	}

	select {
	case <-ctx.Done():
		return nil, ErrRequestTimeout
	default:
		resp, err := c.httpClient.Do(req)
		if err != nil {
			logger.WithError(err).Error("failed to make request")
			return nil, fmt.Errorf("do request: %w", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			logger.WithError(err).Error("failed to read response body")
			return nil, fmt.Errorf("read response: %w", err)
		}

		if err := c.checkStatus(resp.StatusCode, body); err != nil {
			// 404 is expected for missed/orphaned slots - log at debug level
			if resp.StatusCode == 404 {
				logger.WithError(err).Debugf("http request not found (404) - likely missed/orphaned slot: %s", path)
			} else {
				logger.WithError(err).Errorf("http request failed, status: %d", resp.StatusCode)
			}
			return body, err
		}

		return body, nil
	}
}

func (c *HTTPClient) checkStatus(statusCode int, body []byte) error {
	if statusCode >= 200 && statusCode < 300 {
		return nil
	}
	return fmt.Errorf("%w: status %d, body: %s", ErrHTTPRequest, statusCode, string(body))
}

func (c *HTTPClient) Get(ctx context.Context, path string) ([]byte, error) {
	return c.doRequest(ctx, http.MethodGet, path, nil)
}

func (c *HTTPClient) Post(ctx context.Context, path string, data interface{}) ([]byte, error) {
	b, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("marshal data: %w", err)
	}
	return c.doRequest(ctx, http.MethodPost, path, bytes.NewBuffer(b))
}
