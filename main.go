package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var u = syscall.NewLazyDLL("user32.dll")
var k = syscall.NewLazyDLL("kernel32.dll")
var register = u.NewProc("RegisterHotKey")
var unregister = u.NewProc("UnregisterHotKey")
var getmsg = u.NewProc("GetMessageW")
var send = u.NewProc("SendInput")
var keyState = u.NewProc("GetAsyncKeyState")
var box = u.NewProc("MessageBoxW")

func ptr(s string) uintptr { p, _ := syscall.UTF16PtrFromString(s); return uintptr(unsafe.Pointer(p)) }
func message(s string)     { box.Call(0, ptr(s), ptr("Timestamp Typer"), 0x40) }

type msg struct {
	hwnd           uintptr
	message        uint32
	wparam, lparam uintptr
	time           uint32
	x, y           int32
	private        uint32
}
type input struct {
	kind         uint32
	pad          uint32
	vk, scan     uint16
	flags, stamp uint32
	pad2         uint32
	extra        uintptr
	tail         [8]byte
}

func typeText(s string) {
	for _, c := range syscall.StringToUTF16(s) {
		if c == 0 {
			continue
		}
		a := [2]input{{kind: 1, scan: c, flags: 4}, {kind: 1, scan: c, flags: 6}}
		r, _, _ := send.Call(2, uintptr(unsafe.Pointer(&a[0])), unsafe.Sizeof(a[0]))
		if r != 2 {
			return
		}
	}
}

func extended(v uint16) uint32 {
	if v >= 0x21 && v <= 0x28 {
		return 1
	}
	return 0
}
func keys(vs ...uint16) bool {
	a := make([]input, 0, len(vs)*2)
	for _, v := range vs {
		a = append(a, input{kind: 1, vk: v, flags: extended(v)})
	}
	for i := len(vs) - 1; i >= 0; i-- {
		a = append(a, input{kind: 1, vk: vs[i], flags: 2 | extended(vs[i])})
	}
	r, _, _ := send.Call(uintptr(len(a)), uintptr(unsafe.Pointer(&a[0])), unsafe.Sizeof(a[0]))
	return int(r) == len(a)
}

var ole = syscall.NewLazyDLL("ole32.dll")
var seq = u.NewProc("GetClipboardSequenceNumber")

func clipText() (string, bool) {
	for i := 0; i < 30; i++ {
		r, _, _ := u.NewProc("OpenClipboard").Call(0)
		if r == 0 {
			time.Sleep(15 * time.Millisecond)
			continue
		}
		defer u.NewProc("CloseClipboard").Call()
		h, _, _ := u.NewProc("GetClipboardData").Call(13)
		if h == 0 {
			return "", false
		}
		p, _, _ := k.NewProc("GlobalLock").Call(h)
		if p == 0 {
			return "", false
		}
		defer k.NewProc("GlobalUnlock").Call(h)
		n, _, _ := k.NewProc("GlobalSize").Call(h)
		if n > 64*1024*1024 {
			return "", false
		}
		return syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(p)), int(n/2))), true
	}
	return "", false
}

