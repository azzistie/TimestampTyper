package main

import (
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var foreground = u.NewProc("GetForegroundWindow")
var guiThread = u.NewProc("GetGUIThreadInfo")
var sendMessage = u.NewProc("SendMessageTimeoutW")
var className = u.NewProc("GetClassNameW")
var getStyle = u.NewProc("GetWindowLongPtrW")

type guiInfo struct {
	size, flags                               uint32
	active, focus, capture, menu, move, caret uintptr
	rect                                      [4]int32
}

func focused() (uintptr, uintptr) {
	w, _, _ := foreground.Call()
	var g guiInfo
	g.size = uint32(unsafe.Sizeof(g))
	r, _, _ := guiThread.Call(0, uintptr(unsafe.Pointer(&g)))
	if r == 0 {
		return w, 0
	}
	return w, g.focus
}
func sameFocus(w, h uintptr) bool {
	a, b := focused()
	if w == 0 || w != a {
		return false
	}
	if browserClass(cls(w)) && (h == 0 || b == 0) {
		return true
	}
	return h == b
}
func cls(h uintptr) string {
	var b [256]uint16
	className.Call(h, uintptr(unsafe.Pointer(&b[0])), 256)
	return strings.ToLower(syscall.UTF16ToString(b[:]))
}

//go:uintptrescapes
func sm(h, m, a, b uintptr) (uintptr, bool) {
	var out uintptr
	r, _, _ := sendMessage.Call(h, m, a, b, 0x2, 500, uintptr(unsafe.Pointer(&out)))
	return out, r != 0
}
func selection(h uintptr) (int, int, bool) {
	a, b := uint32(0xffffffff), uint32(0xffffffff)
	_, ok := sm(h, 0xb0, uintptr(unsafe.Pointer(&a)), uintptr(unsafe.Pointer(&b)))
	return int(a), int(b), ok && a != 0xffffffff && b != 0xffffffff
}
func nativeEdit(w, h uintptr, rich bool) (bool, string) {
	a, b, ok := selection(h)
	if !ok {
		return false, ""
	}
	if a != b {
		return true, "Place the caret on a timestamp line without selecting text."
	}
	n, ok := sm(h, 0x000e, 0, 0)
	if !ok || n > 16*1024*1024 {
		return false, ""
	}
	// WM_GETTEXT may expand RichEdit CR into CRLF. Allocate for either representation.
	buf := make([]uint16, int(n)*2+4)
	got, ok := sm(h, 0x000d, uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0])))
	if !ok || got >= uintptr(len(buf)-1) {
		return false, ""
	}
	buf = buf[:int(got)]
	if rich { // RichEdit 2+ positions use one CR per paragraph, WM_GETTEXT may use CRLF.
		j := 0
		for i := 0; i < len(buf); i++ {
			if buf[i] == '\n' && i > 0 && buf[i-1] == '\r' {
				continue
			}
			buf[j] = buf[i]
			j++
		}
		buf = buf[:j]
	}
	if a > len(buf) {
		return false, ""
	}
	// Verify the caret's physical line index lies inside its logical line.
	if rich {
		line, ok := sm(h, 0xc9, uintptr(a), 0)
		if !ok || int32(line) < 0 {
			return false, ""
		}
		start, ok := sm(h, 0xbb, line, 0)
		if !ok || int32(start) < 0 {
			return false, ""
		}
		lo, hi := lineBounds(buf, a)
		if int(start) < lo || int(start) > hi || int(start) > a {
			return false, ""
		}
	}
	end, out, e := calculate(buf, a)
	if e != "" {
		return true, e
	}
	style, _, _ := getStyle.Call(h, uintptr(0xfffffff0))
	if style&0x800 != 0 {
		return true, "The editor is read-only."
	}
	if !sameFocus(w, h) {
		return true, ""
	}
	a2, b2, ok := selection(h)
	if !ok || a2 != a || b2 != b {
		return true, ""
	}
	if _, ok := sm(h, 0xb1, uintptr(end), uintptr(end)); !ok {
		return true, "Cannot move the caret."
	}
	p := ptr(out)
	if _, ok := sm(h, 0xc2, 1, uintptr(unsafe.Pointer(p))); !ok {
		return true, "Cannot insert the duration."
	}
	return true, ""
}

