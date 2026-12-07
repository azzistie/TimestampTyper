package main

import "testing"

func TestWebPlan(t *testing.T) {
	head := "2026-11-25 09:54:30 整理进展和规划\r\n搬移/mnt/share的内容\r\n\r\n闭环逻辑\r\n"
	line := "2026-11-25 10:19:36 开始干活😀很长的一行"
	rest := "\r\n2026-11-25 15:17:28 刷表格"
	for _, cut := range []int{0, 10, 19, len("2026-11-25 10:19:36 开始"), len(line)} {
		p, s := head+line[:cut], line[cut:]+rest
		exp, out, e := webPlan(p, s)
		if e != "" || exp != normalizeWeb(head+line) || out != " [耗时：00:25:06]" {
			t.Fatalf("cut=%d exp=%q out=%q err=%q", cut, exp, out, e)
		}
	}
	exp, out, e := webPlan(head, line) // last line, no final newline
	if e != "" || exp != normalizeWeb(head+line) || out != " [耗时：00:25:06]" {
		t.Fatal(exp, out, e)
	}
}
func TestWebPlanFailures(t *testing.T) {
	for _, tc := range [][2]string{
		{"", "2026-11-25 10:19:36"},
		{"2026-11-25 09:54:30\n", "普通文本"},
		{"普通文本\n", "2026-11-25 10:19:36"},
		{"2026-11-25 09:54:30\n", "2026-11-25 10:19:36 [耗时：00:25:06]"},
	} {
		if _, _, e := webPlan(tc[0], tc[1]); e == "" {
			t.Fatal("expected error", tc)
		}
	}
}
func TestWebPosition(t *testing.T) {
	start := "old\n2026-11-25 10:19:36 "
	expected := start + "abcdef"
	for _, tc := range []struct {
		candidate  string
		valid, end bool
	}{
		{start, true, false}, {start + "abc", true, false}, {expected, true, true},
		{"old\r\n2026-11-25 10:19:36 abcdef", true, true},
		{expected + "\nnext", false, false}, {"other", false, false}, {start + "abX", false, false},
	} {
		v, e := webPosition(start, expected, tc.candidate)
		if v != tc.valid || e != tc.end {
			t.Fatal(tc, v, e)
		}
	}
}
