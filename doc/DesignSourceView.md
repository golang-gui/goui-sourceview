# SourceView 代码编辑器设计

> 状态：首版设计契约，已有初始实现。本文及专题中的范围不代表全部实现或平台验收完成；实际能力与结果见 [实现记录](Plan.md)。
> 本项目自有文本编辑内核，不以 `gui.TextView` 或私有 `textEditor` 为基础。
> 2026-11-11 的模型与布局所有权更新见 [独立编辑内核](DesignEditorCore.md)。

## 1. 定位、范围与阅读顺序

模块路径为 `github.com/golang-gui/goui-sourceview`。作为 GOUI 的可选扩展，
本仓库负责代码编辑行为、语言、高亮、配色和源码呈现，独立发布；
GOUI 不反向依赖本模块。

首版交付可编辑的单光标代码控件：IME、导航与选择、剪切复制粘贴、删除、撤销重做、
基础缩进、字面量查找替换、行号、滚动、配色及 **JSON、XML、HTML 三种语言高亮**。
只读是可选模式。基础补全和括号交互见 [补全设计](DesignCompletion.md) 与 [括号设计](DesignPairs.md)。
可选的宿主提供型单行/多行影子文字见 [内联建议](DesignInlineSuggestion.md)，默认关闭，AI 服务由宿主负责。
查找、替换和定位作为 SourceView 的[内置配套界面](DesignFindBar.md)，固定在视口右上角；
控件和输入框使用所属 GUI 样式环境，裸控件只提供操作与高亮能力。
[行标记与执行位置](DesignLineMarks.md) 由文档模型和视图分别拥有；
[色块地图](DesignMinimap.md) 是默认关闭的内部导航区域，复用正文几何与高亮结果。
[视图状态](DesignViewState.md) 通过 SaveState / RestoreState 保存同一文档与修订的选区、滚动锚点及折叠；
恢复复用事件循环中的排版调度，不保存正文、历史或原生资源。
多光标和矩形选择见 [多选区设计](DesignMultiSelection.md)，三批验收见 [记录](PlanMultiSelection.md)。
[保存点](DesignSavePoint.md) 以自有历史身份和输出行尾识别文档修改；
[特殊字符](DesignSpecialCharacters.md) 提供默认关闭的原生 cluster 位置标记与码点说明。
这两项与多光标交互收尾的验收见 [后续三批](PlanEditorFollowups.md)。
语义补全等后续能力见 [Roadmap](Roadmap.md)。

| 阅读顺序 | 文档 | 负责的问题 |
| --- | --- | --- |
| 1 | 本文 | 组成、公共 API、所有权、默认值及固定决策 |
| 2 | [GOUI 接入与扩展](DesignGOUIIntegration.md) | 已有公开能力、真实缺口、跨仓扩展契约 |
| 3 | [编辑核心](DesignEditing.md) | 命令、历史、选区、IME、剪贴板、查找替换 |
| 4 | [语言与高亮](DesignHighlighting.md) | 扫描器、内置及自定义语言、行缓存、增量传播与调度 |
| 5 | [布局与呈现](DesignLayout.md) | 视口、行号、Tab、排版、装饰与资源 |
| 6 | [测试约定与验收](Testing.md) | 样本、断言、规模、平台矩阵与性能目标 |
| 7 | [开发计划](Plan.md) | 切片顺序、前置依赖、产物及退出条件 |

长期原则仍在 [AGENTS.md](../AGENTS.md)。具体实现不能只阅读某个 API 列表而跳过其专题契约。

## 2. 固定决策

