package main

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

// The separate file leaves all existing timestamp.ini settings untouched.
const defaultSnippets = "# One shortcut per line: Hotkey=Text\r\n# Remove the leading # to enable an example. Save as UTF-8 and restart.\r\n# Ctrl+Alt+1=[重要]\r\n# Ctrl+Alt+2=下一步规划：\r\n# Ctrl+Alt+3=待确认：\r\n"

type snippet struct {
	Name string
	Text string
	Line int
}

// Values are literal: only the first '=' separates the shortcut and text.
// Preserve spaces, other '=' characters and backslashes in the value.
func parseSnippets(data string) ([]snippet, error) {
	if !utf8.ValidString(data) {
		return nil, fmt.Errorf("save snippets.ini as UTF-8")
	}
	data = strings.TrimPrefix(data, "\ufeff")
	var out []snippet
	for i, raw := range strings.Split(data, "\n") {
		line := strings.TrimSuffix(raw, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" || value == "" {
			return nil, fmt.Errorf("line %d: expected Hotkey=Text (nonempty text)", i+1)
		}
		if strings.ContainsAny(value, "\x00\r") {
			return nil, fmt.Errorf("line %d: text must be a single line without NUL", i+1)
		}
		out = append(out, snippet{Name: key, Text: value, Line: i + 1})
	}
	return out, nil
}

func loadSnippets(path string) ([]snippet, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		// Never overwrite a file created by another process between read and create.
		f, createErr := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if os.IsExist(createErr) {
			b, err = os.ReadFile(path)
		} else if createErr != nil {
			return nil, createErr
		} else {
			_, writeErr := f.WriteString(defaultSnippets)
			closeErr := f.Close()
			if writeErr != nil {
				return nil, writeErr
			}
			if closeErr != nil {
				return nil, closeErr
			}
			b, err = []byte(defaultSnippets), nil
		}
	}
	if err != nil {
		return nil, err
	}
	return parseSnippets(string(b))
}
