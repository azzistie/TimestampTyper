TimestampTyper V5 - Windows x64

1. Exit V4 (Ctrl+Alt+X by default, or its configured exit hotkey).
2. Keep TimestampTyper_v5.exe in a writable folder. Run it. It reads timestamp.ini from the EXE folder, or creates it if absent.
3. Ctrl+Alt+Q: insert current system local time.
   Ctrl+Alt+W: append duration from nearest preceding logical line starting with yyyy-MM-dd HH:mm:ss.
   Ctrl+Alt+X: exit.
4. Edit timestamp.ini and restart to change hotkeys. Existing V3 configuration is supported.
5. Default clipboard_fallback=false. Native Win32 Edit, RichEdit/UI Automation TextPattern2, and Scintilla routes do not use clipboard or select whole text. Unsupported editors may need clipboard_fallback=true (disable word wrap; may scroll and is less reliable). The optional path uses clipboard temporarily and attempts restoration.
6. Place a single caret anywhere in a timestamp line, without selecting text. The result is appended at the logical line end. The difference is computed from the timestamps in the text, not the current system time. Previous lines without a valid leading timestamp are skipped. Civil clock differences ignore DST.

Build: GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -H=windowsgui' -o TimestampTyper_v5.exe main.go logic.go editor.go uia.go snippets.go
Test parsing: go test -v logic.go logic_test.go snippets.go snippets_test.go

The original parser tests and new snippet configuration tests passed on Linux. The EXE was cross-compiled, not executed on Windows; actual editor integration, hotkeys, and latency are not yet verified. The EXE is unsigned.

V5 text shortcuts:
- Existing timestamp.ini, timestamp insertion, duration calculation, clipboard fallback, and exit behavior are unchanged. Keep your own timestamp.ini when upgrading.
- The program creates snippets.ini beside the EXE if missing. It includes disabled examples. Remove # from the start of an example to enable it.
- Add one Hotkey=Text mapping per line, e.g. Ctrl+Alt+1=[重要]. Delete the line or add # at its start to disable a mapping. Blank lines and lines starting with # or ; are ignored.
- Save snippets.ini as UTF-8 (with or without BOM), and exit/restart the EXE to reload. Values are single-line literal text: spaces, additional equals signs and backslashes are preserved. No escape expansion.
- Text shortcuts reuse the original batched Unicode SendInput path and wait for hotkey release, without selecting text or using the clipboard. They type into the foreground application as with timestamp insertion.
- Existing shortcuts are registered first. Invalid, duplicate or unavailable snippet hotkeys are skipped with a startup warning. A malformed snippets.ini disables text shortcuts until fixed; the original functions still run.
- Windows integration, actual latency, and global hotkey registration were not tested on a Windows desktop.