1. SourceView 独立实现 Widget、输入行为和排版缓存，复用 GOUI 的框架设施。
2. 自有正文存储、历史、位置、预编辑、编辑几何及段落缓存；`Document` 是唯一公开文档入口，GOUI 提供 GUI 和原生 TextLayout。迁入的公开设施保留来源与许可，在本仓独立维护。
3. 以 Document 组合模型、语言和共享分析；选区、预编辑、视口、查找、配色及原生布局属于每个视图。
4. SourceView 实现 `Scrollable`，自行绘制正文并拥有内部配套子控件。外部组合 GOUI ScrollView 提供滚动条；宿主显式使用 `source-view` 样式，统一绘制包含滚动条的外框；行号与正文由同一控件呈现。
5. 首版语言使用自行编写的纯 Go、有状态、可分段扫描器。暂不引入原生编辑器、WebView、Tree-sitter、完整 Monarch 或 TextMate 运行时。
6. 首版在 GUI 线程按预算推进分析；先不引入后台 goroutine、模型快照协议或多线程排版。
7. 首版 token 样式只改变前景色。字号、字重和斜体等按 token 改变度量的能力后续单独设计。
8. 编辑事务与历史在本仓演进；GUI、Tab 排版和剪贴板沿用已发布 GOUI 公开契约，不扩展 TextView 来承载代码编辑功能。

自有扫描器让各语言的状态、取消边界和错误恢复可控。它不承担完整语义解析，
也不承诺读取其他编辑器的语言规则格式；应用可实现公开 Tokenizer 适配其他引擎，
绑定及编辑配置见 [语言扩展](DesignLanguageExtensions.md)。

## 3. 包与依赖

核心公开入口为 `github.com/golang-gui/goui-sourceview/sourceview`，包名仍为
`sourceview`。模块根目录不提供 Go 包；实现、同包测试和三个平台的原生测试辅助
一起迁入 `sourceview/`，其余包路径保持不变。导入路径及类型完整包身份的变化已随
v0.6.0 发布，无需本地工作区；v0.5.0 及更早版本仍按对应版本的旧布局使用。
迁移记录见 [公开核心包迁移](PlanPackageMigration.md)，发布契约见 [v0.6.0](ReleaseV060.md)。

当前落位：

| 包或目录 | 首版职责 |
| --- | --- |
| 公开核心包 `sourceview/` | Document、SourceView、公共 API、状态、生命周期和跨功能协调 |
| `language` | 不可变语言定义、扫描协议、内置扫描器与编辑规则；不导入 gui |
| `scheme` | 不可变代码配色与 token 颜色；不导入 gui |
| `internal/text` | 自有正文存储、行索引、修订、事务、历史、位置、投影、几何、片段及高度索引；不依赖 Widget 或原生对象 |
| `internal/editor` | 编辑计划、缩进粘贴、选区及锚点映射、括号与结构扫描、补全值规范化、定位解析和搜索；不依赖 Widget |
| `internal/highlight` | 行元数据、增量调度、高亮缓存及不可变前景区间索引；不导入 gui |
| `internal/folding` | 折叠快照构建、候选重建、编辑映射、隐藏区间与可见行索引；不依赖 Widget |
| `internal/controls` | 补全列表、查找／定位栏呈现、菜单命令资源、快捷键校验与配套样式；不导入核心包 |
| `internal/view` | 排版资源、预览与装饰几何、主题规则、标记绘制与标签、多行建议排版、空白符索引及缩略图计算；不导入核心包 |
| `ui` | GOUI WidgetView 绑定，不直接导入 platform |
| `example/`、`tests/window/`、`testdata/` | 使用示例、显式窗口验证及固定样本 |

`sourceview` 可以使用 GOUI 的 gui、core、layout、typography、graphics 公开能力；
FindBar 还复用 GOUI widgets.CheckButton，不反向引入框架依赖。
纯算法包可消费 typography 度量类型，不创建原生 Context 或 TextLayout。
`internal/view` 的资源辅助借用核心包提供的 Context，不创建窗口或另一套编辑状态；
核心包仍管理缓存键、修订、失效、淘汰、视口和生命周期。
不将每个内部结构都提升为独立包，不导出行缓存、布局缓存或调度器。

核心包 `sourceview/` 内按职责组织文件；下表文件名均相对此目录，不以文件拆分新增包或公共接口：

