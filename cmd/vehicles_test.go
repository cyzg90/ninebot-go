package cmd

import "testing"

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
