# TimestampTyper — 版本历史与维护指南

当前源码版本：**V12.0** · Windows x64 · Go 1.23.2 验证

## 1. 归档说明

本仓库按照历次实际交付的源码快照重建 Git 历史。V1～V10、V12 各有独立提交和 annotated tag（附注标签）。V11 是一次误将 W 需求改为「当前系统时间减当前行时间戳」的版本，按要求不创建该版本提交、标签或二进制归档；V12 的父提交直接为 V10。V11 中有效的非弹窗剪贴板修复已包含在原始 V12 源码中，并随 V12 一起保留。

历史源码、配置示例、原始 README 与已有测试均按原字节恢复；没有重新开发或修复运行逻辑。每个版本的原始 EXE 放在仓库同级的 `releases/` 中，不进入 Git 对象库。V1、V2 仅有 `main.go`，V3 另有 `timestamp.ini`；V4 起从原始发布 ZIP 恢复全部非 EXE 文件。

提交作者为 `TimestampTyper History Reconstruction`（本地归档身份），时间是本次重建时间，不是假设的原始开发时间。版本顺序以原始交付编号为准。没有创建或推送远程仓库。文档提交在 `v12.0` 标签之后，仅新增归档说明与忽略规则。

## 2. Git 历史总览

| 版本 / Tag | Commit（短哈希） | 提交标题 | Windows x64 构建 | Go 单元测试 |
|---|---|---|---|---|
| `v1.0` | `3fdf3c6f5328` | feat: 初始化 Windows 全局快捷键时间戳工具 | 通过 | 无原始测试文件 |
| `v2.0` | `d1a315bbf1aa` | feat: 新增向上检索时间戳与相邻记录耗时计算 | 通过 | 无原始测试文件 |
| `v3.0` | `c52ec205b3c4` | fix: 严格匹配行首日期并支持核心快捷键配置 | 通过 | 无原始测试文件 |
| `v4.0` | `244e2552c368` | perf: 重构编辑器读取与耗时计算以减少闪动 | 通过 | 2 项通过 |
| `v5.0` | `8fa28742a2d9` | feat: 增加可配置的自定义字符串快捷输入 | 通过 | 5 项通过 |
| `v6.0` | `e47b86e176d3` | fix: 修复网页时间戳丢字并增加输入模式 | 通过 | 7 项通过 |
| `v7.0` | `1e3f524b066c` | fix: 增加网页 W 的 UI Automation 与剪贴板读取回退 | 通过 | 10 项通过 |
| `v8.0` | `b945fd245d24` | fix: 回退 V6 基线并重写网页 W 读取与诊断 | 通过 | 11 项通过 |
| `v9.0` | `87598881c49b` | fix: 简化网页 W 为单次前缀读取并增强 Q 输入回退 | 通过 | 10 项通过 |
| `v10.0` | `62eaeddb8bd6` | fix: 增加网页 W 剪贴板格式备份策略 | 通过 | 12 项通过 |
| `v12.0` | `9027169eaf0c` | fix: 恢复相邻时间戳做差并移除网页 W 确认弹窗 | 通过 | 13 项通过 |

历史主线：

```text
v1.0 → v2.0 → v3.0 → v4.0 → v5.0 → v6.0 → v7.0 → v8.0 → v9.0 → v10.0 → v12.0 → main（文档）
```

## 3. 各版本详细变更

### V1.0 — 初始化 Windows 全局快捷键时间戳工具

- Tag: `v1.0`
- Commit: `3fdf3c6f53282bfa99d1e52a90b050e7aeb31537`
- 原始程序: `releases/TimestampTyper.exe`

**修改内容及历史反馈：**

- 使用 RegisterHotKey/GetMessageW 后台监听快捷键，SendInput 逐字符输入。
- 默认 Ctrl+Alt+T 输入、Ctrl+Alt+Q 退出；timestamp.ini 支持修改输入快捷键和时间格式。
- 加入单实例互斥、快捷键冲突提示及按键释放等待。

### V2.0 — 新增向上检索时间戳与相邻记录耗时计算

- Tag: `v2.0`
- Commit: `d1a315bbf1aa74066486dc98a21f0bb9fc640fcb`
- 原始程序: `releases/TimestampTyper_v2.exe`

**修改内容及历史反馈：**

- 将默认快捷键切换为 Q（时间戳）、W（耗时）、X（退出）。
- 通过 End、Ctrl+Shift+Home 和 Ctrl+C 读取前缀，逆序检索最近有效日期，计算差值后追加。
- 支持跨天、跳过普通行和空行、防止重复添加；使用 OLE 尝试恢复剪贴板。

### V3.0 — 严格匹配行首日期并支持核心快捷键配置

