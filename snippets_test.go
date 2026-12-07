package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseSnippets(t *testing.T) {
	input := "\ufeff# comment\r\n; disabled\n\n Ctrl+Alt+1 =  [重要] 😀  \r\nCtrl+Shift+F2=a=b=c\\path\\n\nCtrl+Alt+3=下一步规划："
	want := []snippet{
		{"Ctrl+Alt+1", "  [重要] 😀  ", 4},
		{"Ctrl+Shift+F2", "a=b=c\\path\\n", 5},
		{"Ctrl+Alt+3", "下一步规划：", 6},
	}
	got, err := parseSnippets(input)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, %v; want %#v", got, err, want)
	}
}
func TestInvalidSnippets(t *testing.T) {
	for _, s := range []string{"Ctrl+Alt+1", "=text", "Ctrl+Alt+1=", "Ctrl+Alt+1=x\x00y", "Ctrl+Alt+1=x\ry", "\xff"} {
		if _, err := parseSnippets(s); err == nil {
			t.Errorf("accepted invalid config %q", s)
		}
	}
}
func TestLoadSnippets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snippets.ini")
	got, err := loadSnippets(path)
	if err != nil || len(got) != 0 {
		t.Fatalf("defaults: %v, %v", got, err)
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != defaultSnippets {
		t.Fatalf("default file: %q, %v", b, err)
	}
	input := "Ctrl+Alt+1=测试\nCtrl+Alt+2=more"
	if err := os.WriteFile(path, []byte(input), 0644); err != nil {
		t.Fatal(err)
	}
	got, err = loadSnippets(path)
	if err != nil || len(got) != 2 || got[0].Text != "测试" {
		t.Fatalf("configured: %v, %v", got, err)
	}
	b, err = os.ReadFile(path)
	if err != nil || string(b) != input {
		t.Fatalf("config overwritten: %q, %v", b, err)
	}
}
