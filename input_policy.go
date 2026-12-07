package main

import "strings"

func browserClass(class string) bool {
	c := strings.ToLower(class)
	return strings.HasPrefix(c, "chrome_widgetwin_") || strings.HasPrefix(c, "mozilla") || c == "ieframe" || c == "opera_window_class"
}

func inputPolicy(mode, class string) string {
	if mode == "auto" {
		if browserClass(class) {
			return "paste"
		}
		return "keyboard"
	}
	return mode
}

// Only copy clipboard formats that have a documented or commonly used
// self-contained HGLOBAL representation. Unknown/private/OLE formats are
// deliberately not overwritten when clipboard preservation is enabled.
func restorableFormat(id uintptr, name string) bool {
	switch id {
	case 1, 4, 7, 8, 11, 12, 13, 15, 16, 17: // text, SYLK, OEM, DIB, RIFF, WAVE, Unicode, HDROP, locale, DIBV5
		return true
	}
	if id < 0xc000 || id > 0xffff {
		return false
	}
	switch strings.ToLower(name) {
	case "html format", "rich text format", "rich text format without objects", "csv", "png", "jfif", "gif", "unicode text", "text/html", "text/plain", "text/rtf", "preferred dropeffect", "filenamew", "filename":
		return true
	}
	return false
}
