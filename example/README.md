# SourceView examples / 示例

The examples use Modern and request
`WindowChromeIntegrated`; Linux needs a compositor for Integrated decoration.

示例均采用 Modern 与 Integrated 窗口，Linux 的 Integrated 需要桌面合成器。
示例工具栏为英文；编辑菜单及查找栏使用 GOUI 界面语言资源。

## Setup / 环境准备

This development checkout uses downloadable GOUI `v0.8.2-0.20261125020825-b2543994430b`;
a separate GOUI checkout and workspace are optional. The released
SourceView v0.6.0 examples use GOUI v0.8.0 independently; the version requirements below
refer to that release. See the [integration update](../doc/PlanGOUIUpdate20261125.md).

当前开发检出固定到可下载的 GOUI `b2543994` 伪版本，本地 GOUI 与工作区均可选。
已发布 v0.6.0 的示例仍可独立使用 GOUI v0.8.0；下述正式依赖说明对应发行版。

Requires Go 1.24 or newer and GOUI's [desktop runtime dependencies](https://github.com/golang-gui/goui#platforms-and-dependencies).
The module depends on GOUI v0.8.0; Go downloads it automatically. A separate GOUI
checkout or workspace is optional for development, and `GOWORK=off` uses the
published dependency. See the [upgrade record](../doc/PlanGOUIV080.md).

需要 Go 1.24 或更新版本及 GOUI 的桌面运行依赖。模块直接依赖已发布的 GOUI v0.8.0，
构建和运行示例无需 GOUI 本地检出或工作区；关闭工作区时使用正式发布依赖。
按需双仓联调的工作区仍不提交，不使用机器专属 replace；验证见[升级记录](../doc/PlanGOUIV080.md)。

SourceView v0.6.0 uses `github.com/golang-gui/goui-sourceview/sourceview` for the
imperative API. The `ui`, `language` and `scheme` paths are unchanged. Applications
can use the published module without a workspace; see the [release notes](../doc/ReleaseV060.md).

SourceView v0.6.0 的命令式入口为 `github.com/golang-gui/goui-sourceview/sourceview`，
`ui`、`language` 和 `scheme` 路径保持不变。应用可直接使用发布模块，无需工作区，
迁移见[发布说明](../doc/ReleaseV060.md)。

## Run / 启动

```sh
go run ./example/editor
go run ./example/editor -theme light
go run ./example/editor -theme dark path/to/file.html
go run ./example/declarative
go run ./example/markdown
go run ./example/markdown -dark
go run ./example/debug
go run ./example/debug -dark
```

The examples also build with `CGO_ENABLED=0`. In Bash, prefix a command with
`CGO_ENABLED=0`; in Windows PowerShell, set `$env:CGO_ENABLED='0'` first.
If Linux cannot enable Integrated decoration, GOUI may fall back to native decoration.

示例支持 `CGO_ENABLED=0` 构建。Bash 可在命令前加 `CGO_ENABLED=0`；
Windows PowerShell 先设置 `$env:CGO_ENABLED='0'`。
Linux 不满足 Integrated 所需能力时，GOUI 可回退到原生装饰。

Both editor examples explicitly bind F2 for completion; the control has no default manual-completion shortcut.
两个编辑示例显式绑定 F2 触发补全；控件本身不预设手动补全快捷键。

## Editor

`editor` embeds 96 original language samples, so the binary can run from any
directory. Each sample has a separate Document. Switching preserves content and
undo history; selection and scroll position belong to the current view. An optional
UTF-8 file is read once and becomes the first option in the Sample dropdown. All edits stay in memory.
Restart resets the samples. Closing the main window exits. No DevServer is started.

`editor` 内嵌本项目 96 份原创语言样本，可从任意目录运行构建后的程序。
每份样本拥有独立 Document，切换保留内容与撤销历史；选区和滚动属于当前视图。
可选参数读取一个 UTF-8 文件并作为 Sample 下拉列表的首项，修改仅保存在内存中。
重启恢复样本，关闭主窗口退出，不启动开发服务器。

