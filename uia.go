package main

import (
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

// Windows UI Automation COM interfaces. Calls run on an MTA thread.
var aut = syscall.NewLazyDLL("oleaut32.dll")
var clsAutomation = syscall.GUID{Data1: 0xff48dba4, Data2: 0x60ef, Data3: 0x4201, Data4: [8]byte{0xaa, 0x87, 0x54, 0x10, 0x3e, 0xef, 0x59, 0x4e}}
var iidAutomation = syscall.GUID{Data1: 0x30cbe57d, Data2: 0xd9d0, Data3: 0x452a, Data4: [8]byte{0xab, 0x13, 0x7a, 0xc5, 0xac, 0x48, 0x25, 0xee}}
var iidText2 = syscall.GUID{Data1: 0x506a921a, Data2: 0xfcc9, Data3: 0x409f, Data4: [8]byte{0xb2, 0x3b, 0x37, 0xeb, 0x74, 0x10, 0x68, 0x72}}

//go:uintptrescapes
func com(p uintptr, i int, args ...uintptr) uintptr {
	v := *(*uintptr)(unsafe.Pointer(p))
	f := *(*uintptr)(unsafe.Pointer(v + uintptr(i)*unsafe.Sizeof(p)))
	a := append([]uintptr{p}, args...)
	r, _, _ := syscall.SyscallN(f, a...)
	return r
}
func good(hr uintptr) bool { return int32(hr) >= 0 }
func release(p uintptr) {
	if p != 0 {
		com(p, 2)
	}
}

//go:uintptrescapes
func outp(p uintptr, i int, args ...uintptr) uintptr {
	var v uintptr
	args = append(args, uintptr(unsafe.Pointer(&v)))
	if !good(com(p, i, args...)) {
		return 0
	}
	return v
}
func rangeText(r uintptr, max int32) (string, bool) {
	var b uintptr
	if !good(com(r, 12, uintptr(uint32(max)), uintptr(unsafe.Pointer(&b)))) {
		return "", false
	}
	if b == 0 {
		return "", true
	}
	defer aut.NewProc("SysFreeString").Call(b)
	n, _, _ := aut.NewProc("SysStringLen").Call(b)
	if n > 16*1024*1024 {
		return "", false
	}
	return decode(unsafe.Slice((*uint16)(unsafe.Pointer(b)), int(n))), true
}
func rangeMove(r uintptr, endpoint int, src uintptr, srcEnd int) bool {
	return good(com(r, 15, uintptr(endpoint), src, uintptr(srcEnd)))
}
func compareEnd(r uintptr, endpoint int, src uintptr, srcEnd int) (int32, bool) {
	var x int32
	ok := good(com(r, 5, uintptr(endpoint), src, uintptr(srcEnd), uintptr(unsafe.Pointer(&x))))
	return x, ok
}
func caretRange(p uintptr) uintptr {
	var active int32
	var r uintptr
	if !good(com(p, 10, uintptr(unsafe.Pointer(&active)), uintptr(unsafe.Pointer(&r)))) || active == 0 {
		release(r)
		return 0
	}
	return r
}

// TextPattern 1 can expose the caret as a degenerate selection even when
// TextPattern2 is unavailable. Do not accept a nonempty selection.
func selectionCaret(p uintptr) (uintptr, bool) {
	arr := outp(p, 3)
	if arr == 0 {
		return 0, false
	}
	defer release(arr)
	var n int32
	if !good(com(arr, 3, uintptr(unsafe.Pointer(&n)))) || n != 1 {
		return 0, false
	}
	r := outp(arr, 4, 0)
	if r == 0 {
		return 0, false
	}
	x, ok := compareEnd(r, 0, r, 1)
	if !ok || x != 0 {
		release(r)
		return 0, false
	}
	return r, true
}

var iidText1 = syscall.GUID{Data1: 0x32eba289, Data2: 0x3583, Data3: 0x42c9, Data4: [8]byte{0x9c, 0x59, 0x3b, 0x6d, 0x9a, 0x1e, 0x9b, 0x6a}}

func findRange(r uintptr, s string) uintptr {
	b := toUTF16(s)
	if len(b) == 0 {
		return 0
	}
	v, _, _ := aut.NewProc("SysAllocStringLen").Call(uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if v == 0 {
		return 0
	}
	defer aut.NewProc("SysFreeString").Call(v)
	return outp(r, 8, v, 0, 0)
}
func automation(w, h uintptr) (bool, string) {
	type result struct {
		done bool
		e    string
	}
	ch := make(chan result, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		done, e := automationMTA(w, h)
		ch <- result{done, e}
	}()
	r := <-ch
	return r.done, r.e
}
func automationMTA(w, h uintptr) (bool, string) {
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 0)
	if !good(hr) {
		return false, ""
	}
	defer ole.NewProc("CoUninitialize").Call()
	var a uintptr
	hr, _, _ = ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&clsAutomation)), 0, 1, uintptr(unsafe.Pointer(&iidAutomation)), uintptr(unsafe.Pointer(&a)))
	if !good(hr) || a == 0 {
		return false, ""
	}
	defer release(a)
	el := outp(a, 8)
	if el == 0 {
		return false, ""
	}
	defer release(el)
	// Only extend the browser path. Local editors retain the V6 behavior.
	web := browserClass(cls(w))
	p := outp(el, 14, 10024, uintptr(unsafe.Pointer(&iidText2)))
	var caret uintptr
	useText1 := false
	if p != 0 {
		caret = caretRange(p)
	}
	if web && caret == 0 {
		release(p)
		p = outp(el, 14, 10014, uintptr(unsafe.Pointer(&iidText1)))
		if p != 0 {
			caret, _ = selectionCaret(p)
			useText1 = true
		}
	}
	if p == 0 {
		return false, ""
	}
	defer release(p)
	if caret == 0 {
		return false, ""
	}
	defer release(caret)
	if web {
		selected, ok := selectionCaret(p)
		if !ok {
			return false, ""
		}
		cmp, ok := compareEnd(selected, 0, caret, 0)
		release(selected)
		if !ok || cmp != 0 {
			return false, ""
		}
	}
	doc := outp(p, 7)
	if doc == 0 {
		return false, ""
	}
	defer release(doc)
	prefix := outp(doc, 3)
	if prefix == 0 {
		return false, ""
	}
	defer release(prefix)
	if !rangeMove(prefix, 1, caret, 0) {
		return false, ""
	}
	before, ok := rangeText(prefix, -1)
	if !ok {
		return false, ""
	}
	suffix := outp(doc, 3)
	if suffix == 0 {
		return false, ""
	}
	defer release(suffix)
	if !rangeMove(suffix, 0, caret, 0) {
		return false, ""
	}
	after, ok := rangeText(suffix, 65536)
	if !ok {
		return false, ""
	}
	tail := after
	if i := strings.IndexAny(tail, "\r\n"); i >= 0 {
		tail = tail[:i]
	} else if len(toUTF16(after)) >= 65536 {
		return false, ""
	}
	b := toUTF16(before)
	combined := append(b, toUTF16(tail)...)
	_, out, e := calculate(combined, len(b))
	if e != "" {
		return true, e
	}
	end := caret
	if tail != "" {
		found := findRange(suffix, tail)
		if found == 0 {
			return false, ""
		}
		defer release(found)
		v, ok := compareEnd(found, 0, caret, 0)
		if !ok || v != 0 {
			return false, ""
		}
		actual, ok := rangeText(found, -1)
		if !ok || actual != tail {
			return false, ""
		}
		if !rangeMove(found, 0, found, 1) {
			return false, ""
		}
		end = found
	}
	if !sameFocus(w, h) {
		return true, ""
	}
	var now uintptr
	if useText1 {
		now, _ = selectionCaret(p)
	} else {
		now = caretRange(p)
	}
	if now == 0 {
		return true, ""
	}
	defer release(now)
	v, ok := compareEnd(now, 0, caret, 0)
	if !ok || v != 0 {
		return true, ""
	}
	if !good(com(end, 16)) {
		return false, ""
	}
	if sameFocus(w, h) {
		typeText(out)
	}
	return true, ""
}