var stampRE = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2})`)

func durationText(s string) (string, string) {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	if len(lines) == 0 {
		return "", "Current line has no timestamp."
	}
	current := strings.TrimSuffix(lines[len(lines)-1], "\r")
	m := stampRE.FindStringSubmatch(current)
	if m == nil {
		return "", "Current line must start with yyyy-MM-dd HH:mm:ss."
	}
	if strings.Contains(current, "[耗时：") {
		return "", "This line already has a duration."
	}
	t, e := time.ParseInLocation("2006-01-02 15:04:05", m[1], time.Local)
	if e != nil {
		return "", "Invalid current timestamp."
	}
	for i := len(lines) - 2; i >= 0; i-- {
		m = stampRE.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		prev, e := time.ParseInLocation("2006-01-02 15:04:05", m[1], time.Local)
		if e != nil {
			return "", "Invalid previous timestamp."
		}
		d := int64(t.Sub(prev) / time.Second)
		if d < 0 {
			return "", "Previous timestamp is later than current timestamp."
		}
		return fmt.Sprintf(" [耗时：%02d:%02d:%02d]", d/3600, d/60%60, d%60), ""
	}
	return "", "No previous timestamp found."
}
func copySelection() (string, bool) {
	before, _, _ := seq.Call()
	if !keys(0x11, 0x43) {
		return "", false
	}
	for i := 0; i < 100; i++ {
		time.Sleep(20 * time.Millisecond)
		v, _, _ := seq.Call()
		if v != before {
			return clipText()
		}
	}
	return "", false
}
func calc() {
	var old uintptr
	hr, _, _ := ole.NewProc("OleGetClipboard").Call(uintptr(unsafe.Pointer(&old)))
	if int32(hr) < 0 {
		message("Cannot save clipboard.")
		return
	}
	defer func() {
		ole.NewProc("OleSetClipboard").Call(old)
		if old != 0 {
			v := *(*uintptr)(unsafe.Pointer(old))
			release := *(*uintptr)(unsafe.Pointer(v + 2*unsafe.Sizeof(uintptr(0))))
			syscall.SyscallN(release, old)
		}
	}()
	fg := u.NewProc("GetForegroundWindow")
	win, _, _ := fg.Call()
	same := func() bool { w, _, _ := fg.Call(); return w == win }
	// Select only current line first; verify actual line independently.
	if !keys(0x24) {
		return
	}
	time.Sleep(80 * time.Millisecond)
	if !keys(0x10, 0x23) {
		return
	}
	time.Sleep(80 * time.Millisecond)
	current, ok := copySelection()
	if !same() {
		return
	}
	keys(0x27)
	time.Sleep(80 * time.Millisecond)
	if !ok || !stampRE.MatchString(current) || strings.ContainsAny(current, "\r\n") {
		message("Cannot read current timestamp line. Disable word wrap and place caret on a timestamp line.")
		return
	}
	// Right collapses selection at its end. Select prefix through current line.
	if !keys(0x23) {
		return
	}
	time.Sleep(80 * time.Millisecond)
	if !keys(0x11, 0x10, 0x24) {
		return
	}
	time.Sleep(100 * time.Millisecond)
	prefix, ok := copySelection()
	if !same() {
		return
	}
	keys(0x27)
	time.Sleep(80 * time.Millisecond)
	if !ok {
		message("Cannot read previous lines.")
		return
	}
	normalized := strings.ReplaceAll(prefix, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if lines[len(lines)-1] != current {
		message("Editor selection did not end at the current line. Disable word wrap or try Notepad.")
		return
	}
	out, err := durationText(prefix)
	if err != "" {
		message(err)
		return
	}
	if same() {
		typeText(out)
	}
}

type hotkey struct {
	mod uintptr
	vk  uintptr
}

func parseHotkey(s string) (hotkey, bool) {
	h := hotkey{mod: 0x4000}
	for _, part := range strings.Split(strings.ToUpper(s), "+") {
		p := strings.TrimSpace(part)
		switch p {
		case "CTRL", "CONTROL":
			h.mod |= 2
		case "ALT":
			h.mod |= 1
		case "SHIFT":
			h.mod |= 4
		case "WIN":
			h.mod |= 8
		default:
			if h.vk != 0 {
				return h, false
			}
			if len(p) == 1 && ((p[0] >= 'A' && p[0] <= 'Z') || (p[0] >= '0' && p[0] <= '9')) {
				h.vk = uintptr(p[0])
			} else {
				var n int
				if _, e := fmt.Sscanf(p, "F%d", &n); e != nil || n < 1 || n > 24 {
					return h, false
				}
				h.vk = uintptr(0x6f + n)
			}
		}
	}
	return h, h.vk != 0 && h.mod != 0x4000
}
func main() {
	runtime.LockOSThread()
	ole.NewProc("OleInitialize").Call(0)
	defer ole.NewProc("OleUninitialize").Call()
	m, _, e := k.NewProc("CreateMutexW").Call(0, 0, ptr("Local\\TimestampTyper_2026"))
	if m == 0 || e == syscall.Errno(183) {
		message("Timestamp Typer is already running. Exit the old version first.")
		return
	}
	defer k.NewProc("CloseHandle").Call(m)
	exe, _ := os.Executable()
	path := filepath.Join(filepath.Dir(exe), "timestamp.ini")
	f := "yyyy-MM-dd HH:mm:ss"
	names := []string{"Ctrl+Alt+Q", "Ctrl+Alt+W", "Ctrl+Alt+X"}
	if b, e := os.ReadFile(path); e == nil {
		for _, l := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
			p := strings.SplitN(strings.TrimSpace(l), "=", 2)
			if len(p) != 2 {
				continue
			}
			v := strings.TrimSpace(p[1])
			switch strings.ToLower(strings.TrimSpace(p[0])) {
			case "format":
				f = v
			case "timestamp_hotkey":
				names[0] = v
			case "duration_hotkey":
				names[1] = v
			case "exit_hotkey":
				names[2] = v
			}
		}
	} else {
		if e := os.WriteFile(path, []byte("timestamp_hotkey=Ctrl+Alt+Q\r\nduration_hotkey=Ctrl+Alt+W\r\nexit_hotkey=Ctrl+Alt+X\r\nformat=yyyy-MM-dd HH:mm:ss\r\n"), 0644); e != nil {
			message("Cannot create timestamp.ini: " + e.Error())
			return
		}
	}
	var hotkeys []hotkey
	for i, name := range names {
		h, ok := parseHotkey(name)
		if !ok {
			message("Invalid hotkey: " + name)
			return
		}
		r, _, _ := register.Call(0, uintptr(i+1), h.mod, h.vk)
		if r == 0 {
			message("Cannot register " + name)
			return
		}
		defer unregister.Call(0, uintptr(i+1))
		hotkeys = append(hotkeys, h)
	}
	for {
		var msg msg
		r, _, _ := getmsg.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		if msg.message != 0x312 {
			continue
		}
		if msg.wparam < 1 || msg.wparam > 3 {
			continue
		}
		if msg.wparam == 3 {
			return
		}
		now := time.Now()
		deadline := now.Add(3 * time.Second)
		for {
			down := false
			for _, v := range []uintptr{0x10, 0x11, 0x12, 0x5b, 0x5c, hotkeys[msg.wparam-1].vk} {
				s, _, _ := keyState.Call(v)
				if s&0x8000 != 0 {
					down = true
				}
			}
			if !down || time.Now().After(deadline) {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if time.Now().After(deadline) {
			continue
		}
		if msg.wparam == 2 {
			calc()
			continue
		}
		var s string
		switch strings.ToLower(f) {
		case "unix":
			s = fmt.Sprint(now.Unix())
		case "unix_ms":
			s = fmt.Sprint(now.UnixMilli())
		default:
			s = now.Format(strings.NewReplacer("yyyy", "2006", "MM", "01", "dd", "02", "HH", "15", "mm", "04", "ss", "05", "SSS", "000").Replace(f))
		}
		typeText(s)
	}
}
