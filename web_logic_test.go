package main

import (
	"strings"
	"testing"
)

type fakeBrowser struct {
	text                            []rune
	pos, wrap                       int
	failAfter, failBefore, wrongEnd bool
	copies                          int
}

func (f *fakeBrowser) copyBefore() (string, bool) {
	f.copies++
	if f.failBefore {
		return "", false
	}
	return string(f.text[:f.pos]), f.pos > 0
}
func (f *fakeBrowser) copyAfter() (string, bool) {
	if f.failAfter {
		return "", false
	}
	return string(f.text[f.pos:]), f.pos < len(f.text)
}
func (f *fakeBrowser) moveDocumentEnd() bool { f.pos = len(f.text); return true }
func (f *fakeBrowser) moveRight() bool {
	if f.pos < len(f.text) {
		f.pos++
		return true
	}
	return false
}
func (f *fakeBrowser) moveEnd() bool {
	if f.wrongEnd {
		f.pos = len(f.text)
		return true
	}
	start, end := f.pos, f.pos
	for start > 0 && f.text[start-1] != '\n' {
		start--
	}
	for end < len(f.text) && f.text[end] != '\n' {
		end++
	}
	if f.wrap > 0 {
		next := start + ((f.pos-start)/f.wrap+1)*f.wrap
		if next < end {
			end = next
		}
	}
	f.pos = end
	return true
}
func TestBrowserDurationNavigation(t *testing.T) {
	head := "2026-11-25 09:54:30 整理进展和规划\n搬移/mnt/share的内容\n\n闭环逻辑\n"
	line := "2026-11-25 10:19:36 开始干活😀很长的一行"
	tail := "\n2026-11-25 15:17:28 刷表格"
	for _, rest := range []string{"", tail, "\n"} {
		for _, cut := range []int{0, 1, 10, 19, 23, len([]rune(line))} {
			for _, wrap := range []int{0, 12} {
				f := &fakeBrowser{text: []rune(head + line + rest), pos: len([]rune(head)) + cut, wrap: wrap}
				out, e := planBrowser(f)
				if e != "" || out != " [耗时：00:25:06]" || f.pos != len([]rune(head+line)) {
					t.Fatalf("rest=%q cut=%d wrap=%d out=%q err=%q pos=%d", rest, cut, wrap, out, e, f.pos)
				}
			}
		}
	}
}
func TestBrowserCopyFailureDoesNotInsert(t *testing.T) {
	head := "2026-11-25 09:54:30 x\n普通行\n"
	line := "2026-11-25 10:19:36 y"
	text := []rune(head + line + "\nmore")
	for _, f := range []*fakeBrowser{{text: text, pos: len([]rune(head)) + 5, failAfter: true}, {text: text, pos: len([]rune(head)) + 5, failBefore: true}, {text: text, pos: len([]rune(head)) + 5, wrongEnd: true}} {
		out, e := planBrowser(f)
		if out != "" || e == "" {
			t.Fatal(out, e)
		}
	}
}
func TestBrowserInvalidTimestampAndDuplicate(t *testing.T) {
	for _, s := range []string{"2026-11-25 09:54:30 first", "2026-11-25 09:54:30 x\n普通行", "2026-11-25 09:54:30 x\n2026-11-25 10:19:36 y [耗时：00:25:06]"} {
		f := &fakeBrowser{text: []rune(s), pos: len([]rune(s))}
		out, e := planBrowser(f)
		if out != "" || e == "" {
			t.Fatal(s, out, e)
		}
	}
}
func TestBrowserCRLF(t *testing.T) {
	if normalizeWeb("a\r\nb\rc\n") != "a\nb\nc\n" {
		t.Fatal("normalization")
	}
	if strings.Contains(normalizeWeb("a\r\nb"), "\r") {
		t.Fatal("CR")
	}
}