Samples cover JSON/JSONC, JSON Lines, XML, HTML, Markdown, TOML, YAML, Shell, HTTP, Protobuf,
Makefile, CMake, Nginx, INI, Dockerfile, SQL, Go, Python, JavaScript, TypeScript, CSS,
C, C++, Java, Rust, C#, Lua, PowerShell, Ruby, PHP, JSX, TSX, Kotlin, Swift, Dart, R, Zig, Objective-C, Objective-C++, Scala, Perl, Diff/Patch, Windows Batch, HCL/Terraform, GraphQL, SCSS, Less, Dotenv, Java Properties, Git Ignore/Attributes, Starlark, Groovy, Go Template, Jinja2, systemd unit, Desktop Entry, Nix, jq, PromQL, F#, Elixir, Erlang, Julia, Clojure, Haskell, OCaml, CSV, TSV, AsciiDoc, reStructuredText, TeX/LaTeX, BibTeX, gettext PO/POT, EditorConfig, JSON5, EDN, Git config, SSH config, crontab, Mermaid, Graphviz DOT and Go module/workspace/checksum files.
HTML script/style bodies and Markdown code fences reuse the supported child languages.

Go Template and Jinja2 samples explicitly combine HTML, XML, YAML or TOML hosts.
Compound template filenames passed to this example select the corresponding host;
language.Guess identifies the template language itself. NewGoTemplate/NewJinja2
also accept nil for plain-text templates. Samples are displayed and edited; they are never executed.

样本覆盖上述标记、配置、构建及编程语言；HTML 的 script/style 正文与 Markdown 代码围栏
复用对应内嵌语言。语法高亮是编辑期词法分析，不执行这些样本或调用编译器。

- Choose a language and filename from Sample. Scroll the dropdown or use the arrow
  keys, Enter to confirm and Escape to cancel. The popup allows up to 560 DIP in height,
  subject to the available desktop area. Edit one, switch away and back, then Undo.
  从 Sample 下拉列表选择语言与样本文件，支持滚动、方向键、Enter 确认和 Escape 取消。
  弹窗最大高度为 560 DIP，实际高度仍受桌面可用区域限制。
  编辑后切换回来，确认内容和撤销历史保留。
- Toggle Word wrap, Line numbers, Minimap and Read only; the footer shows language, LF/CRLF/CR,
  line, Unicode character column, line count, output byte count and editing mode. The displayed
  column counts Unicode code points, rather than bytes or visual tab columns.
  切换折行、行号、色块地图及只读；底部显示语言、LF/CRLF/CR、行列、行数、输出字节数和模式。
  显示列按 Unicode 码点计数，不是模型字节偏移或 Tab 展开后的视觉列。
- Use Find / Replace or platform shortcuts; try `editor` in JSON or `feature`
  in HTML. Replace one/all and Undo. Escape closes the floating panel.
  打开查找替换，在 JSON 搜索 `editor`、HTML 搜索 `feature`，尝试替换及撤销，Escape 关闭浮层。
- Open View to choose Off, Selection, Trailing, Boundary or All whitespace markers,
  and toggle logical line endings independently. These options change display only.
  从 View 菜单选择空白显示模式，独立切换逻辑换行标记；这些选项只改变显示。
- Choose the third sample, `JSON with comments — unicode.jsonc`, and enable
  View > Special characters (off by default). Small gold diamonds mark native cluster
  positions; hover for code points and names. Try zero-width, bidi, joiner and control
  examples, then disable the markers. Text, selection and save state stay unchanged.
  选择第三项 `JSON with comments — unicode.jsonc`，开启默认关闭的 View > Special characters。
  金色小菱形标记原生字符簇位置，悬停显示码点与名称；可试零宽、双向、连接和控制字符，再关闭对照。
  开关不改变正文、选区或保存状态；NUL 仅在原生显示边界等字节适配为空白，复制/保存保留原值。
- Right-click for the editor menu. F2 opens completion; type brackets,
  quotes, or select text and type an opening bracket. Try line movement shortcuts.
  右键打开菜单；F2 请求补全，输入括号/引号或包裹选区，尝试按快捷键移动整行。
