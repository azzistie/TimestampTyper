package main

import "testing"

func TestWebBackupAction(t *testing.T) {
	for _, c := range []struct {
		policy  string
		skipped int
		fatal   bool
		want    string
	}{
		{"ask", 0, false, "continue"}, {"strict", 0, false, "continue"}, {"best_effort", 0, false, "continue"},
		{"ask", 1, false, "ask"}, {"strict", 1, false, "abort"}, {"best_effort", 1, false, "continue"},
		{"ask", 0, true, "abort"}, {"best_effort", 3, true, "abort"}, {"strict", 2, true, "abort"},
	} {
		if got := webBackupAction(c.policy, c.skipped, c.fatal); got != c.want {
			t.Errorf("%+v got %s", c, got)
		}
	}
}
func TestParseWebClipboardPolicy(t *testing.T) {
	for _, c := range []struct {
		input, want string
		ok          bool
	}{
		{" ASK ", "ask", true}, {"strict", "strict", true}, {"BEST_EFFORT", "best_effort", true}, {"anything", "", false},
	} {
		got, ok := parseWebClipboardPolicy(c.input)
		if got != c.want || ok != c.ok {
			t.Errorf("%+v got %q %t", c, got, ok)
		}
	}
}
