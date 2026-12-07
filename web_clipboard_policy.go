package main

import "strings"

// Old ask configurations are accepted, but no focus-changing dialog is opened.
func parseWebClipboardPolicy(s string) (string, bool) {
	switch s = strings.ToLower(strings.TrimSpace(s)); s {
	case "ask", "strict", "best_effort":
		return s, true
	default:
		return "", false
	}
}
func chromiumMetadata(name string) bool {
	switch strings.ToLower(name) {
	case "chromium internal source rfh token", "chromium web custom mime data format", "chromium internal source url":
		return true
	default:
		return false
	}
}

// Legacy ask: automatically tolerate the three Chromium formats only if Unicode
// text was saved; refuse other unsupported formats without a modal dialog.
func webBackupAction(policy string, skipped, otherSkipped int, essentialFailed bool) string {
	if essentialFailed {
		return "abort"
	}
	if skipped == 0 {
		return "continue"
	}
	if policy == "best_effort" || (policy == "ask" && otherSkipped == 0) {
		return "continue"
	}
	return "abort"
}