- Open Selection to add a cursor above/below, select the next/all literal occurrences,
  split a range into lines, or keep only the primary selection. Choose `Go — multicursor.go`
  for a walkthrough: click `product`, select all occurrences, type `x`, and Undo once.
  The footer shows the complete selection count even when the primary range is unchanged.
  打开 Selection 菜单添加上下光标、选择下一个/全部相同文本、按行拆分或只保留主选区。
  选择 `Go — multicursor.go`，点击 `product` 并选中全部匹配，输入 `x` 后一次撤销。
  底部显示完整选区数量；只增减附加选区时也会更新。
- Ctrl/Cmd+U undoes the last selection operation without undoing text; Ctrl/Cmd+Shift+D
  skips the primary occurrence while keeping the other selections. Use the add-selection
  modifier and click an existing cursor/range to remove it; the final selection stays.
  Selection also offers Undo selection, Skip current occurrence and Remove primary selection.
  Ctrl/Cmd+U 撤销上一次选区操作，Ctrl/Cmd+Shift+D 跳过当前主匹配并保留其他选区；
  按添加选区修饰键点击已有光标/范围可单独移除，最后一个保留。Selection 菜单也提供对应操作。
  Text edits clear selection history; one pointer drag is one selection undo step.
  正文编辑会清空选区历史，一次鼠标拖动只记录一个选区撤销步骤。
- The hint below the toolbar shows the configured mouse modifiers and next/all shortcuts.
  On Linux this example uses Ctrl+click to add a cursor and Ctrl+drag to add a range;
  Windows/macOS use Alt+click/drag. All platforms use Alt+Shift+drag for columns.
  Hold the modifiers before pressing the left mouse button. Hover Selection or the hint for keyboard
  column-selection and line-splitting shortcuts. Short rows clamp; Tabs and combining clusters
  remain whole. Completion and inline suggestions currently require one selection.
  工具栏下方提示对应配置的鼠标修饰键及匹配快捷键；本示例在 Linux 使用 Ctrl+点击添加光标、
  Ctrl+拖动追加选区，Windows/macOS 使用 Alt+点击或拖动；所有平台使用 Alt+Shift+拖动列选。
  先按住修饰键，再按下鼠标左键开始拖动。
  悬停 Selection 或提示可查看键盘列扩展与按行拆分快捷键。短行钳制行尾，不拆 Tab 或组合字符。
  当前补全与影子建议限单选区使用；Esc 先关闭临时界面，再清除附加选区。
- The widget defaults remain Alt for adding selections and Alt+Shift for columns.
  This example overrides only the Linux add-selection modifier through `SetSelectionModifiers`
  to coexist with Xfwm4's Alt window gestures. Embedded applications can configure their own
  modifiers through the same API; the editor does not change desktop settings.
  控件默认仍为 Alt 添加选区、Alt+Shift 列选；本示例通过 `SetSelectionModifiers` 仅覆盖 Linux
  的添加选区修饰键，以避开 Xfwm4 的 Alt 窗口操作。宿主可经同一 API 配置自己的组合；
  编辑器不修改桌面设置。
- GOUI v0.7.0 omitted Alt from Windows client-area pointer events; GOUI v0.8.0
  includes fix `b40908c`. SourceView v0.6.0 subsequently passed native Windows
  acceptance and macOS system-event checks and was released; see the
  [release acceptance](../doc/PlanReleaseV060Ready.md) for physical-key and VNC mapping limits.
  Those results do not replace native checks for the current GOUI dependency;
  see the [current update](../doc/PlanGOUIUpdate20261125.md).
  GOUI v0.7.0 的 Windows Alt 鼠标缺陷修复 `b40908c` 已随 GOUI v0.8.0 发布。
  SourceView v0.6.0 已完成 Windows 原生验收、macOS 系统事件验收并发布；物理键和 VNC 映射边界见原记录。
  这些旧版结果不代表当前 GOUI 依赖已完成 Windows/macOS 原生重验。
- The header button switches light/dark. `-theme system` follows system appearance
  until you choose a theme; settings connections end with the application.
  标题栏按钮切换亮暗；`-theme system` 在手动切换前跟随系统外观，订阅随应用结束释放。
