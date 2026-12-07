package main

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf16"
)

const layout = "2006-01-02 15:04:05"
const marker = "[耗时："

func parseStamp(s string) (time.Time, bool) {
	if len(s) < 19 {
		return time.Time{}, false
	}
	for i := 0; i < 19; i++ {
		c := s[i]
		switch i {
		case 4, 7:
			if c != '-' {
				return time.Time{}, false
			}
		case 10:
			if c != ' ' {
				return time.Time{}, false
			}
		case 13, 16:
			if c != ':' {
				return time.Time{}, false
			}
		default:
			if c < '0' || c > '9' {
				return time.Time{}, false
			}
		}
	}
	// Civil timestamps in a work log: compare calendar-clock times, independent of DST.
	t, e := time.Parse(layout, s[:19])
	return t, e == nil
}
func delta(current, prev time.Time) (string, string) {
	d := int64(current.Sub(prev) / time.Second)
	if d < 0 {
		return "", "Previous timestamp is later than the current timestamp."
	}
	return fmt.Sprintf(" [耗时：%02d:%02d:%02d]", d/3600, d/60%60, d%60), ""
}
func isBreak(c uint16) bool { return c == '\r' || c == '\n' }
func lineBounds(text []uint16, caret int) (int, int) {
	a, b := caret, caret
	for a > 0 && !isBreak(text[a-1]) {
		a--
	}
	for b < len(text) && !isBreak(text[b]) {
		b++
	}
	return a, b
}
func decode(s []uint16) string { return string(utf16.Decode(s)) }

// Search backward from the logical line, with UTF-16 offsets matching Win32.
func calculate(text []uint16, caret int) (int, string, string) {
	if caret < 0 || caret > len(text) {
		return 0, "", "Invalid caret position."
	}
	a, b := lineBounds(text, caret)
	current := decode(text[a:b])
	t, ok := parseStamp(current)
	if !ok {
		return b, "", "Current logical line must start with yyyy-MM-dd HH:mm:ss."
	}
	if strings.Contains(current, marker) {
		return b, "", "This line already has a duration."
	}
	for p := a; p > 0; {
		// Consume one physical separator (CRLF, LF or CR).
		p--
		if text[p] == '\n' && p > 0 && text[p-1] == '\r' {
			p--
		}
		end := p
		for p > 0 && !isBreak(text[p-1]) {
			p--
		}
		if end-p >= 19 {
			if prev, ok := parseStamp(decode(text[p : p+19])); ok {
				out, e := delta(t, prev)
				return b, out, e
			}
		}
	}
	return b, "", "No previous timestamp found."
}
func toUTF16(s string) []uint16 { return utf16.Encode([]rune(s)) }
