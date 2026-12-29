package main

import (
	"strings"
	"testing"
)

func TestCalculate(t *testing.T) {
	for _, sep := range []string{"\r\n", "\n", "\r"} {
		text := strings.Join([]string{"2026-11-25 09:54:30 整理进展和规划", "搬移/mnt/share的内容", "闭环逻辑", "脚本commit", "开新的特性", "", "2026-11-25 10:19:36 开始干活😀", "2026-11-25 15:17:28 刷表格"}, sep)
		line := "2026-11-25 10:19:36 开始干活😀"
		start := len(toUTF16(text[:strings.Index(text, line)]))
		end := start + len(toUTF16(line))
		for _, caret := range []int{start, start + 5, start + 19, end - 2, end} {
			e, out, err := calculate(toUTF16(text), caret)
			if e != end || out != " [耗时：00:25:06]" || err != "" {
				t.Fatalf("sep=%q caret=%d end=%d out=%q err=%q", sep, caret, e, out, err)
			}
		}
	}
}
func TestEdgeCases(t *testing.T) {
	cases := []struct{ input, want, err string }{
		{"2026-12-27 23:55:00 周日\n2026-12-28 00:10:00 周一", " [耗时：00:15:00]", ""},
		{"2026-11-24 21:33:00 开始继续看dsa\n\n2026-11-25 09:17:27 到达工位", " [耗时：11:44:27]", ""},
		{"2026-11-23 01:00:00\n2026-11-25 02:01:02", " [耗时：49:01:02]", ""},
		{"2026-11-25 09:00:00\n普通文字 2026-11-25 09:20:00\n 2026-11-25 09:30:00\n2026-11-25 10:00:00", " [耗时：01:00:00]", ""},
		{"2026-11-25 09:00:00\n2026-99-25 09:30:00\n2026-11-25 10:00:00", " [耗时：01:00:00]", ""},
		{"2026-11-25 09:00:00\n2026-11-25 10:00:00 [耗时：01:00:00]", "", "This line already has a duration."},
		{"2026-11-25 09:00:00", "", "No previous timestamp found."},
		{"2026-11-25 10:00:00\n2026-11-25 09:00:00", "", "Previous timestamp is later than the current timestamp."},
		{"2026-11-25 09:00:00\nnot a timestamp", "", "Current logical line must start with yyyy-MM-dd HH:mm:ss."},
	}
	for _, c := range cases {
		b := toUTF16(c.input)
		_, out, e := calculate(b, len(b))
		if out != c.want || e != c.err {
			t.Errorf("%q: %q %q", c.input, out, e)
		}
	}
}
