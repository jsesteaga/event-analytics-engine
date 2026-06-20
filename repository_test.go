package main

import (
	"testing"
	"time"
)

func TestParseOccurredAt(t *testing.T) {
	rfc, _ := time.Parse(time.RFC3339, "2026-03-02T10:00:00Z")
	cases := []struct {
		in   any
		want time.Time
	}{
		{"2026-03-02T10:00:00Z", rfc},
		{"2026-03-02 10:00:00 +0000 UTC", rfc},
		{"2026-03-02 10:00:00+00:00", rfc},
		{int64(1700000000), time.Unix(1700000000, 0)},
	}

	for _, tc := range cases {
		got, err := parseOccurredAt(tc.in)
		if err != nil {
			t.Fatalf("parseOccurredAt(%v): %v", tc.in, err)
		}
		if !got.Equal(tc.want) {
			t.Fatalf("parseOccurredAt(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
