package main

import (
	"syscall"
	"time"
	"unsafe"
)

// Clipboard reads are serial and have a shared deadline. No UIA requests
// are made in the browser path. Never inject after a failed verification.
type webSession struct {
	w, h, hwnd uintptr
	last       uintptr
	changed    bool
	deadline   time.Time
}

func (s *webSession) active() bool               { return time.Now().Before(s.deadline) && sameFocus(s.w, s.h) }
func (s *webSession) move(v ...uint16) bool      { return s.active() && keys(v...) }
func (s *webSession) moveEnd() bool              { return s.move(0x23) }
func (s *webSession) moveRight() bool            { return s.move(0x27) }
func (s *webSession) moveDocumentEnd() bool      { return s.move(0x11, 0x23) }
func (s *webSession) copyBefore() (string, bool) { return s.copyRange(0x27, 0x24) }
func (s *webSession) copyAfter() (string, bool)  { return s.copyRange(0x25, 0x23) }

func (s *webSession) copyRange(collapse, key uint16) (string, bool) {
	if !s.active() {
		return "", false
	}
	v, _, _ := seq.Call()
	if v != s.last {
		return "", false
	}
	if !s.move(0x11, 0x10, key) {
		return "", false
	}
	// Standard browsers process the queued selection before Ctrl+C.
	if !s.move(0x11, 0x43) {
		if sameFocus(s.w, s.h) {
			keys(collapse)
		}
		return "", false
	}
	limit := time.Now().Add(450 * time.Millisecond)
	for s.active() && time.Now().Before(limit) {
		v, _, _ := seq.Call()
		if v == s.last {
			time.Sleep(5 * time.Millisecond)
			continue
		}
		if !openWithRetry(s.hwnd, 20*time.Millisecond) {
			continue
		}
		v, _, _ = seq.Call()
		if v == s.last {
			closeClip.Call()
			continue
		}
		s.changed = true
		var text string
		data, _, _ := getClip.Call(13)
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
		closeClip.Call()
		if !sameFocus(s.w, s.h) || !keys(collapse) {
			return "", false
		}
		return text, text != ""
	}
	// On an empty selection there is nothing to collapse. A direction key
	// would move the caret one character; do not send it on the suffix path.
	// Its caller independently moves to document end and verifies the prefix.
	// On prefix failure collapse to the right to avoid leaving a big selection.
	if key == 0x24 && sameFocus(s.w, s.h) {
		keys(collapse)
	}
	return "", false
}

func browserDuration(w, h uintptr) string {
	if !sameFocus(w, h) {
		return ""
	}
	hwnd, _, _ := u.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(ptr("STATIC"))), uintptr(unsafe.Pointer(ptr("TimestampTyper browser clipboard"))), 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if hwnd == 0 {
		return "Cannot create clipboard helper."
	}
	defer u.NewProc("DestroyWindow").Call(hwnd)
	if !openWithRetry(hwnd, 100*time.Millisecond) {
		return "Clipboard busy. Retry the duration shortcut."
	}
	saved, ok := snapshotClipboard()
	last, _, _ := seq.Call()
	closeClip.Call()
	if !ok {
		return "Cannot safely preserve clipboard. Copy a short plain-text string in Notepad, then retry in the web editor."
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
		}
		if r, _, _ := emptyClip.Call(); r == 0 {
			return false
		}
		return putFormats(saved)
	}
	defer restore()
	out, err := planBrowser(s)
	if !restore() {
		return "Clipboard changed or could not be restored. No duration inserted."
	}
	if err != "" {
		return err
	}
	if sameFocus(w, h) {
		typeText(out)
	}
	return ""
}
