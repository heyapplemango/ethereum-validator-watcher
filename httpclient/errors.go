package httpclient

import "errors"

var (
	ErrRequestTimeout = errors.New("http request timeout")
	ErrHTTPRequest    = errors.New("http request failed")
)