- Tag: `v3.0`
- Commit: `c52ec205b3c495ac05a29c33fa2274b346a14007`
- 原始程序: `releases/TimestampTyper_v3.exe`

**修改内容及历史反馈：**

- 日期必须从行首开始匹配；独立读取当前行，再校验历史前缀的最后一行。
- 修正导航键的 extended 标志，等待剪贴板序列变化并检查前台窗口。
- timestamp.ini 新增 timestamp_hotkey、duration_hotkey、exit_hotkey；支持字母、数字及 F1～F24。
- 仍有两次复制和固定等待，自动换行或编辑器差异可能导致读行失败、滚动和闪动。

### V4.0 — 重构编辑器读取与耗时计算以减少闪动

- Tag: `v4.0`
- Commit: `244e2552c368b96eb7a2c93893bb86ad0177960e`
- 原始程序: `releases/TimestampTyper_v4.exe`

**修改内容及历史反馈：**

- 拆分 logic.go、editor.go、uia.go，优先通过 Win32 Edit/RichEdit、Scintilla 和 UI Automation 获取文本及光标。
- 使用 UTF-16 偏移确定真实逻辑行，内存反向检索；批量 Unicode 输入。
- 增加逻辑单元测试和默认关闭的 clipboard_fallback；不支持直接读取的编辑器仍可能失败。

### V5.0 — 增加可配置的自定义字符串快捷输入

- Tag: `v5.0`
- Commit: `8fa28742a2d962ad8a9dd10c72445bded559b1bd`
- 原始程序: `releases/TimestampTyper_v5.exe`

**修改内容及历史反馈：**

- 新增 snippets.go、snippets.ini 和配置测试；每行 Hotkey=Text，支持注释、UTF-8、空格和额外等号。
- 动态注册快捷键并复用批量 Unicode 输入，处理配置错误及冲突。
- 保持 V4 原有时间戳、耗时算法与编辑器读取路径。

### V6.0 — 修复网页时间戳丢字并增加输入模式

- Tag: `v6.0`
- Commit: `e47b86e176d36050c97a6f1d1eb685929bbf1943`
- 原始程序: `releases/TimestampTyper_v6.exe`

**修改内容及历史反馈：**

- 新增 text_input.go 和 input_policy.go，检查 SendInput 返回值。
- auto 模式识别浏览器，优先整串粘贴；支持 paste、paced、keyboard 和可配置等待时间。
- 剪贴板备份失败时回退到逐字符输入；尝试按序列号恢复原内容。
- 本版只处理输入路径，网页 W 文本读取仍可能不支持。

### V7.0 — 增加网页 W 的 UI Automation 与剪贴板读取回退

- Tag: `v7.0`
- Commit: `1e3f524b066c4179c1d6ecf8f0059ba2c5f8850d`
- 原始程序: `releases/TimestampTyper_v7.exe`

**修改内容及历史反馈：**

- 增加 TextPattern1 兼容读取和 web_editor.go、web_logic.go。
- 网页回退分别复制光标前后文本，验证插入位置并尝试处理软换行。
- 复用 V6 输入路径；实际使用中 W 仍失败且 Q 出现回归，未证明具体阻塞原因。

### V8.0 — 回退 V6 基线并重写网页 W 读取与诊断

- Tag: `v8.0`
- Commit: `b945fd245d24dac8918e68a3a31223bee3b6143c`
- 原始程序: `releases/TimestampTyper_v8.exe`

**修改内容及历史反馈：**

- 识别浏览器后跳过 UI Automation，改用有界的前后缀复制及行尾校验。
- 处理文档末尾空后缀；核心快捷键独立注册，浏览器 W 错误使用提示音及日志。
- 新增 diagnostic.go，记录注册、快捷键执行和失败原因，不记录文本。
- 用户日志确认仍存在后缀读取失败，Q 输入状态诊断不足。

### V9.0 — 简化网页 W 为单次前缀读取并增强 Q 输入回退

- Tag: `v9.0`
- Commit: `87598881c49bec0ecaa9daf6405c9ce8af592641`
- 原始程序: `releases/TimestampTyper_v9.exe`

**修改内容及历史反馈：**

- 移除后缀读取，使用临时剪贴板标记与 End/前缀复制定位。
- 增强 Q 输入日志、粘贴未提交时的回退及 ASCII 虚拟键输入。
- 新增可选 Chrome/Edge browser_companion，通过 DOM 直接读写标准文本框及简单纯文本 contenteditable。
- 用户随后报告 Q 恢复，网页 W 因剪贴板格式无法安全备份而退出。

### V10.0 — 增加网页 W 剪贴板格式备份策略

