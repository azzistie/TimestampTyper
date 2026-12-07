package main

import "strings"

// W-only policy. Q/snippets retain their existing clipboard policy.
func parseWebClipboardPolicy(s string) (string, bool) {
	switch s = strings.ToLower(strings.TrimSpace(s)); s {
	case "ask", "strict", "best_effort":
		return s, true
	default:
		return "", false
	}
}

// The user must explicitly permit dropping unbacked formats. An unreadable
// plain-text format or failed enumeration is never bypassed.
func webBackupAction(policy string, skipped int, essentialFailed bool) string {
	if essentialFailed {
		return "abort"
	}
	if skipped == 0 {
		return "continue"
	}
	switch policy {
	case "best_effort":
		return "continue"
	case "ask":
		return "ask"
	default:
		return "abort"
	}
}
