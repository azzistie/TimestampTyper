TimestampTyper V13 (Windows x64)

开机自启动（仅当前 Windows 用户）

双击与 TimestampTyper_v13.exe 同目录的“开机自启动.wsf”，查看当前设置并按提示开启或关闭。
开启后，Windows 会在你登录桌面时通过启动文件夹里的 TimestampTyper_v13.lnk 直接运行该 EXE。
关闭只移除这个快捷方式。要立即退出运行中的程序，默认快捷键为 Ctrl+Alt+X。
移动程序前请先关闭自启动，移动后在新目录重新开启。如果任务管理器的“启动应用”中已禁用该项，请在那里重新启用。

也可在程序目录使用命令行管理启动快捷方式：
  cscript.exe //nologo ".\开机自启动.wsf" status
  cscript.exe //nologo ".\开机自启动.wsf" enable
  cscript.exe //nologo ".\开机自启动.wsf" disable

Upgrade: exit older versions (Task Manager if needed), put the new EXE next to existing timestamp.ini and snippets.ini. No need to overwrite your settings. The EXE is unsigned.

按 Ctrl+Alt+Q 会输入本地时间和星期，例如 2026-12-29 09:30:00 周二。

W: read the current logical line's leading yyyy-MM-dd HH:mm:ss, search backward for the nearest earlier line with a valid leading timestamp, subtract previous timestamp from current timestamp and append [耗时：HH:mm:ss] at the current line end. No system-time subtraction. Skip blank and ordinary lines. If no previous timestamp exists, or the current line already has a duration, do not insert. Cross-day and >24h supported; compare civil timestamps as in V10. Q's custom output format remains supported; W expects the fixed 19-character timestamp format as before.

Web EXE mode (browser_dom_bridge=false): turn OFF word wrap. End, Ctrl+Shift+Home, Ctrl+C, then Right to collapse the selection to the original line end. Read the prefix once and scan backward in memory. No reading after the caret and no confirmation popup. May briefly select/scroll text; relies on standard editor navigation, copy, and insertion. With wrapping on, End may locate a visual line instead of a logical line; use the browser companion for supported editors. Custom editors may not support the keys. Windows input acceptance is not proof of insertion. Do not change focus or edit during the operation.

W clipboard policy: existing web_clipboard_policy=ask is accepted with new non-modal semantics: if Unicode text was backed up successfully, automatically skip the three known Chromium formats (Chromium internal source RFH token, Chromium Web Custom MIME Data Format, Chromium internal source URL). These private clipboard formats cannot be restored, but supported formats are restored when possible. This may change rich/browser-specific paste behavior. Other unbacked formats cause a non-modal failure logged in timestamp_debug.log. strict refuses any unbacked format; best_effort permits dropping other unsupported formats, including images/private data. Plain-text backup failure aborts. A newer clipboard copy is not overwritten when detected. Logs contain no document or clipboard contents.

Optional browser companion (standard textarea/simple plaintext contenteditable, supports wrapping): in Edge/Chrome extensions page, enable developer mode and load unpacked browser_companion folder. Set browser_dom_bridge=true in timestamp.ini and restart EXE, then click the extension icon on the target page after each full page reload. The EXE relays W to the extension for DOM insertion without the clipboard. Q uses the EXE's timestamp format and input_mode in browsers too. The extension's standalone Q still uses the default timestamp format. The extension uses no network and no persistent host permissions. If only using EXE, keep browser_dom_bridge=false. Custom editors (Monaco, CodeMirror, rich contenteditable) may require a site-specific adapter.

Testing: 13 Go unit tests passed; Chromium companion tests passed (15 textarea caret/line combinations, duplicate prevention, first-line no-op, Q and plain contenteditable W). Eight standard textarea keyboard selection/copy/collapse tests passed in Chromium with wrapping off. Windows x64 cross-compilation succeeded. Real Windows SendInput and clipboard APIs and the user's exact web editor have not been tested.
Build: GO111MODULE=off GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -H=windowsgui' -o TimestampTyper_v13.exe .
Test on Linux: GO111MODULE=off go test -v logic.go logic_test.go timestamp.go timestamp_test.go snippets.go snippets_test.go input_policy.go input_policy_test.go web_logic.go web_logic_test.go web_clipboard_policy.go web_clipboard_policy_test.go