- Tag: `v10.0`
- Commit: `62eaeddb8bd63599b5b4c3d6e710f317692b4cc1`
- 原始程序: `releases/TimestampTyper_v10.exe`

**修改内容及历史反馈：**

- 新增 web_clipboard.go 和 web_clipboard_policy.go，记录无法备份的格式标识与名称。
- 提供 ask、strict、best_effort 策略，优先备份 Unicode 文本。
- Q 输入、核心时间差算法和浏览器组件保持原实现。
- 实际日志显示 Chromium 三种私有格式触发确认弹窗，确认期间焦点变化导致 W 退出。

### V12.0 — 恢复相邻时间戳做差并移除网页 W 确认弹窗

- Tag: `v12.0`
- Commit: `9027169eaf0cfa410cf17212fbd9056b31f3dc7d`
- 原始程序: `releases/TimestampTyper_v12.exe`

**修改内容及历史反馈：**

- 从 V10 直接归档最终 V12，跳过误将当前系统时间用于耗时的 V11 提交。
- W 只计算当前行与最近上一条有效行首时间戳之差；跳过普通行和空行，结果追加当前行末尾。
- 保留单次前缀读取；legacy ask 在 Unicode 备份成功后允许跳过三种已知 Chromium 私有格式，不再弹窗；其他未知格式仍拒绝。
- 保留 Q 输入、snippets 及原有时间差算法；更新浏览器组件版本和回归测试。
- EXE 网页路径仍依赖标准复制/导航及关闭自动换行；真实 Windows 及用户网页尚未验证。

## 4. 最终 V12 的功能与使用说明

| 快捷键（默认） | 行为 |
|---|---|
| `Ctrl+Alt+Q` | 在光标处输入当前系统本地时间 |
| `Ctrl+Alt+W` | 当前行行首时间戳减去向上最近一个有效行首时间戳；结果追加到当前行末尾 |
| `Ctrl+Alt+X` | 退出后台程序 |
| `snippets.ini` 自定义 | 按配置输入任意单行字符串 |

W 不读取当前系统时间。行首必须为 `yyyy-MM-dd HH:mm:ss`，遇到空行、普通文本或无效时间戳时向上跳过。无上一条记录、时间逆序、已包含耗时标记时不新增耗时。

示例：

```text
2026-11-25 09:54:30 整理进展和规划
搬移/mnt/share的内容
闭环逻辑
脚本commit
开新的特性
2026-11-25 10:19:36 开始干活 [耗时：00:25:06]
```

### 4.1 配置

复制 `releases/TimestampTyper_v12.exe` 到可写目录；将仓库根目录中的 `timestamp.ini` 和 `snippets.ini` 放在 EXE 同目录（已存在个人配置时不要覆盖）。运行前退出所有旧版本。修改配置后重启程序。

```ini
timestamp_hotkey=Ctrl+Alt+Q
duration_hotkey=Ctrl+Alt+W
exit_hotkey=Ctrl+Alt+X
format=yyyy-MM-dd HH:mm:ss
clipboard_fallback=false
input_mode=auto
key_delay_ms=12
paste_restore_ms=500
paste_restore_clipboard=true
browser_dom_bridge=false
web_clipboard_policy=ask
```

`input_mode` 支持 `auto`、`paste`、`paced`、`keyboard`。W 始终要求固定 19 字符的行首时间戳，即使 Q 的输出格式可自定义。`web_clipboard_policy=ask` 在 V12 中兼容旧配置名，但不再弹出确认窗口：仅当 Unicode 文本已备份时，允许自动略过三种已知 Chromium 私有格式；`strict` 拒绝任何未备份格式；`best_effort` 可能丢失更多私有格式。

`snippets.ini` 示例（UTF-8）：

```ini
Ctrl+Alt+1=[重要]
Ctrl+Alt+2=下一步规划：
Ctrl+Alt+3=待确认：
```

### 4.2 网页模式与局限

- EXE 模式建议关闭网页编辑器的自动换行；End 必须移动到真实文本行末尾。W 通过一次前缀选择复制后，在内存中逆序寻找时间戳。复制时可能短暂闪动或滚动。
- 如果网页不兼容，可尝试可选的 `browser_companion/`：Chrome/Edge 扩展页开启开发者模式，加载解压缩扩展目录，在 `timestamp.ini` 设置 `browser_dom_bridge=true` 后重启 EXE，进入目标页面并点击扩展图标激活；完整刷新后需重新激活。仅适配标准 textarea 和简单纯文本 contenteditable；自定义富文本编辑器可能仍不支持。
- 剪贴板私有格式不一定可以恢复，网页 EXE 路径可能改变富文本粘贴行为。日志位于 EXE 同目录的 `timestamp_debug.log`。
- 本次仅归档历史版本，未验证真实 Windows 与用户实际网页；此前的兼容性问题不能视为已经彻底解决。

