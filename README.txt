TimestampTyper V4 - Windows x64

1. Exit V3 (Ctrl+Alt+X by default, or its configured exit hotkey).
2. Keep TimestampTyper_v4.exe in a writable folder. Run it. It reads timestamp.ini from the EXE folder, or creates it if absent.
3. Ctrl+Alt+Q: insert current system local time.
   Ctrl+Alt+W: append duration from nearest preceding logical line starting with yyyy-MM-dd HH:mm:ss.
   Ctrl+Alt+X: exit.
4. Edit timestamp.ini and restart to change hotkeys. Existing V3 configuration is supported.
5. Default clipboard_fallback=false. Native Win32 Edit, RichEdit/UI Automation TextPattern2, and Scintilla routes do not use clipboard or select whole text. Unsupported editors may need clipboard_fallback=true (disable word wrap; may scroll and is less reliable). The optional path uses clipboard temporarily and attempts restoration.
6. Place a single caret anywhere in a timestamp line, without selecting text. The result is appended at the logical line end. The difference is computed from the timestamps in the text, not the current system time. Previous lines without a valid leading timestamp are skipped. Civil clock differences ignore DST.

Build: GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -H=windowsgui' -o TimestampTyper_v4.exe main.go logic.go editor.go uia.go
Test parsing: go test -v logic.go logic_test.go

The parser tests passed on Linux. The EXE was cross-compiled, not executed on Windows; actual editor integration, hotkeys, and latency are not yet verified. The EXE is unsigned.
