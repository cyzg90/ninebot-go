package api

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"ninecli/internal/config"
)

func TestVehicleStatusTimeoutAndFallback(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New(DefaultHosts(), &config.Config{}, &config.Tokens{})
		var calls []string
		c.HTTP.Transport = testTransport(func(r *http.Request) (*http.Response, error) {
			calls = append(calls, r.URL.String())
			if r.Method != "POST" || r.Header.Get("Business-Type") != "2" {
				t.Errorf("unexpected method or business type on %s", r.URL)
			}
			<-r.Context().Done()
			return nil, r.Context().Err()
		})
		start := time.Now()
		_, err := c.VehicleStatus(context.Background(), "SN")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got %v", err)
		}
		const path = "/vehicle/vehicle/vehicle-status"
		if len(calls) != 2 || calls[0] != c.Hosts.EbikeHost+path || calls[1] != c.Hosts.MotorHost+path {
			t.Fatalf("unexpected calls %v", calls)
		}
		if elapsed := time.Since(start); elapsed > 3*time.Second {
			t.Fatalf("slow fallback: %v", elapsed)
		}
	})
}
