package main

import (
	"syscall"
	"time"
	"unsafe"
)

// Browser fallback: only used if direct text/caret access was unavailable.
// No text is replaced. The full prefix at the insertion point is verified
// against two independent copies before anything is typed.
func browserCalc(w, h uintptr) (bool, string) {
	if !sameFocus(w, h) {
		return true, ""
	}
	hwnd, _, _ := u.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(ptr("STATIC"))), uintptr(unsafe.Pointer(ptr("TimestampTyper browser clipboard"))), 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if hwnd == 0 {
		return true, "Cannot create browser clipboard helper."
	}
	defer u.NewProc("DestroyWindow").Call(hwnd)
	if !openWithRetry(hwnd, 150*time.Millisecond) {
		return true, "Clipboard busy. Try Ctrl+Alt+W again."
	}
	saved, ok := snapshotClipboard()
	last, _, _ := seq.Call()
	closeClip.Call()
	if !ok {
		return true, "Cannot safely preserve the current clipboard. Copy some plain text in Notepad first, then retry in the web editor."
	}
	defer freeFormats(saved)
	changed := false
	restore := func() bool {
		if !changed {
			return true
		}
		changed = false
		if !openWithRetry(hwnd, 300*time.Millisecond) {
			return false
		}
		defer closeClip.Call()
		now, _, _ := seq.Call()
		if now != last {
			return false
		} // Do not overwrite a newer copy.
		if r, _, _ := emptyClip.Call(); r == 0 {
			return false
		}
		return putFormats(saved)
	}
	defer func() {
		if changed {
			restore()
		}
	}()
	fail := func(s string) (bool, string) {
		if !restore() {
			s += " Clipboard was changed externally or could not be restored."
		}
		return true, s
	}
	// Check focus, clipboard ownership/sequence and SendInput success before
	// every stage. Copy polling replaces fixed delays between keystrokes.
	copySelection := func(collapse uint16, selectionKeys ...uint16) (string, bool) {
		if !sameFocus(w, h) {
			return "", false
		}
		now, _, _ := seq.Call()
		if now != last {
			return "", false
		}
		if !keys(selectionKeys...) {
			return "", false
		}
		if !keys(0x11, 0x43) {
			if sameFocus(w, h) {
				keys(collapse)
			}
			return "", false
		}
		deadline := time.Now().Add(1000 * time.Millisecond)
		for time.Now().Before(deadline) {
			if !sameFocus(w, h) {
				return "", false
			}
			current, _, _ := seq.Call()
			if current != last {
				// Read while holding the clipboard lock, capturing the final
				// sequence after any Windows format synthesis.
				if !openWithRetry(hwnd, 20*time.Millisecond) {
					continue
				}
				current, _, _ = seq.Call()
				if current == last {
					closeClip.Call()
					continue
				}
				last = current
				changed = true
				data, _, _ := getClip.Call(13)
				var text string
				valid := false
				if data != 0 {
					n, _, _ := sizeGlobal.Call(data)
					if n >= 2 && n <= 32*1024*1024 {
						p, _, _ := lockGlobal.Call(data)
						if p != 0 {
							text = syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(p)), int(n/2)))
							unlockGlobal.Call(data)
							valid = text != ""
						}
					}
				}
				last, _, _ = seq.Call()
				closeClip.Call()
				if !sameFocus(w, h) || !keys(collapse) {
					return "", false
				}
				return normalizeWeb(text), valid
			}
			time.Sleep(5 * time.Millisecond)
		}
		if sameFocus(w, h) {
			keys(collapse)
		}
		return "", false
	}
	// Home is only a positioning aid; it may land at the start of a visual
	// wrap row. The two copies below still reconstruct the logical line.
	if !keys(0x24) {
		return fail("Cannot position the caret in the web editor.")
	}
	prefix, ok := copySelection(0x27, 0x11, 0x10, 0x24)
	if !ok {
		return fail("Cannot copy text before the caret. Ensure the caret is inside the editable text and there is a previous timestamp.")
	}
	suffix, ok := copySelection(0x25, 0x11, 0x10, 0x23)
	if !ok {
		return fail("Cannot copy text after the caret. The web editor may block standard selection or copy shortcuts.")
	}
	expected, out, e := webPlan(prefix, suffix)
	if e != "" {
		return fail(e)
	}
	// End may go to a visual row end, not a logical line end. Verify the
	// exact prefix, advancing across wrapped rows only when necessary.
	var lastCandidate string
	for i := 0; i < 32; i++ {
		if !sameFocus(w, h) {
			return fail("")
		}
		if i > 0 && !keys(0x27) {
			return fail("Cannot advance across the wrapped line.")
		}
		if !keys(0x23) {
			return fail("Cannot move to the end of the line.")
		}
		candidate, ok := copySelection(0x27, 0x11, 0x10, 0x24)
		if !ok {
			return fail("Cannot verify the insertion position. No duration was inserted.")
		}
		valid, atEnd := webPosition(prefix, expected, candidate)
		if !valid {
			return fail("The editor did not return the expected line end. No duration was inserted.")
		}
		if atEnd {
			if !restore() {
				return true, "Cannot restore the clipboard safely. No duration was inserted."
			}
			if sameFocus(w, h) {
				typeText(out)
			}
			return true, ""
		}
		if i > 0 && len(candidate) <= len(lastCandidate) {
			return fail("Cannot advance across the wrapped line. Disable word wrap and retry.")
		}
		lastCandidate = candidate
	}
	return fail("Too many wrapped rows. Disable word wrap and retry.")
}
