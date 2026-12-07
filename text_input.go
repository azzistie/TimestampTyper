package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

var inputMode = "auto"
var keyDelay = 12 * time.Millisecond
var pasteRestoreDelay = 500 * time.Millisecond
var preserveClipboard = true

// True means the OS accepted the input, not that a webpage confirmed it.
func typeText(s string) bool {
	if s == "" {
		return false
	}
	w, h := focused()
	if w == 0 {
		diagnostic("input aborted: no foreground window")
		return false
	}
	class := cls(w)
	mode := inputPolicy(inputMode, class)
	diagnostic(fmt.Sprintf("input mode=%s window_class=%s focus_present=%t", mode, class, h != 0))
	if mode == "paste" {
		attempted, err := pasteText(w, h, s)
		if err != nil {
			diagnostic("paste: " + err.Error())
		}
		if attempted {
			return err == nil
		}
		diagnostic("paste not submitted; switching to paced input")
		mode = "paced"
	}
	if !sameFocus(w, h) {
		diagnostic("input aborted: focus changed")
		return false
	}
	if mode == "paced" {
		for i, r := range s {
			if i != 0 {
				time.Sleep(keyDelay)
			}
			if !sameFocus(w, h) {
				diagnostic("paced input aborted: focus changed")
				return false
			}
			// Only use virtual keys for digits/space in browsers so active IMEs
			// (e.g. Chinese Pinyin) do not rewrite punctuation like ':' into '：'.
			if browserClass(class) && ((r >= '0' && r <= '9') || r == ' ') {
				sent, ok := sendBrowserASCII(w, r)
				if sent {
					if !ok {
						diagnostic("ASCII key input incomplete")
						return false
					}
					continue
				}
			}
			if err := sendUnicode(string(r)); err != nil {
				diagnostic(err.Error())
				return false
			}
		}
		diagnostic("paced input accepted by Windows")
		return true
	}
	if err := sendUnicode(s); err != nil {
		diagnostic(err.Error())
		return false
	}
	diagnostic("batch Unicode input accepted by Windows")
	return true
}

func sendBrowserASCII(w uintptr, r rune) (bool, bool) {
	tid, _, _ := u.NewProc("GetWindowThreadProcessId").Call(w, 0)
	layout, _, _ := u.NewProc("GetKeyboardLayout").Call(tid)
	v, _, _ := u.NewProc("VkKeyScanExW").Call(uintptr(r), layout)
	if int16(v) == -1 {
		return false, false
	}
	mods := uint16(v>>8) & 0xff
	// Ctrl/Alt (AltGr) combinations may be intercepted by the page.
	if mods > 1 {
		return false, false
	}
	vk := uint16(v) & 0xff
	if mods == 1 {
		return true, keys(0x10, vk)
	}
	return true, keys(vk)
}

func sendUnicode(s string) error {
	a := make([]input, 0, len(s)*2)
	for _, c := range toUTF16(s) {
		if c == 0 {
			continue
		}
		a = append(a, input{kind: 1, scan: c, flags: 4}, input{kind: 1, scan: c, flags: 6})
	}
	if len(a) == 0 {
		return nil
	}
	r, _, e := send.Call(uintptr(len(a)), uintptr(unsafe.Pointer(&a[0])), unsafe.Sizeof(a[0]))
	if r != uintptr(len(a)) {
		return fmt.Errorf("Keyboard input incomplete: Windows accepted %d/%d events (%v). No automatic retry to avoid duplicated text.", r, len(a), e)
	}
	return nil
}

var openClip = u.NewProc("OpenClipboard")
var closeClip = u.NewProc("CloseClipboard")
var emptyClip = u.NewProc("EmptyClipboard")
var setClip = u.NewProc("SetClipboardData")
var enumClip = u.NewProc("EnumClipboardFormats")
var getClip = u.NewProc("GetClipboardData")
var getFormatName = u.NewProc("GetClipboardFormatNameW")
var allocGlobal = k.NewProc("GlobalAlloc")
var lockGlobal = k.NewProc("GlobalLock")
var unlockGlobal = k.NewProc("GlobalUnlock")
var sizeGlobal = k.NewProc("GlobalSize")
var freeGlobal = k.NewProc("GlobalFree")

const maxBackup = 16 * 1024 * 1024

type savedFormat struct{ id, handle uintptr }

func freeFormats(formats []savedFormat) {
	for _, f := range formats {
		if f.handle != 0 {
			freeGlobal.Call(f.handle)
		}
	}
}

func newGlobal(data []byte) uintptr {
	if len(data) == 0 {
		return 0
	}
	h, _, _ := allocGlobal.Call(2, uintptr(len(data))) // GMEM_MOVEABLE
	if h == 0 {
		return 0
	}
	p, _, _ := lockGlobal.Call(h)
	if p == 0 {
		freeGlobal.Call(h)
		return 0
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(p)), len(data)), data)
	unlockGlobal.Call(h)
	return h
}

