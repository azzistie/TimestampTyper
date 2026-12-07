TimestampTyper V6 - Windows x64

Upgrade: Exit V5 with Ctrl+Alt+X (or configured exit shortcut). Put V6 EXE beside your existing timestamp.ini and snippets.ini. Do not overwrite your own settings. Restart after editing INI files (UTF-8).

Existing shortcuts and settings:
Ctrl+Alt+Q: timestamp, Ctrl+Alt+W: duration, Ctrl+Alt+X: exit. Custom text shortcuts in snippets.ini remain unchanged. Duration parsing, native editor access, and UI Automation files are unchanged. The new input method also applies where the existing duration feature uses typeText. It does not add support for web editors whose text/caret cannot be accessed by the existing duration feature.

New optional timestamp.ini settings (defaults apply even if absent):
input_mode=auto
key_delay_ms=12
paste_restore_ms=500
paste_restore_clipboard=true

Modes: auto detects common browser window classes and uses paste there; other apps use original batched Unicode keyboard input. paste forces clipboard paste; paced forces individual Unicode characters (one scalar per batch) with configurable interval (1-1000 ms); keyboard forces original batched Unicode input. SendInput counts are checked; no automatic retry after injection to avoid duplicate text. If clipboard cannot be opened or safely backed up, paste falls back to paced input before attempting injection. Browser detection is class-based and does not cover every browser/WebView.

Paste uses one Ctrl+V with CF_UNICODETEXT. It takes a snapshot of supported clipboard formats (max 16 MiB), waits 500 ms by default after submitting paste, then restores if clipboard sequence number has not changed. This is a timed best-effort restore, not confirmation that a browser has consumed the data. Slow pages may need paste_restore_ms=1000 or 2000 (100-10000 accepted). While restoring, subsequent shortcuts wait in the message queue. Unsupported/opaque formats cause paced fallback rather than overwriting the clipboard. Set paste_restore_clipboard=false only if willing to replace clipboard contents with the inserted string; this avoids restore timing issues and may be useful for diagnosing a slow page. Clipboard managers/history may retain the inserted text. If the editor blocks paste, use input_mode=paced with key_delay_ms=30 or higher; some editors may still be incompatible. No automatic paste verification is possible without editor-specific access.

Build (Go 1.23):
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -H=windowsgui' -o TimestampTyper_v6.exe main.go logic.go editor.go uia.go snippets.go input_policy.go text_input.go
Test:
go test -v logic.go logic_test.go snippets.go snippets_test.go input_policy.go input_policy_test.go

All seven test functions passed on Linux; Windows x64 cross-compilation passed. Real Windows/browser interaction, clipboard restoration and actual latency have not been tested. EXE unsigned. The actual website was not provided, so exact cause of lost characters is not proven.
