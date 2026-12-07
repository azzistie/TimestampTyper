package main

import "testing"

func TestInputPolicy(t *testing.T) {
	for _, tc := range []struct{ mode, class, want string }{
		{"auto", "Chrome_WidgetWin_1", "paste"}, {"auto", "MozillaWindowClass", "paste"}, {"auto", "IEFrame", "paste"}, {"auto", "Notepad", "keyboard"}, {"auto", "Notepad++", "keyboard"}, {"auto", "ApplicationFrameWindow", "keyboard"}, {"paced", "Chrome_WidgetWin_1", "paced"}, {"paste", "CustomEditor", "paste"}, {"keyboard", "Chrome_WidgetWin_1", "keyboard"},
	} {
		if got := inputPolicy(tc.mode, tc.class); got != tc.want {
			t.Errorf("%+v got %s", tc, got)
		}
	}
}
func TestRestorableFormat(t *testing.T) {
	for _, tc := range []struct {
		id   uintptr
		name string
		want bool
	}{
		{13, "", true}, {16, "", true}, {8, "", true}, {15, "", true}, {2, "", false}, {14, "", false}, {0xc001, "HTML Format", true}, {0xc004, "Preferred DropEffect", true}, {0xc005, "FileNameW", true}, {0xc002, "Ole Private Data", false}, {0xc003, "unknown", false}, {0x200, "", false},
	} {
		if got := restorableFormat(tc.id, tc.name); got != tc.want {
			t.Errorf("%+v got %v", tc, got)
		}
	}
}