func snapshotClipboard() ([]savedFormat, bool) {
	var out []savedFormat
	var total uintptr
	var id uintptr
	for {
		k.NewProc("SetLastError").Call(0)
		next, _, err := enumClip.Call(id)
		if next == 0 {
			if err != syscall.Errno(0) {
				freeFormats(out)
				return nil, false
			}
			return out, true
		}
		id = next
		var name [256]uint16
		if id >= 0xc000 {
			getFormatName.Call(id, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
		}
		if !restorableFormat(id, syscall.UTF16ToString(name[:])) {
			freeFormats(out)
			return nil, false
		}
		h, _, _ := getClip.Call(id)
		if h == 0 {
			freeFormats(out)
			return nil, false
		}
		n, _, _ := sizeGlobal.Call(h)
		if n == 0 || n > maxBackup-total {
			freeFormats(out)
			return nil, false
		}
		p, _, _ := lockGlobal.Call(h)
		if p == 0 {
			freeFormats(out)
			return nil, false
		}
		dupe := newGlobal(unsafe.Slice((*byte)(unsafe.Pointer(p)), int(n)))
		unlockGlobal.Call(h)
		if dupe == 0 {
			freeFormats(out)
			return nil, false
		}
		out = append(out, savedFormat{id, dupe})
		total += n
	}
}

// Requires OpenClipboard. Transfers ownership only for successful writes.
func putFormats(formats []savedFormat) bool {
	ok := true
	for i := range formats {
		if r, _, _ := setClip.Call(formats[i].id, formats[i].handle); r != 0 {
			formats[i].handle = 0
		} else {
			ok = false
		}
	}
	return ok
}

func openWithRetry(hwnd uintptr, max time.Duration) bool {
	deadline := time.Now().Add(max)
	for {
		if r, _, _ := openClip.Call(hwnd); r != 0 {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// A private hidden window is required: opening the clipboard with NULL then
// emptying it leaves no owner and causes SetClipboardData to fail.
func pasteText(w, h uintptr, s string) (attempted bool, err error) {
	if !sameFocus(w, h) {
		return true, fmt.Errorf("Focus changed before paste preparation.")
	}
	hwnd, _, _ := u.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(ptr("STATIC"))), uintptr(unsafe.Pointer(ptr("TimestampTyper clipboard"))), 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if hwnd == 0 {
		diagnostic("paste fallback: clipboard window creation failed")
		return false, nil
	}
	defer u.NewProc("DestroyWindow").Call(hwnd)
	b := append(toUTF16(s), 0)
	mem := newGlobal(unsafe.Slice((*byte)(unsafe.Pointer(&b[0])), len(b)*2))
	if mem == 0 {
		diagnostic("paste fallback: allocation failed")
		return false, nil
	}
	temp := []savedFormat{{13, mem}}
	defer freeFormats(temp)
	if !openWithRetry(hwnd, 80*time.Millisecond) {
		diagnostic("paste fallback: clipboard busy")
		return false, nil
	}
	var saved []savedFormat
	if preserveClipboard {
		var ok bool
		saved, ok = snapshotClipboard()
		if !ok {
			closeClip.Call()
			diagnostic("paste fallback: clipboard snapshot unavailable")
			return false, nil
		}
	}
	defer freeFormats(saved)
	if !sameFocus(w, h) {
		closeClip.Call()
		return true, fmt.Errorf("Focus changed while preparing paste.")
	}
	if r, _, _ := emptyClip.Call(); r == 0 {
		closeClip.Call()
		return false, nil
	}
	if !putFormats(temp) {
		restored := !preserveClipboard || putFormats(saved)
		closeClip.Call()
		if !restored {
			return true, fmt.Errorf("Cannot set temporary clipboard or restore all previous formats.")
		}
		return false, nil
	}
	closeClip.Call()
	// Read sequence number after CloseClipboard so Windows' automatic synthesis
	// of CF_TEXT/CF_OEMTEXT/CF_LOCALE during CloseClipboard does not trigger a
	// false "clipboard changed" cancellation.
	ourSeq, _, _ := seq.Call()
	restore := func() error {
		if !preserveClipboard {
			return nil
		}
		if !openWithRetry(hwnd, 250*time.Millisecond) {
			return fmt.Errorf("Text was submitted, but the previous clipboard could not be restored (clipboard busy).")
		}
		defer closeClip.Call()
		current, _, _ := seq.Call()
		// Respect any newer copy by the user or another application.
		if current != ourSeq {
			return nil
		}
		if r, _, _ := emptyClip.Call(); r == 0 {
			return fmt.Errorf("Could not restore the previous clipboard.")
		}
		if !putFormats(saved) {
			return fmt.Errorf("Could not restore all previous clipboard formats.")
		}
		return nil
	}
	if !sameFocus(w, h) {
		restore()
		return true, fmt.Errorf("Focus changed before paste submission.")
	}
	if current, _, _ := seq.Call(); current != ourSeq {
		diagnostic("paste canceled: clipboard sequence changed before submission")
		// Another copy happened; never overwrite that copy. Safe to use keys
		// because Ctrl+V was not sent.
		return false, nil
	}
	time.Sleep(25 * time.Millisecond)
	if !sameFocus(w, h) {
		restore()
		return true, fmt.Errorf("Focus changed before paste shortcut.")
	}
	if current, _, _ := seq.Call(); current != ourSeq {
		diagnostic("paste canceled: clipboard changed during settle")
		return false, nil
	}
	ok := keys(0x11, 0x56)
	if ok {
		diagnostic("paste Ctrl+V accepted by Windows")
	} else {
		diagnostic("paste Ctrl+V incomplete")
	}
	// Browser paste is asynchronous; do not restore immediately after SendInput.
	if preserveClipboard {
		time.Sleep(pasteRestoreDelay)
	}
	restoreErr := restore()
	if !ok {
		return true, fmt.Errorf("Paste shortcut was not fully accepted by Windows. No automatic retry. Clipboard restore: %v", restoreErr)
	}
	return true, restoreErr
}
