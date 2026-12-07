package main

import (
	"syscall"
	"time"
	"unsafe"
)

// Clipboard reads are serial and have a shared deadline. No UIA requests
// are made in the browser path. End must mean logical line end.
type webSession struct {
	w, h, hwnd uintptr
	last       uintptr
	changed    bool
	deadline   time.Time
}

func (s *webSession) active() bool { return time.Now().Before(s.deadline) && sameFocus(s.w, s.h) }
func (s *webSession) moveEnd() bool {
	if !s.active() || !keys(0x23) {
		return false
	}
	time.Sleep(35 * time.Millisecond)
	return s.active()
}
func (s *webSession) copyBefore() (result string, success bool) {
	if !s.active() {
		return "", false
	}
	// Replace the clipboard with an explicit sentinel before copying. The old
	// formats were already backed up. This makes identical repeated copies
	// observable and avoids reading the previous clipboard contents.
	if !openWithRetry(s.hwnd, 100*time.Millisecond) {
		diagnostic("W sentinel: clipboard busy")
		return "", false
	}
	current, _, _ := seq.Call()
	if current != s.last {
		closeClip.Call()
		diagnostic("W sentinel: clipboard changed")
		return "", false
	}
	sentinel := "TimestampTyper temporary copy marker"
	b := append(toUTF16(sentinel), 0)
	mem := newGlobal(unsafe.Slice((*byte)(unsafe.Pointer(&b[0])), len(b)*2))
	if mem == 0 {
		closeClip.Call()
		return "", false
	}
	temp := []savedFormat{{13, mem}}
	defer freeFormats(temp)
	if r, _, _ := emptyClip.Call(); r == 0 {
		closeClip.Call()
		return "", false
	}
	s.changed = true
	if !putFormats(temp) {
		s.last, _, _ = seq.Call()
		closeClip.Call()
		return "", false
	}
	s.last, _, _ = seq.Call()
	closeClip.Call()
	if !s.active() || !keys(0x11, 0x10, 0x24) {
		diagnostic("W select failed")
		return "", false
	}
	// Let Chromium apply the selection before sending Ctrl+C.
	time.Sleep(45 * time.Millisecond)
	if !s.active() {
		return "", false
	}
	defer func() {
		if !sameFocus(s.w, s.h) || !keys(0x27) {
			result, success = "", false
			diagnostic("W selection collapse failed")
			return
		}
		time.Sleep(30 * time.Millisecond)
	}()
	for attempt := 0; attempt < 2; attempt++ {
		if !s.active() || !keys(0x11, 0x43) {
			diagnostic("W copy shortcut failed")
			return "", false
		}
		limit := time.Now().Add(350 * time.Millisecond)
		for s.active() && time.Now().Before(limit) {
			v, _, _ := seq.Call()
			if v == s.last {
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
			closeClip.Call()
			if text != "" && text != sentinel {
				diagnostic("W prefix copied")
				return text, true
			}
			time.Sleep(8 * time.Millisecond)
		}
	}
	diagnostic("W prefix copy timed out")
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
	if !sameFocus(w, h) {
		return "Focus changed before duration insertion."
	}
	if !typeText(out) {
		return "Duration input failed or could not be confirmed; see input diagnostics."
	}
	return ""
}
