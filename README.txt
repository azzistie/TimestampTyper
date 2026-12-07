TimestampTyper V7 - Windows x64

Upgrade: Exit V6 using Ctrl+Alt+X (or configured exit hotkey). Copy TimestampTyper_v7.exe into the directory containing your existing timestamp.ini and snippets.ini. Do not overwrite your settings. No additional configuration or browser extension required. Restart after changing INI files.

Ctrl+Alt+Q: timestamp; Ctrl+Alt+W: duration; Ctrl+Alt+X: exit. All existing shortcut and input-mode settings remain unchanged. V6 timestamp/snippet input and native editor implementations are unchanged. Browser Ctrl+Alt+W first tries UI Automation TextPattern2 and TextPattern1 (collapsed selection), then a browser-specific clipboard fallback if direct text/caret access is unavailable or cannot identify the timestamps. This browser fallback is automatic even when clipboard_fallback=false (that setting still controls the old legacy fallback in other applications).

Browser fallback requires ordinary editable text and standard Windows editing shortcuts: Home, Ctrl+Shift+Home, Ctrl+Shift+End, Ctrl+C, Left/Right, End. It copies the prefix and suffix of the document, computes the duration using logical line breaks, then independently verifies the expected document prefix at the insertion point. For wrapped lines it advances across visual rows, up to 32 attempts, verifying each prefix. It restores supported clipboard formats before calling the unchanged V6 text input routine. It never rewrites the entire document and aborts before insertion if the copied data or position cannot be verified. It can temporarily select text and scroll; UI Automation mode avoids the clipboard selection. Keep focus inside the editor, avoid selecting text manually, and do not type, switch tabs or copy during the operation. If clipboard preservation fails because it contains opaque formats, copy a small plain-text string from a local editor first. Clipboard history may retain intermediate selections. Some web editors intercept copy/navigation keys or expose only visible text; these are not guaranteed to work. If the error persists, provide browser name, website/editor name and exact new error. Disabling word wrap may help with editors that use custom visual navigation.

Existing optional V6 input settings (defaults apply if absent):
input_mode=auto
key_delay_ms=12
paste_restore_ms=500
paste_restore_clipboard=true
clipboard_fallback=false

Build:
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -H=windowsgui' -o TimestampTyper_v7.exe main.go logic.go editor.go uia.go snippets.go input_policy.go text_input.go web_logic.go web_editor.go
Tests:
go test -v logic.go logic_test.go snippets.go snippets_test.go input_policy.go input_policy_test.go web_logic.go web_logic_test.go

All 10 Go test functions passed on Linux; Windows x64 cross-compilation passed. Browser and Windows runtime integration, response speed, and actual clipboard restore behavior have not been tested in a real Windows desktop. Unsigned executable.
