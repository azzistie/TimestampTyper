package main

import "testing"

func TestWebBackupAction(t *testing.T) {
	for _, c := range []struct {
		policy         string
		skipped, other int
		fatal          bool
		want           string
	}{
		{"ask", 0, 0, false, "continue"}, {"ask", 3, 0, false, "continue"}, {"ask", 3, 1, false, "continue"}, {"ask", 13, 13, false, "continue"}, {"strict", 3, 0, false, "abort"}, {"strict", 13, 13, false, "abort"}, {"best_effort", 3, 3, false, "continue"}, {"ask", 0, 0, true, "abort"}, {"best_effort", 3, 3, true, "abort"},
	} {
		if got := webBackupAction(c.policy, c.skipped, c.other, c.fatal); got != c.want {
			t.Errorf("%+v got %s", c, got)
		}
	}
}
func TestChromiumMetadata(t *testing.T) {
	for _, s := range []string{"Chromium internal source RFH token", "Chromium Web Custom MIME Data Format", "Chromium internal source URL"} {
		if !chromiumMetadata(s) {
			t.Fatal(s)
		}
	}
	if chromiumMetadata("unknown private format") {
		t.Fatal("unknown allowed")
	}
}
func TestParseWebClipboardPolicy(t *testing.T) {
	for _, s := range []string{" ASK ", "strict", "BEST_EFFORT"} {
		if _, ok := parseWebClipboardPolicy(s); !ok {
			t.Fatal(s)
		}
	}
	if _, ok := parseWebClipboardPolicy("anything"); ok {
		t.Fatal("bad policy")
	}
}