// Scintilla (Notepad++): integer-only messages work across process boundaries.
func scintilla(w, h uintptr) (bool, string) {
	pos, ok := sm(h, 2008, 0, 0)
	if !ok {
		return false, ""
	}
	anchor, ok := sm(h, 2009, 0, 0)
	if !ok {
		return false, ""
	}
	if anchor != pos {
		return true, "Place the caret without selecting text."
	}
	line, ok := sm(h, 2166, pos, 0)
	if !ok || int64(line) < 0 {
		return false, ""
	}
	get := func(l uintptr) (string, uintptr, bool) {
		a, ok := sm(h, 2167, l, 0)
		if !ok || int64(a) < 0 {
			return "", 0, false
		}
		b, ok := sm(h, 2136, l, 0)
		if !ok || b < a {
			return "", 0, false
		}
		if b-a < 19 {
			return "", b, true
		}
		first, ok := sm(h, 2007, a, 0)
		if !ok {
			return "", 0, false
		}
		if first < '0' || first > '9' {
			return "", b, true
		}
		s := make([]byte, 19)
		s[0] = byte(first)
		for i := 1; i < 19; i++ {
			v, ok := sm(h, 2007, a+uintptr(i), 0)
			if !ok {
				return "", 0, false
			}
			s[i] = byte(v)
		}
		return string(s), b, true
	}
	s, end, ok := get(line)
	if !ok {
		return false, ""
	}
	t, ok := parseStamp(s)
	if !ok {
		return true, "Current logical line must start with yyyy-MM-dd HH:mm:ss."
	}
	// The suffix is short; inspect only the last 80 bytes for the previous generated marker.
	start, ok := sm(h, 2167, line, 0)
	if !ok || start > end {
		return false, ""
	}
	if end-start > 80 {
		start = end - 80
	}
	tail := make([]byte, 0, end-start)
	for i := start; i < end; i++ {
		v, ok := sm(h, 2007, i, 0)
		if !ok {
			return false, ""
		}
		tail = append(tail, byte(v))
	}
	if strings.Contains(string(tail), marker) {
		return true, "This line already has a duration."
	}
	for l := line; l > 0; {
		l--
		stamp, _, ok := get(l)
		if !ok {
			return false, ""
		}
		prev, ok := parseStamp(stamp)
		if !ok {
			continue
		}
		out, e := delta(t, prev)
		if e != "" {
			return true, e
		}
		if !sameFocus(w, h) {
			return true, ""
		}
		current, ok := sm(h, 2008, 0, 0)
		if !ok || current != pos {
			return true, ""
		}
		if readOnly, ok := sm(h, 2140, 0, 0); ok && readOnly != 0 {
			return true, "The editor is read-only."
		}
		if _, ok := sm(h, 2160, end, end); !ok {
			return true, "Cannot move the caret."
		}
		if !typeText(out) {
			return true, "Duration input failed; see log."
		}
		return true, ""
	}
	return true, "No previous timestamp found."
}
func calc() {
	w, h := focused()
	if w == 0 {
		return
	}
	// Browser UI Automation can block the single hotkey thread. Use the
	// bounded keyboard/clipboard route first, without querying a provider.
	if browserClass(cls(w)) {
		if e := browserDuration(w, h); e != "" {
			diagnostic("W browser failed: " + e)
			u.NewProc("MessageBeep").Call(0x30)
		} else {
			diagnostic("W browser returned")
		}
		return
	}
	if h == 0 {
		return
	}
	c := cls(h)
	var done bool
	var e string
	switch {
	case c == "edit":
		done, e = nativeEdit(w, h, false)
	case strings.Contains(c, "scintilla"):
		done, e = scintilla(w, h)
	case strings.Contains(c, "richedit"):
		done, e = automation(w, h)
		if !done {
			done, e = nativeEdit(w, h, true)
		}
	default:
		done, e = automation(w, h)
	}
	if !done && clipboardFallback && sameFocus(w, h) {
		done, e = clipboardCalc(w, h)
	}
	if !done {
		e = fmt.Sprintf("Cannot access the editor's text/caret (class: %s). Try Notepad or Notepad++. Optional clipboard_fallback=true in timestamp.ini requires word wrap OFF.", c)
	}
	if e != "" {
		message(e)
	}
}

// Optional legacy route: only one copy and no fixed 80-ms delays. Off by default.
func clipboardCalc(w, h uintptr) (bool, string) {
	var old uintptr
	hr, _, _ := ole.NewProc("OleGetClipboard").Call(uintptr(unsafe.Pointer(&old)))
	if int32(hr) < 0 {
		return true, "Cannot save clipboard."
	}
	defer func() {
		if old != 0 {
			ole.NewProc("OleSetClipboard").Call(old)
			release(old)
		} else {
			ole.NewProc("OleSetClipboard").Call(0)
		}
	}()
	if !keys(0x23) || !keys(0x11, 0x10, 0x24) {
		return true, "Cannot select text."
	}
	before, _, _ := seq.Call()
	if !keys(0x11, 0x43) {
		return true, "Cannot copy text."
	}
	var text string
	var ok bool
	deadline := time.Now().Add(800 * time.Millisecond)
	for time.Now().Before(deadline) {
		if !sameFocus(w, h) {
			return true, ""
		}
		v, _, _ := seq.Call()
		if v != before {
			text, ok = clipText()
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !sameFocus(w, h) {
		return true, ""
	}
	keys(0x27)
	keys(0x23)
	if !ok {
		return true, "Cannot copy current text."
	}
	b := toUTF16(text)
	_, out, e := calculate(b, len(b))
	if e != "" {
		return true, e
	}
	if sameFocus(w, h) {
		typeText(out)
	}
	return true, ""
}
