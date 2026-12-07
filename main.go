package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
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
var mapVK = u.NewProc("MapVirtualKeyW")
var box = u.NewProc("MessageBoxW")

func ptr(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func message(s string) {
	box.Call(0, uintptr(unsafe.Pointer(ptr(s))), uintptr(unsafe.Pointer(ptr("Timestamp Typer"))), 0x40)
}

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

func extended(v uint16) uint32 {
	if v >= 0x21 && v <= 0x28 {
		return 1
	}
	return 0
}
func scanCode(v uint16) uint16 {
	r, _, _ := mapVK.Call(uintptr(v), 0)
	return uint16(r)
}
func keys(vs ...uint16) bool {
	a := make([]input, 0, len(vs)*2)
	for _, v := range vs {
		a = append(a, input{kind: 1, vk: v, scan: scanCode(v), flags: extended(v)})
	}
	for i := len(vs) - 1; i >= 0; i-- {
		a = append(a, input{kind: 1, vk: vs[i], scan: scanCode(vs[i]), flags: 2 | extended(vs[i])})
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

var clipboardFallback bool
var browserDOMBridge bool

func main() {
	runtime.LockOSThread()
	diagnostic("V13 startup")
	ole.NewProc("OleInitialize").Call(0)
	defer ole.NewProc("OleUninitialize").Call()
	m, _, e := k.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(ptr("Local\\TimestampTyper_2026"))))
	if m == 0 || e == syscall.Errno(183) {
		diagnostic("Startup rejected: existing instance or mutex error")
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
			case "input_mode":
				if x := strings.ToLower(v); x == "auto" || x == "keyboard" || x == "paced" || x == "paste" {
					inputMode = x
				}
			case "key_delay_ms":
				if n, e := strconv.Atoi(v); e == nil && n >= 1 && n <= 1000 {
					keyDelay = time.Duration(n) * time.Millisecond
				}
			case "paste_restore_ms":
				if n, e := strconv.Atoi(v); e == nil && n >= 100 && n <= 10000 {
					pasteRestoreDelay = time.Duration(n) * time.Millisecond
				}
			case "paste_restore_clipboard":
				preserveClipboard = !strings.EqualFold(v, "false")
			case "web_clipboard_policy":
				if policy, ok := parseWebClipboardPolicy(v); ok {
					webClipboardPolicy = policy
				}
			case "browser_dom_bridge":
				browserDOMBridge = strings.EqualFold(v, "true")
			case "clipboard_fallback":
				clipboardFallback = strings.EqualFold(v, "true")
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
		if e := os.WriteFile(path, []byte("timestamp_hotkey=Ctrl+Alt+Q\r\nduration_hotkey=Ctrl+Alt+W\r\nexit_hotkey=Ctrl+Alt+X\r\nformat=yyyy-MM-dd HH:mm:ss\r\nclipboard_fallback=false\r\ninput_mode=auto\r\nkey_delay_ms=12\r\npaste_restore_ms=500\r\npaste_restore_clipboard=true\r\nweb_clipboard_policy=ask\r\n"), 0644); e != nil {
			message("Cannot create timestamp.ini: " + e.Error())
			return
		}
	}
	hotkeys := make([]hotkey, len(names))
	var registrationWarnings []string
	var registered int
	for i, name := range names {
		h, ok := parseHotkey(name)
		if !ok {
			registrationWarnings = append(registrationWarnings, "Invalid hotkey: "+name)
			continue
		}
		r, _, _ := register.Call(0, uintptr(i+1), h.mod, h.vk)
		if r == 0 {
			registrationWarnings = append(registrationWarnings, "Cannot register "+name+" (possibly in use)")
			continue
		}
		defer unregister.Call(0, uintptr(i+1))
		hotkeys[i] = h
		registered++
	}
	if len(registrationWarnings) > 0 {
		diagnostic(strings.Join(registrationWarnings, "; "))
		message(strings.Join(registrationWarnings, "\n") + "\nOther successfully registered shortcuts remain active.")
	}
	diagnostic(fmt.Sprintf("Core shortcuts registered: %d/3; input_mode=%s; browser_dom_bridge=%t", registered, inputMode, browserDOMBridge))
	if registered == 0 {
		return
	}
	// Register optional text shortcuts after the three original shortcuts.
	// A bad snippet must not prevent the original features from running.
	snippetText := make(map[uintptr]string)
	entries, snippetErr := loadSnippets(filepath.Join(filepath.Dir(exe), "snippets.ini"))
	var warnings []string
	if snippetErr != nil {
		warnings = append(warnings, snippetErr.Error())
	}
	used := make(map[hotkey]bool)
	for _, h := range hotkeys {
		if h.vk != 0 {
			used[h] = true
		}
	}
	for _, entry := range entries {
		h, ok := parseHotkey(entry.Name)
		if !ok || used[h] {
			warnings = append(warnings, fmt.Sprintf("line %d: invalid or duplicate hotkey %s", entry.Line, entry.Name))
			continue
		}
		id := uintptr(len(hotkeys) + 1)
		if id > 0xbfff {
			warnings = append(warnings, "Too many hotkeys.")
			break
		}
		r, _, _ := register.Call(0, id, h.mod, h.vk)
		if r == 0 {
			warnings = append(warnings, fmt.Sprintf("line %d: cannot register %s (possibly in use)", entry.Line, entry.Name))
			continue
		}
		defer unregister.Call(0, id)
		used[h] = true
		hotkeys = append(hotkeys, h)
		snippetText[id] = entry.Text
	}
	if len(warnings) > 0 {
		message("snippets.ini: some text shortcuts were not loaded. Original shortcuts remain active.\n" + strings.Join(warnings, "\n"))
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
		if msg.wparam < 1 || msg.wparam > uintptr(len(hotkeys)) {
			continue
		}
		if hotkeys[msg.wparam-1].vk == 0 {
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
			time.Sleep(3 * time.Millisecond)
		}
		if time.Now().After(deadline) {
			continue
		}
		// The optional browser companion handles Q/W directly in the DOM.
		if browserDOMBridge && (msg.wparam == 1 || msg.wparam == 2) {
			w, h := focused()
			if browserClass(cls(w)) && sameFocus(w, h) {
				diagnostic(fmt.Sprintf("DOM bridge action=%d", msg.wparam))
				if !keys(0x11, 0x12, 0x10, uint16(0x76+msg.wparam)) {
					diagnostic("DOM bridge key submission failed")
				}
				continue
			}
		}
		if msg.wparam == 2 {
			diagnostic("W start")
			calc()
			diagnostic("W return")
			continue
		}
		if msg.wparam >= 4 {
			typeText(snippetText[msg.wparam])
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
		diagnostic("Q start")
		if typeText(s) {
			diagnostic("Q return: submitted")
		} else {
			diagnostic("Q return: failed or unconfirmed")
		}
	}
}