## 5. 源码结构（V12）

| 文件 | 职责 |
|---|---|
| `main.go` | 初始化、配置解析、全局快捷键注册与分发 |
| `logic.go` | 逻辑行、时间戳校验、向上查找与耗时计算 |
| `editor.go` / `uia.go` | Windows 编辑器与 UI Automation 文本访问 |
| `text_input.go` / `input_policy.go` | 批量输入、节奏输入、剪贴板粘贴及模式选择 |
| `snippets.go` | 自定义字符串快捷键配置 |
| `web_editor.go` / `web_logic.go` | 网页前缀读取、光标恢复及计算入口 |
| `web_clipboard.go` / `web_clipboard_policy.go` | W 剪贴板备份与容错策略 |
| `diagnostic.go` | 快捷键和错误诊断日志 |
| `browser_companion/` | 可选浏览器扩展及 Chromium 测试脚本 |
| `*_test.go` | 原始 Go 单元测试 |
| `timestamp.ini` / `snippets.ini` | 原始配置示例 |

## 6. Git 使用与后续维护

进入解压后的 `TimestampTyper/`（含隐藏 `.git` 文件夹）：

```bash
git status
git log --oneline --graph --decorate --all
git log --format=fuller
git tag --list --sort=version:refname
git show v12.0
git diff v10.0 v12.0
```

查看旧版，不改变当前工作区：

```bash
git worktree add --detach ../TimestampTyper-v6 v6.0
git worktree remove ../TimestampTyper-v6
```

或者创建旧版开发分支：

```bash
git switch -c fix/v10 v10.0
git switch main
```

继续开发建议使用独立分支，提交后再合入 main：

```bash
git config user.name "Your Name"
git config user.email "you@example.com"
git switch -c fix/next-version
# 修改源码并测试后
git add <changed-files>
git commit -m "fix: 描述具体修复"
git switch main
git merge --no-ff fix/next-version
git tag -a v13.0 -m "TimestampTyper V13.0"
```

ZIP 内还包含 `TimestampTyper.bundle`，若解压工具漏掉隐藏的 `.git`，可从 bundle 恢复完整仓库：

```bash
git clone -b main TimestampTyper.bundle TimestampTyper-recovered
cd TimestampTyper-recovered
git log --oneline --decorate --all
```

恢复后可用 `git remote remove origin` 去掉指向本地 bundle 的远程引用。

## 7. 编译与验证

源码没有 go.mod，使用 Go 1.23.2（归档复验版本），设置 `GO111MODULE=off`。以下命令适用于各版本，自动选择当前快照的 Go 源文件。

Windows PowerShell：

```powershell
$env:GO111MODULE = 'off'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go build -trimpath -ldflags='-s -w -H=windowsgui' -o TimestampTyper_v12.exe .
```

Linux / Git Bash 交叉编译：

```bash
GO111MODULE=off GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -H=windowsgui' -o TimestampTyper_v12.exe .
```

V12 的原始 README.txt 最后一条 build 命令误写输出文件名为 `TimestampTyper_v11.exe`。这里给出正确文件名；历史 README 保持原样。

Linux 上运行 V12 平台无关 Go 测试：

```bash
GO111MODULE=off go test -count=1 -v logic.go logic_test.go snippets.go snippets_test.go input_policy.go input_policy_test.go web_logic.go web_logic_test.go web_clipboard_policy.go web_clipboard_policy_test.go
```

本次归档已实际完成 11 个版本的 Windows x64 交叉编译、8 个版本共 70 个顶层 Go 测试函数（每版本分别执行），全部通过。V1～V3 没有原始单元测试文件，不应算作测试通过。测试输出在 `verification/` 中。归档中的 EXE 为原始发布二进制，不是本次复编译产生的文件；未要求复编译与原 EXE 逐字节一致。浏览器 Python 测试脚本保留，但本次未重跑 Chromium 测试，也未执行 Windows EXE。

## 8. 归档完整性

`releases/SHA256SUMS.txt` 记录所有原始 EXE 的 SHA-256。`verification/version_manifest.json` 记录每个标签对应的完整提交哈希、原始源码文件 SHA-256 与 EXE SHA-256。Git 历史中每个源码 blob 已与原始文件校验一致。

在 Linux / Git Bash 中，从归档外层进入 releases 可核验：

```bash
cd releases
sha256sum -c SHA256SUMS.txt
```

在 Windows PowerShell 中可使用 `Get-FileHash -Algorithm SHA256 .\TimestampTyper_v12.exe` 对照校验清单。
