package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

var webClipboardPolicy = "ask"

// Snapshot only for W, preserving every recognized, readable HGLOBAL format.
// Never treat arbitrary private handles as HGLOBAL. Collect reasons for skipped
// formats so the user can make an informed choice instead of silently losing data.
// Caller must hold OpenClipboard; returned handles are owned by caller.
func snapshotWebClipboard() (out []savedFormat, skipped int, essentialFailed bool) {
	var total uintptr
	var id uintptr
	haveUnicode := false
	copyFormat := func(id uintptr) (uintptr, string) {
		h, _, _ := getClip.Call(id)
		if h == 0 {
			return 0, "GetClipboardData failed"
		}
		n, _, _ := sizeGlobal.Call(h)
		if n == 0 || n > maxBackup-total {
			return 0, "empty handle or backup size limit"
		}
		p, _, _ := lockGlobal.Call(h)
		if p == 0 {
			return 0, "GlobalLock failed"
		}
		dupe := newGlobal(unsafe.Slice((*byte)(unsafe.Pointer(p)), int(n)))
		unlockGlobal.Call(h)
		if dupe == 0 {
			return 0, "allocation failed"
		}
		total += n
		return dupe, ""
	}
	// Prefer Unicode first so an image or a large rich-text format cannot use
	// up the budget before the original plain text is backed up.
	if r, _, _ := u.NewProc("IsClipboardFormatAvailable").Call(13); r != 0 {
		if h, why := copyFormat(13); h != 0 {
			out = append(out, savedFormat{13, h})
			haveUnicode = true
		} else {
			diagnostic("W backup: Unicode text unreadable: " + why)
			return out, skipped, true
		}
	}
	for {
		k.NewProc("SetLastError").Call(0)
		next, _, err := enumClip.Call(id)
		if next == 0 {
			if err != syscall.Errno(0) {
				diagnostic(fmt.Sprintf("W backup: format enumeration failed: %v", err))
				return out, skipped, true
			}
			return out, skipped, false
		}
		id = next
		if id == 13 && haveUnicode {
			continue
		}
		var name [256]uint16
		if id >= 0xc000 {
			getFormatName.Call(id, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
		}
		label := syscall.UTF16ToString(name[:])
		why := "unsupported format"
		if restorableFormat(id, label) {
			var h uintptr
			h, why = copyFormat(id)
			if h != 0 {
				out = append(out, savedFormat{id, h})
				continue
			}
		}
		skipped++
		diagnostic(fmt.Sprintf("W backup: skipped format id=%d name=%q reason=%s", id, label, why))
		// If a text format could not be backed up and no Unicode equivalent
		// exists, abort rather than lose the original plain text.
		if (id == 1 || id == 7 || id == 13) && !haveUnicode {
			return out, skipped, true
		}
	}
}

func prepareWebClipboard(w, h, hwnd uintptr) ([]savedFormat, uintptr, string) {
	if !openWithRetry(hwnd, 100*time.Millisecond) {
		return nil, 0, "Clipboard busy. Retry the duration shortcut."
	}
	saved, skipped, fatal := snapshotWebClipboard()
	last, _, _ := seq.Call()
	closeClip.Call()
	action := webBackupAction(webClipboardPolicy, skipped, fatal)
	diagnostic(fmt.Sprintf("W backup: policy=%s saved=%d skipped=%d action=%s", webClipboardPolicy, len(saved), skipped, action))
	fail := func(e string) ([]savedFormat, uintptr, string) { freeFormats(saved); return nil, 0, e }
	switch action {
	case "abort":
		return fail("Clipboard cannot be safely backed up. Copy a short plain-text string in Notepad and retry, or use the browser companion. See W backup diagnostics.")
	case "ask":
		// No clipboard change has happened at this point. Default button No.
		text := "Some clipboard formats cannot be backed up. Continue calculating the duration?\n\nReadable plain text and other supported formats will be restored. Unsupported formats (such as images or private app data) may be lost.\n\nYes = continue once. No = keep clipboard unchanged."
		r, _, _ := box.Call(0, uintptr(unsafe.Pointer(ptr(text))), uintptr(unsafe.Pointer(ptr("TimestampTyper - Clipboard protection"))), 0x4|0x30|0x100|0x10000|0x40000)
		if r != 6 {
			return fail("Clipboard fallback declined; clipboard unchanged.")
		}
		// Allow focus to return to the original editor after the dialog closes.
		until := time.Now().Add(400 * time.Millisecond)
		for !sameFocus(w, h) && time.Now().Before(until) {
			time.Sleep(10 * time.Millisecond)
		}
		// A user copy while the confirmation was visible invalidates consent.
		current, _, _ := seq.Call()
		if current != last || !sameFocus(w, h) {
			return fail("Focus or clipboard changed during confirmation; no text inserted. Retry W.")
		}
	}
	if !sameFocus(w, h) {
		return fail("Focus changed before web copy.")
	}
	return saved, last, ""
}
