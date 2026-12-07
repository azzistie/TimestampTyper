package main

import "strings"

func normalizeWeb(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// Browser fallback deliberately uses only the prefix through End. It works
// with logical End (word wrap OFF); the DOM companion handles soft wrapping.
type browserNavigation interface {
	moveEnd() bool
	copyBefore() (string, bool)
}

func planBrowser(n browserNavigation) (string, string) {
	if !n.moveEnd() {
		return "", "Cannot move to the current line end."
	}
	prefix, ok := n.copyBefore()
	if !ok || prefix == "" {
		return "", "Cannot copy text through current line end. Check editor focus and copy permission."
	}
	b := toUTF16(normalizeWeb(prefix))
	_, out, err := calculate(b, len(b))
	return out, err
}
