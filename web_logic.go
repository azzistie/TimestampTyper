package main

import "strings"

// Clipboard text may use CRLF while UI controls use LF. All comparisons in
// the browser fallback are on normalized line breaks, not visual wrap rows.
func normalizeWeb(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// prefix and suffix come from opposite selections at the same logical caret.
// expected is the exact document prefix at the desired insertion point.
func webPlan(prefix, suffix string) (expected, out, err string) {
	prefix, suffix = normalizeWeb(prefix), normalizeWeb(suffix)
	if len(prefix) == 0 || len(suffix) == 0 {
		return "", "", "Cannot read both sides of the caret. Click inside the text editor and try again."
	}
	b := toUTF16(prefix)
	all := append(b, toUTF16(suffix)...)
	end, out, err := calculate(all, len(b))
	if err != "" {
		return "", "", err
	}
	return decode(all[:end]), out, ""
}

// Candidate prefixes must progress within the original logical line and
// never cross the intended insertion point. Exact match is required to type.
func webPosition(start, expected, candidate string) (valid, atEnd bool) {
	candidate = normalizeWeb(candidate)
	return strings.HasPrefix(candidate, normalizeWeb(start)) && strings.HasPrefix(expected, candidate), candidate == expected
}