- The footer shows Saved/Modified. Mark saved establishes an in-memory save point;
  this example does not write files. Edit, mark, edit again, then Undo back to the save point
  to see Saved restored. Actual applications call `MarkSaved` only after a successful write.
  底部显示 Saved/Modified；Mark saved 只设置内存保存基线，不写文件。可先编辑、标记、再编辑，
  撤销回保存点后会恢复 Saved。实际应用应在写入成功后调用 `MarkSaved`。

Clipboard commands change the real clipboard only when requested. File loading
reads the explicitly supplied file; edits stay in memory. Check real IME and
system-reserved shortcuts in the user's desktop environment.

只有显式执行复制/剪切等命令才改变真实剪贴板。文件参数只读取指定文件，修改保存在内存中。
真实输入法和系统占用快捷键需在对应桌面环境验证。

## Declarative

`declarative` is a minimal `ui.Run` composition: stable Document, HeaderBar,
ScrollView and SourceView with a minimap and built-in find, replace and go-to UI. Its stylesheet follows system settings.
Use Ctrl/Cmd+F to open the built-in find UI; editing uses the same widget as the imperative example.

`declarative` 展示最小声明式组合及稳定 Document，包含色块地图，样式随系统设置重建。
Ctrl/Cmd+F 打开查找栏；编辑行为由同一个命令式控件提供。

Selection uses a stable `ui.State` with `BindSelection`. The footer updates in
its own `ui.Build`; moving the caret does not rebuild the editor. Go to start
changes the state, applying only the editor's selection property.

选区使用稳定的 `ui.State` 和 `BindSelection` 双向绑定。底部 `ui.Build` 单独更新，
移动光标不重建编辑器；Go to start 修改状态，只应用编辑器的选区属性。

Configuration types, document construction and key bindings use `sourceui` directly;
GOUI key constants use `base`. This example explicitly inserts real Tabs and shows
Boundary whitespace markers. Existing sample indentation remains spaces.

配置类型、文档构造和快捷键统一使用 `sourceui`，GOUI 按键常量使用 `base`，
无需导入命令式核心包或 gui。此例显式配置真实 Tab 输入并显示 Boundary 空白标记；
初始样本中的缩进仍是普通空格。


