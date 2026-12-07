package main

import (
	"strings"
	"testing"
)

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
	if normalizeWeb("a\r\nb\rc\u2028d\u2029e\vf\n") != "a\nb\nc\nd\ne\nf\n" {
		t.Fatal("normalization")
	}
}
func TestBrowserRichTextChars(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
		err  string
	}{
		{
			name: "nbsp between date and time",
			text: "2026-11-25\u00a009:54:30 整理\n2026-11-25\u00a010:19:36 开始干活",
			want: " [耗时：00:25:06]",
		},
		{
			name: "slate bom and zero-width spaces",
			text: "\ufeff2026-11-25 09:54:30 整理\n普通行\n\u200b2026-11-25\u2060 10:19:36 开始干活\u200b",
			want: " [耗时：00:25:06]",
		},
		{
			name: "unicode line separator",
			text: "2026-11-25 09:54:30 整理\u2028\u200b2026-11-25\u00a010:19:36 开始干活",
			want: " [耗时：00:25:06]",
		},
		{
			name: "leading nbsp still skipped as indented line",
			text: "2026-11-25 09:00:00 整理\n\u00a02026-11-25 09:30:00 缩进\n2026-11-25 10:00:00 结束",
			want: " [耗时：01:00:00]",
		},
		{
			name: "leading nbsp on current line still rejected",
			text: "2026-11-25 09:00:00 整理\n\u00a02026-11-25 10:00:00 缩进",
			err:  "Current logical line must start with yyyy-MM-dd HH:mm:ss.",
		},
		{
			name: "fullwidth Chinese colons from IME in both lines",
			text: "2026-12-07 21：50：00 整理\n普通行\n2026-12-07 22：23：22 ",
			want: " [耗时：00:33:22]",
		},
		{
			name: "fullwidth colons preserve duplicate duration marker",
			text: "2026-12-07 21：50：00 整理\n2026-12-07 22：23：22 [耗时：00:33:22]",
			err:  "This line already has a duration.",
		},
	}
	for _, tc := range cases {
		f := &fakeBrowser{text: []rune(tc.text), pos: len([]rune(tc.text))}
		out, e := planBrowser(f)
		if out != tc.want || e != tc.err {
			t.Errorf("%s: got out=%q err=%q, want out=%q err=%q", tc.name, out, e, tc.want, tc.err)
		}
	}
}
func TestDescribeWebPrefixPrivacy(t *testing.T) {
	raw := "\u200b2026-11-25\u00a009:54:30 秘密内容\n2026-11-25 10:19"
	f := &fakeBrowser{text: []rune(raw), pos: len([]rune(raw))}
	_, err, detail := planBrowserDetailed(f)
	if err == "" || detail == "" {
		t.Fatalf("expected error and detail, got err=%q detail=%q", err, detail)
	}
	if strings.Contains(detail, "秘密") || strings.Contains(detail, "2026") || strings.Contains(detail, "10:19") {
		t.Fatalf("detail leaked document content: %s", detail)
	}
	if !strings.Contains(detail, "stripped_zw=1") || !strings.Contains(detail, "norm_ws=1") || !strings.Contains(detail, `shape="dddd-dd-dd_dd:dd"`) {
		t.Fatalf("unexpected detail: %s", detail)
	}
}
