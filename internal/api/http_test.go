package api

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"syscall"
	"testing"
	"time"

	"ninecli/internal/config"
)

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestTransportErrorRetry(t *testing.T) {
	status := func(c *Client) (map[string]any, error) { return c.DesktopComponent("test-sn") }
	tests := []struct {
		name     string
		call     func(*Client) (map[string]any, error)
		firstErr error
		againErr error
		body     string
		wantErr  error
		attempts int
	}{
		{name: "encrypted query", call: status, firstErr: io.EOF, attempts: 2},
		{name: "passport query", call: (*Client).V5User, firstErr: fmt.Errorf("read response: %w", io.EOF), attempts: 2},
		{name: "retry also fails", call: status, firstErr: io.EOF, againErr: io.EOF, wantErr: io.EOF, attempts: 2},
		{name: "connection reset", call: status, firstErr: syscall.ECONNRESET, attempts: 2},
		{name: "truncated response body", call: status, body: "\x1f\x8b", wantErr: io.ErrUnexpectedEOF, attempts: 1},
		{name: "vehicle control", call: func(c *Client) (map[string]any, error) {
			return c.Control("bell", "test-sn")
		}, firstErr: io.EOF, wantErr: io.EOF, attempts: 1},
		{name: "send code", call: func(c *Client) (map[string]any, error) {
			return c.SendCode("86", "test-account")
		}, firstErr: io.EOF, wantErr: io.EOF, attempts: 1},
		{name: "password login", call: func(c *Client) (map[string]any, error) {
			return c.Login("86", "test-account", "test-password")
		}, firstErr: syscall.ECONNRESET, attempts: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New(DefaultHosts(), &config.Config{}, &config.Tokens{AccessToken: "test-token"})
			var attempts int
			var firstBody, firstRequestID string
			var firstDeadline time.Time
			c.HTTP.Transport = testTransport(func(req *http.Request) (*http.Response, error) {
				attempts++
				body, err := io.ReadAll(req.Body)
				_ = req.Body.Close()
				if err != nil || len(body) == 0 {
					t.Fatalf("request body = %q, err = %v", body, err)
				}
				deadline, ok := req.Context().Deadline()
				if !ok {
					t.Fatal("request has no deadline")
				}
				if attempts == 1 {
					firstBody, firstRequestID, firstDeadline = string(body), req.Header.Get("Request-Id"), deadline
					if tt.firstErr != nil {
						return nil, tt.firstErr
					}
				} else {
					if string(body) != firstBody || req.Header.Get("Request-Id") != firstRequestID {
						t.Error("retry changed the request body or Request-Id")
					}
					if !deadline.Equal(firstDeadline) {
						t.Error("retry changed the request deadline")
					}
					if tt.againErr != nil {
						return nil, tt.againErr
					}
				}

				header := make(http.Header)
				raw := `{"code":1}`
				if tt.body != "" {
					header.Set("Content-Encoding", "gzip")
					raw = tt.body
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body:       io.NopCloser(strings.NewReader(raw)),
				}, nil
			})
			got, err := tt.call(c)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && !IsSuccess(got) {
				t.Errorf("expected a successful response, got %v", got)
			}
			if attempts != tt.attempts {
				t.Errorf("attempts = %d, want %d", attempts, tt.attempts)
			}
		})
	}
}