See [editor shortcuts](../doc/DesignEditing.md#13-常用编辑快捷键) for the complete
platform-specific bindings, and [style integration](../doc/DesignStyles.md) for customization.

完整平台快捷键见[编辑规则](../doc/DesignEditing.md#13-常用编辑快捷键)，
外观定制见[样式接入](../doc/DesignStyles.md)。

## README screenshots / 截图复现

The published screenshots use the real Linux desktop window, Software at 1x with
Integrated enabled, cropped to the application boundary. No UI elements are drawn
into the image. Sample data comes from the embedded files in `editor/samples/`.

1. Run `GOUI_PLAT_PAINTER=software GOUI_PLAT_SCALE=1 go run ./example/editor -theme light`.
2. Capture the initial JSON document after highlighting settles.
3. Select `HTML — index.html` from Sample, switch to dark, open Find / Replace, and enter `feature`.
4. Capture the window with search highlights and the floating panel visible.
5. Close the example to reset; screenshots are documentation assets in `doc/images/`.

截图来自本机真实窗口，仅裁剪应用边界，不往图片绘制控件。
按上述步骤先捕获浅色 JSON，再切到 HTML、深色主题，打开查找替换并输入 `feature` 后截图。
需确认实际 Integrated 已启用；Linux 无合成器时的原生回退不能标注为 Integrated。
完成后关闭示例，图片作为文档资源保存在 `doc/images/`。

## Markdown customization / 自定义 Markdown

`markdown` is a small code editor built entirely with public APIs. Its adjacent
`markdown` package supplies an application-owned tokenizer, custom color keys, word
rules, backtick pairs, list continuation and a cancellable completion provider.
It demonstrates links with a custom range/caret, references with an additional
definition edit, and Bold using a single undo transaction. It is an illustrative
Markdown subset, without a preview or embedded Go highlighting.

`markdown` 示例完全使用公开接口。相邻子包提供应用自己的扫描器、样式键、词边界、
反引号配对、列表续行和可取消补全。输入 `[` 选择链接后光标进入 URL，输入 `@`
插入引用并在文末添加定义，F2 提供模板；Bold/Comment、查找和主题按钮可交互验证。
语法是演示子集，没有预览或围栏内 Go 高亮。所有修改只在内存，重启复位，关闭窗口退出。

## Folding and navigation / 折叠与导航

Use the gutter arrows to fold structured markup, headings or code fences.
Control+G opens line[:column] navigation; Escape returns focus to the editor.
SourceView keeps its go-to and find/replace interfaces mutually exclusive.

点击侧栏箭头折叠结构、标题或围栏；Control+G 打开行[:列]跳转，Escape 返回编辑器。
SourceView 自动让跳转栏与查找栏互斥。XML/HTML 的确认名称对支持输入/删除联动，撤销只需一次。

The find panel preserves multiline query/replacement text. Alt+Enter inserts
newlines; Enter/Shift+Enter navigates. Toggle .* for Go regular expressions,
use $1/${name} in replacements, or capture the current editor selection as scope.

查找栏支持多行查询及替换；Alt+Enter 输入换行，Enter/Shift+Enter 导航。
.* 启用 Go 正则，替换使用 $1/${name}；选区按钮捕获当前编辑器范围，结果导航不改变查询范围。

XAML/ResX/MSBuild/UI files use XML highlighting; Cargo.lock uses TOML.
XAML、ResX、MSBuild、UI 文件复用 XML 着色，Cargo.lock 复用 TOML。

Markdown page-yaml.md and page-toml.md show YAML/TOML front matter and embedded diagrams.
Markdown 的 page-yaml.md/page-toml.md 展示前置元数据和图表代码围栏。

Template samples include deployment.yaml.gotmpl/deployment.yaml.j2, settings.toml.j2 and view.xml.gotmpl.
模板样本还包含 YAML/TOML/XML 宿主；复合后缀由示例显式选择，编辑器不猜测模板生成结果。

## Debug presentation / 调试呈现

`debug` demonstrates application-owned breakpoints and view-local execution positions.
The minimap scrolls without moving the selection.
Click the marker gutter or press F9 to request a breakpoint; Shift-click toggles its state.
Right-click the marker gutter for conditional breakpoints, logpoints and bookmarks.
Verify pending and Step simulate adapter results; no debugger or child process is started.
Edits and marks stay in memory. Closing the window exits; restart resets the sample.

`debug` 展示应用管理的断点与视图内执行位置，右侧色块地图只导航、不改变选区。点击标记栏或按 F9 请求断点，
Shift+点击切换状态，右键创建条件断点、日志点或书签。Verify pending 和 Step
模拟调试器结果，不启动调试器或子进程。修改仅在内存中，关闭窗口退出，重启复位。

## External semantic analysis / 外部语义分析

Run `GOWORK=off go run ./example/semantic` (add `-dark` for dark appearance).
The application uses Go's parser and type checker outside SourceView. Change
`"hello"` to `42` to recolor both the declaration and references of `value`.
Type `person.` or press F2 for members and symbols derived from type/scope analysis.
Edit the `Person` fields and try completion again. Slow analysis makes delayed
updates easier to observe. Reset restores the sample; close cancels pending work.

运行 `GOWORK=off go run ./example/semantic`，加 `-dark` 使用暗色。把 `"hello"` 改成
`42`，观察 `value` 声明和引用改色；输入 `person.` 或按 F2，检查基于类型与作用域的
补全。修改 `Person` 的字段后再次补全。Slow analysis 用于观察延迟更新，Reset 复位，
关闭窗口取消分析。只分析内存中的单文件（最多 256 KiB），不加载 imports 或执行代码。

External colors are published as immutable document snapshots, independently of
lexical language rules. Delayed analysis keeps completion open; refresh updates
the existing list and preserves an equivalent selected edit.

外部颜色通过不可变文档快照发布，与词法语言规则独立。延迟分析不会关闭补全；
刷新原位更新列表，并保留仍然有效的选中编辑。
