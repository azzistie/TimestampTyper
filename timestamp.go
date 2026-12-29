package main

import (
	"fmt"
	"strings"
	"time"
)

var timestampLayout = strings.NewReplacer("yyyy", "2006", "MM", "01", "dd", "02", "HH", "15", "mm", "04", "ss", "05", "SSS", "000")

func formatTimestamp(now time.Time, format string) string {
	var stamp string
	switch strings.ToLower(format) {
	case "unix":
		stamp = fmt.Sprint(now.Unix())
	case "unix_ms":
		stamp = fmt.Sprint(now.UnixMilli())
	default:
		stamp = now.Format(timestampLayout.Replace(format))
	}
	weekdays := [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	return stamp + " " + weekdays[now.Weekday()]
}
