package main

import (
	"syscall"
	"time"
	"unsafe"
)

type webSession struct {
	w, h, hwnd uintptr
	last       uintptr
	changed    bool
	deadline   time.Time
}

func (s *webSession) active() bool { return time.Now().Before(s.deadline) && sameFocus(s.w, s.h) }
func (s *webSession) moveEnd() bool {
	time.Sleep(20 * time.Millisecond)
	if !s.active() || !keys(0x23) {
		return false
	}
	time.Sleep(60 * time.Millisecond)
	return s.active()
}
func (s *webSession) copyBefore() (result string, success bool) {
	if !s.active() || !keys(0x11, 0x10, 0x24) {
		return "", false
	} // Ctrl+Shift+Home
	// Collapse the backward prefix selection to its right endpoint (original
	// line end). Do not send End while the multi-line selection is active.
	defer func() {
		if !sameFocus(s.w, s.h) || !keys(0x27) {
			result, success = "", false
			return
		}
		time.Sleep(40 * time.Millisecond)
	}()
	time.Sleep(60 * time.Millisecond)
	if !s.active() {
		return "", false
	}
	before, _, _ := seq.Call()
	if before != s.last {
		diagnostic("W copy canceled: clipboard changed before copy")
		return "", false
	}
	if !keys(0x11, 0x43) {
		diagnostic("W Ctrl+C submission failed")
		return "", false
	}
	// Do not clear the clipboard or put a sentinel into it. A fresh sequence
	// number is required; stale contents are never accepted as the prefix.
	for s.active() {
		v, _, _ := seq.Call()
		if v == before {
			time.Sleep(8 * time.Millisecond)
			continue
		}
		if !openWithRetry(s.hwnd, 20*time.Millisecond) {
			continue
		}
		data, _, _ := getClip.Call(13)
		var text string
		if data != 0 {
			n, _, _ := sizeGlobal.Call(data)
			if n >= 2 && n <= 32*1024*1024 {
				p, _, _ := lockGlobal.Call(data)
				if p != 0 {
					text = syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(p)), int(n/2)))
					unlockGlobal.Call(data)
				}
			}
		}
		s.last, _, _ = seq.Call()
		s.changed = true
		closeClip.Call()
		if text != "" {
			diagnostic("W prefix copied")
			return text, true
		}
		time.Sleep(8 * time.Millisecond)
	}
	diagnostic("W prefix copy timed out")
	return "", false
}
func browserDuration(w, h uintptr) string {
	if !sameFocus(w, h) {
		return "Focus changed before W."
	}
	hwnd, _, _ := u.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(ptr("STATIC"))), uintptr(unsafe.Pointer(ptr("TimestampTyper W clipboard"))), 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if hwnd == 0 {
		return "Cannot create clipboard helper."
	}
	defer u.NewProc("DestroyWindow").Call(hwnd)
	saved, last, backupErr := prepareWebClipboard(w, h, hwnd)
	if backupErr != "" {
		return backupErr
	}
	defer freeFormats(saved)
	s := &webSession{w: w, h: h, hwnd: hwnd, last: last, deadline: time.Now().Add(2200 * time.Millisecond)}
	restore := func() bool {
		if !s.changed {
			return true
		}
		s.changed = false
		if !openWithRetry(hwnd, 150*time.Millisecond) {
			return false
		}
		defer closeClip.Call()
		now, _, _ := seq.Call()
		if now != s.last {
			return false
		} // respect newer clipboard contents
		if r, _, _ := emptyClip.Call(); r == 0 {
			return false
		}
		return putFormats(saved)
	}
	defer restore()
	out, err, detail := planBrowserDetailed(s)
	if detail != "" {
		diagnostic("W prefix shape: " + detail)
	}
	if !restore() {
		return "Clipboard changed or could not be restored. No duration inserted."
	}
	if err != "" {
		return err
	}
	if !sameFocus(w, h) {
		return "Focus changed before duration insertion."
	}
	if !typeText(out) {
		return "Duration input failed or could not be confirmed; see input diagnostics."
	}
	diagnostic("W previous timestamp duration submitted")
	return ""
}
