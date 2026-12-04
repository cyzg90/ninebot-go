package api

import (
	"context"
	"fmt"
	"net/http"
)

const (
	singleAttempt         = false
	retryOnTransportError = true
)

// send reads the response and, when enabled, retries the request once if the
// transport fails before returning a response.
func (c *Client) send(req *http.Request, retryTransportError bool) ([]byte, int, error) {
	if retryTransportError && c.HTTP.Timeout > 0 {
		ctx, cancel := context.WithTimeout(req.Context(), c.HTTP.Timeout)
		defer cancel()
		req = req.WithContext(ctx)
	}

	resp, err := c.HTTP.Do(req)
	if retryTransportError && err != nil && resp == nil && req.Context().Err() == nil {
		retry := req.Clone(req.Context())
		if req.Body != nil && req.Body != http.NoBody {
			if req.GetBody == nil {
				return nil, 0, err
			}
			body, bodyErr := req.GetBody()
			if bodyErr != nil {
				return nil, 0, fmt.Errorf("rebuild request body: %w", bodyErr)
			}
			retry.Body = body
		}
		resp, err = c.HTTP.Do(retry)
	}
	if err != nil {
		return nil, 0, err
	}

	raw, err := readMaybeGzip(resp)
	return raw, resp.StatusCode, err
}
