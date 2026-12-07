package main

import "testing"

type fakeBrowser struct {
	text   []rune
	pos    int
	fail   bool
	copies int
}

func (f *fakeBrowser) moveEnd() bool {
	for f.pos < len(f.text) && f.text[f.pos] != '\n' {
		f.pos++
	}
	return true
}
func (f *fakeBrowser) copyBefore() (string, bool) { f.copies++; return string(f.text[:f.pos]), !f.fail }
func TestBrowserOneCopy(t *testing.T) {
	head := "2026-11-25 09:54:30 整理进展和规划\n搬移/mnt/share的内容\n\n闭环逻辑\n"
	line := "2026-11-25 10:19:36 开始干活😀很长的一行"
	for _, tail := range []string{"", "\n", "\n2026-11-25 15:17:28 刷表格"} {
		for _, cut := range []int{0, 1, 10, 19, 23, len([]rune(line))} {
			f := &fakeBrowser{text: []rune(head + line + tail), pos: len([]rune(head)) + cut}
			out, e := planBrowser(f)
			if e != "" || out != " [耗时：00:25:06]" || f.pos != len([]rune(head+line)) || f.copies != 1 {
				t.Fatalf("cut=%d out=%q err=%q copies=%d", cut, out, e, f.copies)
			}
		}
	}
}
func TestBrowserCopyFailure(t *testing.T) {
	f := &fakeBrowser{text: []rune("2026-11-25 09:54:30 x\n2026-11-25 10:19:36 y"), pos: 30, fail: true}
	out, e := planBrowser(f)
	if out != "" || e == "" {
		t.Fatal(out, e)
	}
}
func TestBrowserCRLF(t *testing.T) {
	if normalizeWeb("a\r\nb\rc\n") != "a\nb\nc\n" {
		t.Fatal("normalization")
	}
}
