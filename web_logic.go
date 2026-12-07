package main

import (
	"fmt"
	"strings"
)

func isWebInvisible(r rune) bool {
	switch r {
	case '\u00ad', // soft hyphen
		'\u034f', // combining grapheme joiner
		'\u180e', // mongolian vowel separator
		'\u200b', // zero-width space
		'\u200c', // zero-width non-joiner
		'\u200d', // zero-width joiner
		'\u200e', // left-to-right mark
		'\u200f', // right-to-left mark
		'\u2060', // word joiner
		'\ufeff': // BOM / zero-width no-break space (e.g. Slate.js)
		return true
	default:
		return false
	}
}

func isWebSpace(r rune) bool {
	if r == '\u00a0' || r == '\u202f' || r == '\u205f' {
		return true
	}
	return r >= '\u2000' && r <= '\u200a'
}

func normalizeWebStats(s string) (string, int, int) {
	var b strings.Builder
	b.Grow(len(s))
	var stripped, normSpaces int
	col := 0
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch r {
		case '\r':
			if i+1 < len(runes) && runes[i+1] == '\n' {
				i++
			}
			b.WriteByte('\n')
			col = 0
		case '\n', '\u2028', '\u2029', '\u000b':
			b.WriteByte('\n')
			col = 0
		default:
			if isWebInvisible(r) {
				stripped++
				continue
			}
			if isWebSpace(r) {
				normSpaces++
				b.WriteByte(' ')
				col++
				continue
			}
			// Normalize fullwidth timestamp punctuation/digits only within the
			// leading 19-character timestamp slot so "[耗时：" later on the line
			// remains intact for duplicate-duration detection.
			if col < 19 {
				switch {
				case r == '\uff1a': // fullwidth colon '：'
					b.WriteByte(':')
					col++
					continue
				case r == '\uff0d': // fullwidth hyphen '－'
					b.WriteByte('-')
					col++
					continue
				case r >= '\uff10' && r <= '\uff19': // fullwidth digits '０'-'９'
					b.WriteByte(byte('0' + (r - '\uff10')))
					col++
					continue
				}
			}
			b.WriteRune(r)
			col++
		}
	}
	return b.String(), stripped, normSpaces
}

func normalizeWeb(s string) string {
	out, _, _ := normalizeWebStats(s)
	return out
}

// Privacy-safe structural summary (never logs document characters or digits).
func describeWebPrefix(raw, norm string, stripped, normSpaces int) string {
	lines := strings.Count(norm, "\n") + 1
	last := norm
	if idx := strings.LastIndexByte(norm, '\n'); idx >= 0 {
		last = norm[idx+1:]
	}
	lastRunes := []rune(last)
	limit := len(lastRunes)
	if limit > 19 {
		limit = 19
	}
	var shape strings.Builder
	shape.Grow(limit)
	for i := 0; i < limit; i++ {
		r := lastRunes[i]
		switch {
		case r >= '0' && r <= '9':
			shape.WriteByte('d')
		case r == '-':
			shape.WriteByte('-')
		case r == ':':
			shape.WriteByte(':')
		case r == ' ':
			shape.WriteByte('_')
		case r == '\t':
			shape.WriteByte('t')
		default:
			shape.WriteByte('*')
		}
	}
	trailingNL := strings.HasSuffix(norm, "\n")
	return fmt.Sprintf("lines=%d raw_bytes=%d stripped_zw=%d norm_ws=%d trailing_nl=%t tail_runes=%d shape=%q",
		lines, len(raw), stripped, normSpaces, trailingNL, len(lastRunes), shape.String())
}

// Browser fallback deliberately uses only the prefix through End. It works
// with logical End (word wrap OFF); the DOM companion handles soft wrapping.
type browserNavigation interface {
	moveEnd() bool
	copyBefore() (string, bool)
}

func planBrowserDetailed(n browserNavigation) (string, string, string) {
	if !n.moveEnd() {
		return "", "Cannot move to the current line end.", ""
	}
	prefix, ok := n.copyBefore()
	if !ok || prefix == "" {
		return "", "Cannot copy text through current line end. Check editor focus and copy permission.", ""
	}
	norm, stripped, normSpaces := normalizeWebStats(prefix)
	b := toUTF16(norm)
	_, out, err := calculate(b, len(b))
	if err != "" {
		return out, err, describeWebPrefix(prefix, norm, stripped, normSpaces)
	}
	return out, "", ""
}

func planBrowser(n browserNavigation) (string, string) {
	out, err, _ := planBrowserDetailed(n)
	return out, err
}