| 文件 | 职责 |
| --- | --- |
| `sourceview.go` | 控件状态、配置、选区、语义快照、挂载、卸载及模型变化 |
| `document.go` | 文档、语言定义及共享分析状态 |
| `commands.go`、`search.go` | 编辑命令、历史、剪贴板与注释切换；查找替换、范围与高亮显隐 |
| `editing.go`、`selection_structure.go`、`pairs.go`、`tags.go` | 编辑作业与语言回调协调、结构选区历史和配对所有权；纯计划和扫描委托内部包 |
| `input.go`、`key_bindings.go` | 指针与键盘输入；快捷键配置、匹配及命令分发 |
| `layout.go`、`layout_cache.go`、`paint.go` | 视口布局、可见行映射、命中及滚动定位；普通／分页段落缓存与着色；绘制协调 |
| `completion.go`、`inline_suggestion.go` | 补全会话、队列及输入保留；单行／多行建议的有效性、发布和文档区协调 |
| `companions.go` | 内置查找／替换／定位的公开操作、互斥、视口布局和指针规则 |
| `scheduler.go` | 帧回调、分析计时器及可见区域排版工作 |
| `styles.go` | Basic/Modern 注册、有效样式的读取、缓存和失效；规则构建由内部包负责 |

补全、折叠、语言编辑辅助及 FindBar/GoToBar 仍按已有领域组织。
同一领域的队列、绘制辅助或小控件合入所属功能文件；独立类型不要求独立文件。
`sourceview/` 保留必须访问真实 Document／SourceView 状态的协调逻辑，纯算法和图元不以
仅改名的核心包转发函数继续堆积。补全的少量值适配保留在核心包，以保持公开结构体
真实定义和现有入口；内部算法通过结构约束转换值，避免额外复制整批候选。
补全会话、FindBar／GoToBar 行为保留在核心包；列表、面板、栏内控件、
布局及外观放在 internal/controls，控件动作通过窄回调交回核心包。
折叠及普通编辑辅助按领域维护。
声明式层只绑定 SourceView，不单独声明查找或定位栏。
SourceViewView 实现 GOUI WidgetView 的 Mount／Update／Unmount，不再提供
返回自身的 Build 占位方法。组合应用组件使用 GOUI ComposeView.Build(ctx)，
对象声明使用 ObjectView.Object／Release；这些通用机制由 GOUI 维护。
该契约由 GOUI `d65dc95` 引入，已随 v0.4.0 发布。现有查找窗口用例
通过真实 ComposeView 包装 SourceView，验证组合 State、无包装 Widget、重建、
空内容与重新挂载。编辑器的 Document 和信号仍由原有 WidgetView 绑定管理；
不增加对象声明或祖先关联机制。Surface、类型化输入和共享瞬态面已随 GOUI v0.8.0 接入。
当前 go.mod 固定到可下载的 GOUI `b2543994` 伪版本，再包含 SharedPopover 和输入策略刷新。
关闭工作区验证模块依赖，双仓工作区只用于按需开发；历史取舍见[本地迁移](PlanGOUILocalMigration.md)，
当前结果见[更新记录](PlanGOUIUpdate20261125.md)。
SourceView 的字段按文档与挂载、选区、原生资源、外观、布局、编辑辅助、
输入、搜索和补全分组；分组不引入额外状态对象，也不改变资源所有者。

```mermaid
flowchart LR
    UI["sourceview/ui"] --> V["SourceView：视图与交互"]
    V --> D["Document：模型与语言"]
    V --> E["editor：命令与搜索"]
    V --> G["GOUI Widget / IME / ScrollView / typography"]
    D --> M["internal/text：内容与历史"]
    D --> H["highlight：行索引与分析"]
    H --> L["language：内置及自定义定义"]
    V --> S["scheme：配色"]
```

## 4. 对象与所有权

