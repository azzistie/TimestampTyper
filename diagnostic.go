package main

import (
	"os"
	"path/filepath"
	"time"
)

// No document text, clipboard data, snippet content or window title is logged.
// Diagnostic IO is best-effort; failure never prevents a shortcut from running.
func diagnostic(s string) {
	exe, e := os.Executable()
	if e != nil {
		return
	}
	p := filepath.Join(filepath.Dir(exe), "timestamp_debug.log")
	if st, e := os.Stat(p); e == nil && st.Size() > 128*1024 {
		_ = os.Remove(p)
	}
	f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
	if e != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(time.Now().Format("2006-01-02 15:04:05.000") + " " + s + "\r\n")
}
