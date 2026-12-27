package cmd

import (
	"bytes"
	"testing"
)

func TestStatusOutput(t *testing.T) {
	for _, tc := range []struct {
		name string
		data map[string]any
		line string
	}{
		{"zeros", map[string]any{"SQ": map[string]any{"GSM": 0, "GNSS": 19, "loc_delay_seconds": 85280}, "curspeed": 0}, "gsm=0   gnss=19   speed=0km/h   delay=85280s"},
		{"partial", map[string]any{"SQ": map[string]any{"GSM": 0}, "curspeed": 2.5}, "gsm=0   gnss=-   speed=2.5km/h   delay=-"},
		{"missing", nil, "gsm=-   gnss=-   speed=-   delay=-"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			obj := map[string]any{"ble_name": "A", "dump_energy": "74", "estimate_mileage": 23.4, "charging": 0, "pwr": 1}
			addTelemetry(obj, tc.data)
			for _, key := range []string{"gsm", "gnss", "speed", "delay"} {
				if v, ok := obj[key]; !ok || (tc.data == nil && v != nil) {
					t.Errorf("unexpected %s: %v, present=%t", key, v, ok)
				}
			}
			var buf bytes.Buffer
			writeStatus(&buf, "SN", obj)
			want := "SN «A»\n  battery=74%   range=23.4km   charging=0\n  " + tc.line + "\n  pwr=1\n"
			if buf.String() != want {
				t.Fatalf("got %q, want %q", buf.String(), want)
			}
		})
	}
}

func TestStatusRange(t *testing.T) {
	for _, tc := range []struct {
		obj  map[string]any
		want string
	}{
		{nil, "-"},
		{map[string]any{"range": 0, "estimate_mileage": 12}, "0km"},
		{map[string]any{"range": "23400"}, "23.4km"},
		{map[string]any{"estimate_mileage": "24.9"}, "24.9km"},
	} {
		if got := statusRange(tc.obj); got != tc.want {
			t.Errorf("got %s, want %s", got, tc.want)
		}
	}
}
