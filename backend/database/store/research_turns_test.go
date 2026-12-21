package store

import "testing"

func TestPayloadRevisionReadsTheTurnRevision(t *testing.T) {
	cases := []struct {
		name    string
		payload any
		want    int
	}{
		{"map with int", map[string]any{"revision": 2}, 2},
		{"map with float64", map[string]any{"revision": float64(3)}, 3},
		{"map with string", map[string]any{"revision": "4"}, 4},
		{"map without revision", map[string]any{"job_id": "x"}, 0},
		{"struct payload", struct {
			Revision int `json:"revision"`
		}{Revision: 5}, 5},
		{"nil", nil, 0},
	}
	for _, tc := range cases {
		if got := payloadRevision(tc.payload); got != tc.want {
			t.Errorf("%s: payloadRevision = %d, want %d", tc.name, got, tc.want)
		}
	}
}
