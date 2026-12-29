package main

import (
	"testing"
	"time"
)

func TestFormatTimestampWeekday(t *testing.T) {
	local := time.FixedZone("UTC+8", 8*60*60)
	monday := time.Date(2026, time.December, 28, 0, 0, 0, 0, local)
	for i, weekday := range []string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"} {
		now := monday.AddDate(0, 0, i)
		want := now.Format(layout) + " " + weekday
		if got := formatTimestamp(now, "yyyy-MM-dd HH:mm:ss"); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestFormatTimestampCustomFormat(t *testing.T) {
	now := time.Date(1970, time.January, 5, 0, 0, 1, 234000000, time.UTC)
	for _, tc := range []struct{ format, want string }{
		{"unix", "345601 周一"},
		{"unix_ms", "345601234 周一"},
		{"dd/MM/yyyy HH:mm:ss.SSS", "05/01/1970 00:00:01.234 周一"},
	} {
		if got := formatTimestamp(now, tc.format); got != tc.want {
			t.Errorf("format %q: got %q, want %q", tc.format, got, tc.want)
		}
	}
}
