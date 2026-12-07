package main

import "strings"

func normalizeWeb(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// Browser navigation is abstracted so the exact operation sequence can be
// tested without Windows. A failed copy is not evidence of an empty selection.
type browserNavigation interface {
	moveEnd() bool
	moveRight() bool
	moveDocumentEnd() bool
	copyBefore() (string, bool)
	copyAfter() (string, bool)
}

func planBrowser(n browserNavigation) (string, string) {
	prefix, ok := n.copyBefore()
	if !ok || prefix == "" {
		return "", "Cannot read text before the caret. Click inside the editor on a timestamp line."
	}
	prefix = normalizeWeb(prefix)
	suffix, ok := n.copyAfter()
	if !ok || suffix == "" {
		// Ctrl+C on an empty selection normally produces no clipboard event.
		// Independently verify that the caret really was at the document end.
		if !n.moveDocumentEnd() {
			return "", "Cannot verify the document end. No text inserted."
		}
		all, verified := n.copyBefore()
		if !verified || normalizeWeb(all) != prefix {
			return "", "Cannot read the text after the caret. No text inserted; reposition the caret and retry."
		}
		_, out, err := calculate(toUTF16(prefix), len(toUTF16(prefix)))
		return out, err
	}
	suffix = normalizeWeb(suffix)
	b := toUTF16(prefix)
	all := append(b, toUTF16(suffix)...)
	end, out, err := calculate(all, len(b))
	if err != "" {
		return "", err
	}
	expected := decode(all[:end])
	// copyAfter collapses back to the original caret. Verify the actual
	// prefix at the desired logical line end before inserting any text.
	if prefix == expected {
		actual, ok := n.copyBefore()
		if !ok || normalizeWeb(actual) != expected {
			return "", "Cannot verify the current line end. No text inserted."
		}
		return out, ""
	}
	last := prefix
	for i := 0; i < 16; i++ {
		if i != 0 && !n.moveRight() {
			break
		}
		if !n.moveEnd() {
			break
		}
		actual, ok := n.copyBefore()
		actual = normalizeWeb(actual)
		if !ok || !strings.HasPrefix(actual, last) || !strings.HasPrefix(expected, actual) {
			break
		}
		if actual == expected {
			return out, ""
		}
		if i > 0 && actual == last {
			break
		}
		last = actual
	}
	return "", "Cannot verify the logical line end. No text inserted. Try disabling word wrap."
}