| 对象 | 拥有 | 不拥有 |
| --- | --- | --- |
| Document | 自有模型与历史、不可变语言定义、语言 ID/epoch、共享行元数据和 token 缓存 | 活动光标、视口、原生对象、文件路径 |
| SourceView | Document 引用、EditSource、选区与视觉 affinity、预编辑、搜索、布局缓存、挂载期订阅 | 其他视图状态、模型历史栈、Application |
| 内部配套栏 | 输入与按钮子树、替换文字、分块计数、挂载期连接；由 SourceView 拥有 | Document、历史 |
| ScrollView | 滚动偏移、滚动条与视口裁剪 | 文档和代码编辑策略 |
| Scheme | 复制后的不可变颜色表与版本身份 | Widget、系统订阅、原生资源 |
| 挂载期 Document 连接 | 一个模型订阅、已挂载视图登记、分析驱动者 | 脱离视图后仍无限运行的任务 |

Document 本身只有 Go 数据，不要求 Destroy。首个视图挂载时连接模型，最后一个视图
卸载时断开并释放分析工作缓存；无挂载视图期间可直接操作模型，下次挂载按修订重新建索引。
应用长期监听内容直接使用 `Document.ConnectChange`，自行管理 handle。

SourceView 构造时不创建原生资源，不建立从外部模型指向控件的订阅。
卸载释放所有模型/根/计时器订阅、布局与预编辑；同一控件允许重新挂载。
未挂载期间模型没有变化则保留选区；修订变化而无法重放中间编辑时，将选区复位到 0，
不猜测映射。已销毁控件不能重新激活。

每个 Document 独立拥有正文与历史。多个视图通过同一 Document 共享内容、历史、语言和分析；
不公开或借用外部模型，不建设全局模型注册表。

## 5. 公共 API 草案

以下声明位于核心包；省略实现和普通配置 getter，不省略语义约束。
这里的类型和方法是本项目计划 API；GOUI 扩展另外列在对应专题。

```go
package sourceview

import (
    "github.com/golang-gui/goui/core/geometry"
    "github.com/golang-gui/goui/core/signal"
    "github.com/golang-gui/goui/gui"
    "github.com/golang-gui/goui/platform/typography"
    "github.com/golang-gui/goui-sourceview/language"
    "github.com/golang-gui/goui-sourceview/scheme"
)

type Document struct { /* private */ }
func NewDocument(text string) *Document
func (d *Document) ID() uint64
func (d *Document) Text() string
func (d *Document) EqualText(text string) bool
func (d *Document) Len() int
func (d *Document) Revision() uint64
func (d *Document) LineCount() int
func (d *Document) LineRange(line int) (TextRange, error)
func (d *Document) LineAt(offset int) int
func (d *Document) Slice(r TextRange) (string, error)
func (d *Document) IsRuneBoundary(offset int) bool
func (d *Document) SetText(text string)
func (d *Document) Replace(r TextRange, text string) error
func (d *Document) ReplaceAtomic(r TextRange, text string) error
func (d *Document) ApplyEdits(edits []TextEdit) error
func (d *Document) Undo() bool
func (d *Document) Redo() bool
func (d *Document) CanUndo() bool
func (d *Document) CanRedo() bool
func (d *Document) BreakUndoGroup()
func (d *Document) ClearHistory()
func (d *Document) ConnectChange(fn func(TextChange)) signal.Handle
func (d *Document) Language() language.ID
func (d *Document) SetLanguage(id language.ID) error
func (d *Document) LanguageDefinition() *language.Language
func (d *Document) SetLanguageDefinition(l *language.Language)

type WrapMode = typography.WrapMode
const (
    WrapNone = typography.WrapNone
    WrapChar = typography.WrapChar
    WrapWordChar = typography.WrapWordChar
)

type SourceView struct {
    gui.WidgetBase
    // private
}
func NewSourceView() *SourceView
func (v *SourceView) Document() *Document
func (v *SourceView) SetDocument(document *Document)
func (v *SourceView) Selection() TextSelection
func (v *SourceView) SetSelection(selection TextSelection)
func (v *SourceView) ReadOnly() bool
func (v *SourceView) SetReadOnly(value bool)
func (v *SourceView) AcceptsTab() bool
func (v *SourceView) SetAcceptsTab(value bool)
func (v *SourceView) SetIndentOptions(options IndentOptions) error
func (v *SourceView) SetWrapMode(mode WrapMode)
func (v *SourceView) SetShowLineNumbers(value bool)
func (v *SourceView) SetScheme(value *scheme.Scheme)
func (v *SourceView) ReplaceSelection(text string) error
func (v *SourceView) ApplyEdits(d *Document, revision uint64, edits []TextEdit, after TextSelection) error
func (v *SourceView) MoveLines(down bool) error
func (v *SourceView) DuplicateLines(down bool) error
func (v *SourceView) DeleteLines() error
func (v *SourceView) Undo() bool
func (v *SourceView) Redo() bool
func (v *SourceView) Copy() error
func (v *SourceView) Cut() error
func (v *SourceView) Paste() error
func (v *SourceView) SetSearch(query SearchQuery)
func (v *SourceView) FindNext(backward bool) (TextRange, bool)
func (v *SourceView) ReplaceCurrent(text string) (bool, error)
func (v *SourceView) ReplaceAll(text string) (int, error)
func (v *SourceView) ShowFind() error
func (v *SourceView) ShowReplace() error
func (v *SourceView) ShowGoTo() error
func (v *SourceView) HidePanel()
func (v *SourceView) RevealSelection()
func (v *SourceView) ConnectSelection(fn func(TextSelection)) signal.Handle
func (v *SourceView) ConnectError(fn func(error)) signal.Handle
func (v *SourceView) ConnectScrollIntoView(fn func(geometry.Rectangle)) signal.Handle

type IndentOptions struct {
    TabWidth int
    IndentWidth int
    InsertSpaces bool
}
type SearchQuery struct {
    Text string
    IgnoreCase bool
    WholeWord bool
}
```

- `NewDocument` 在规范化前识别文档输出换行格式，再创建 UTF-8/LF 模型，初始语言为 plain；
  不接受外部模型。原格式导出、混合换行和末尾空行的契约见
  [文档换行](DesignLineEndings.md)。
- 内置 `language.ID` 为 `Plain`（空 ID）、`JSON`、`XML`、`HTML`；未知 ID 返回错误，原配置不变。同一语言不触发失效。
- `SetDocument(nil)` 回到该控件保留的私有文档（初始为空，保留此前内容）；同一指针是无操作。真正切换取消预编辑、待粘贴和搜索结果，重置选区及视觉状态，并请求从文首显示。
- SetSelection 钳制到模型及 rune 边界；相关行可排版时按 Cluster 修正，保持 Anchor/Caret 方向。程序设置可操作未挂载对象，不触发用户编辑。
- ReadOnly 限制该视图的修改命令，不限制调用方直接修改共享模型；Undo/Redo 在只读时返回 false。
- ReplaceSelection、ReplaceCurrent、ReplaceAll 同样遵守只读，不把公开方法当作绕过用户模式的后门；外部数据装载使用 Document.SetText。
- MoveLines、DuplicateLines、DeleteLines 操作逻辑整行，复用同一权限与历史流水线；规则见 [编辑设计](DesignEditing.md#12-逻辑行编辑)。
- Copy/Cut/Paste 需要挂载及 GUI 剪贴板能力；Paste 返回 nil 只表示请求已受理，其回调可同步发生，后续失败通过 ConnectError 报告。
- 同一个失败只经一个通道报告：同步公共调用返回 error；输入控制器代调用时转为错误信号；异步回调只发信号。
- 用户在只读/禁用模式触发受限输入是正常无操作，不反复发错误信号；公共修改方法仍返回对应模式错误供程序判断。
- 应用长期监听内容使用 Document.ConnectChange；SourceView.ConnectChange 只在挂载期转发。Selection 信号只报告该视图实际变化。
- FindNext 更新选区并请求可见，空查询或无命中返回 false；ReplaceCurrent 仅替换当前选区确实对应的命中；ReplaceAll 为一个撤销单元。内置查找栏在当前替换成功且操作未过期时选择下一项。
- `errors.Is` 可识别 ErrReadOnly、ErrDisabled、ErrNotMounted、ErrUnknownLanguage、ErrInvalidOptions、ErrOperationLimit；平台失败保留原错误链。被取消的过期粘贴不当作失败上报。
- Scheme 是复制并验证后的不可变值；nil 使用所属 Basic/Modern 样式。Root 包提供 wrap 类型/常量别名供 ui 使用，ui 不直接导入 typography。
- 框架契约另需实现 IMClient、Scrollable、Measure/Arrange/Paint/StyleChanged/Snapshot；不将其与用户功能 API 混为一组。

### 声明式类型入口

`sourceview/ui` 直接声明常见配置、事件和资源句柄的类型别名，沿用 GOUI ui 的做法：

| 类型 | 声明式入口 |
| --- | --- |
| 文档与换行 | `Document`、`LineEnding` 及 LF/CRLF/CR 常量 |
| 编辑选项 | `IndentOptions`、`WrapMode`、`WhitespaceMode` 及其全部枚举值 |
| 搜索 | `SearchQuery`、`TextRange` |
| 折叠数据 | `FoldRegion` |
| 补全 | `Completion`、`CompletionContext`、`CompletionProvider` |
| 快捷键 | `Command`、全部 44 个命令常量、`KeyBindings`、`KeyGesture` |
| 文本值 | `TextRange`、`TextEdit`、`TextChange`、`TextSelection`，与 SourceView 核心包同名类型共用身份 |

声明式方法签名使用这些本包名称。别名与核心包类型身份相同，能直接传递已有文档、
选项、选区、回调、补全提供者及快捷键表；不复制模型、包装资源或另建状态。
`BindSelection` 继续使用 GOUI 的 `BindState[TextSelection]`，协调与生命周期机制不变。

`NewDocument`、`DetectLineEnding`、`DefaultKeyBindings` 及
三种内置补全函数只转发到核心包原实现。函数使用普通声明而非可变函数变量；默认快捷键
仍每次返回独立表，补全仍遵守原有有界快照与取消契约。

普通声明式应用可只导入 SourceView 的 ui 和 GOUI 的 ui，按键/修饰键常量使用后者。
语言定义和配色的创建继续使用 `language`、`scheme` 资源包；命令式控件由核心包拥有。
例如：

```go
document := sourceui.NewDocument("text") // 保持在 build 外
view := sourceui.SourceView().Document(document).AcceptsTab(true).
    IndentOptions(sourceui.IndentOptions{TabWidth: 4, IndentWidth: 4, InsertSpaces: false}).
    WhitespaceMode(sourceui.WhitespaceBoundary).
    OnSelection(func(selection sourceui.TextSelection) { /* 更新应用状态 */ })
```

使用示例见 `example/declarative`。已有调用方继续传入核心包和 GOUI 值，无需转换。

## 6. 默认值与配置作用域

| 项 | 默认值 | 作用域 |
| --- | --- | --- |
| 语言 | Plain，应用显式选择或调用语言推测工具 | Document |
| 编辑 | 可编辑，单光标，接收 Tab 作为代码输入 | 视图 |
| 缩进 | TabWidth=4，IndentWidth=4，InsertSpaces=true | 视图 |
| 自动换行 | WrapNone；可切 WrapChar / WrapWordChar | 视图 |
| 输出换行 | 导入识别 LF/CRLF/CR；没有换行时为 LF | Document |
| 行号 | 显示；内部逻辑行从 0，侧栏显示从 1 | 视图 |
| 字体 | 等宽 family 请求，默认 12 pt；显式 GUI 样式可覆盖 | 视图样式 |
| 配色 | 跟随 Basic/Modern；显式 Scheme 仅覆盖代码色 | 视图 |
| 查找 | 空查询、字面量、区分大小写、不限整词 | 视图 |

TabWidth 取 1..16；传 0 取 4。IndentWidth 传 0 取 TabWidth，其余取 1..16；
其他非法值返回错误且不改变配置。修改缩进选项不自动改写已有文本。

文件编码、文件 I/O、文件脏标记、JSONC、正则替换和 IDE 外壳不混入首版模型契约。
基本编辑器可先用已有单范围操作实现；完整首版仍须通过相关通用扩展的验收门槛。

## 7. 三个参考项目与证据

| 项目 | 本轮核对材料 | 采用与取舍 |
| --- | --- | --- |
| GtkSourceView | [View](https://gnome.pages.gitlab.gnome.org/gtksourceview/gtksourceview5/class.View.html)、[Buffer](https://gnome.pages.gitlab.gnome.org/gtksourceview/gtksourceview5/class.Buffer.html)；[5.16.0 context engine 源码](https://github.com/GNOME/gtksourceview/blob/5.16.0/gtksourceview/gtksourcecontextengine.c) 的 idle 更新与时间片 | 参考源码编辑能力的分工和有预算的增量工作；不继承 TextView，不移植 GObject 或其时间片数值。 |
| Scintilla | [组件设计](https://www.scintilla.org/Design.html)、[着色契约](https://www.scintilla.org/ScintillaDoc.html#SCI_COLOURISE)；[5.6.6 官方源码包](https://www.scintilla.org/scintilla566.tgz) 的 PositionCache.cxx:105、564 与 EditView.cxx:235 | 参考 Document/Editor 分离、分层失效和 Tab 几何；不照搬按行缓存模式、旧存储或原生消息接口。 |
| Monaco / VSCode 编辑核心 | [Monaco 概念](https://github.com/microsoft/monaco-editor#concepts)、[Monarch](https://microsoft.github.io/monaco-editor/monarch-static.html)；[VSCode 1.104.3 状态存储](https://github.com/microsoft/vscode/blob/1.104.3/src/vs/editor/common/model/textModelTokens.ts#L216)、[Monaco v0.52.2 HTML 规则](https://github.com/microsoft/monaco-editor/blob/v0.52.2/src/basic-languages/html/html.ts#L92) | 参考入行/出行状态及失效传播、HTML 独立与嵌入区域；不使用 DOM、JS 规则运行时或 UTF-16 位置。 |

核对日期 2026-10-16。在线 Gtk API 页面标注 5.22.1；源码参考分别固定上述版本，
不把不同版本拼成同一实现承诺。Scintilla Design 页含旧说明，仅作架构背景。
本项目的缓存布局、预算、扫描状态及 API 是自己的设计选择，参考源码不构成性能证明。

## 8. 仍需实施验证的事项

本设计已选择实现路径。剩余事项是验证并落实批量编辑、原生 Tab、剪贴板错误契约、
滚动锚定、各后端 Cluster/IME 行为及规模目标，不再将控件定位或三种必需语言作为待选项。
发生实际能力缺口时更新对应专题及 Plan，不自行退回基于 TextView 或只读展示的方案。

样式注册、代码配色与 UI 呈现的边界见 [Basic / Modern 样式接入](DesignStyles.md)。

## 超长逻辑行中的纯文本辅助操作（2026-10-24）

词法元数据直接使用 Document 的逻辑行范围，每轮最多构建 128 行；不重新读取完整
模型只为统计 LF。实际 tokenizer 仍按原有有限输入与语言 State 推进，模型修订变化
使旧工作失效；这不是将语法分析放到后台线程。

缩进规划只读取所需的前导空白，按小缓冲推进，到第一个非空白字符立即停止。
缩进操作的选区合法性由范围与 rune 边界检查，不为了验证而复制完整选区。
这些设施继续属于 internal/editor 与 internal/highlight，不暴露为新的公共框架协议。

## 聚焦期间的输入策略变化

SetReadOnly 通过 gui.RefreshInputMethod 重新查询当前焦点的原生绑定，不切换焦点。
只读时 IMContext 返回 nil，恢复可编辑时重新启用原生输入。重复设置相同值不重置组合。
公开入口已随 GOUI v0.8.1 发布。当前依赖为包含该能力的可下载伪版本，不再要求
使用早期配套分支；版本与验证见 [GOUI 更新适配](PlanGOUIUpdate20261125.md)。
