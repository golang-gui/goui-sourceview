# SourceView 布局、滚动与呈现设计

> 2026-11-11 所有权更新：[独立编辑内核](DesignEditorCore.md) 已替代下文早期复用模型、
> 投影、几何、片段和 GOUI ParagraphLayout 的方案。当前对应实现位于本仓 internal/text、
> internal/view；下文带日期的 GOUI 源码与版本记录保留为历史依据，不能作为继续调用旧实现的契约。

> 状态：首版实现规格。独立 SourceView 复用 typography，自有文本几何，
> 不使用 TextView 的布局或私有缓存。原生 Tab 配置依赖 [G2](DesignGOUIIntegration.md)。

实现入口：`layout.go` 管理测量、估计、可见行映射、命中、光标和滚动定位；
`layout_cache.go` 管理普通／分页段落身份、缓存成员、着色和淘汰；
`paint.go` 消费布局结果绘制正文和装饰。帧间工作集中在 `scheduler.go`，
语义快照在 `sourceview.go`。

[特殊字符表示](DesignSpecialCharacters.md) 借用同一原生几何，按视口/预览裁剪有界扫描与缓存。
正文送入原生排版时对 NUL 作等字节空白适配，避免 Pango 的 NUL 截断契约吞掉行内后缀；
模型、保存字节和坐标仍为原值，停靠遵循适配后原生 cluster。此适配不依赖标记开关。

`internal/view.ParagraphResources` 持有每个缓存段落的原生布局、行号布局、
分页布局及同一份测量几何；绘制、光标、命中与预览共享这些几何。
核心包保留缓存键、最近使用顺序、修订、可见区域钉住及失效策略，先移除缓存成员，
再按正文、分页、行号的原有顺序释放资源。预览只借用已缓存的首屏几何，
不为绘制或快照准备缺失页面；分页绘制的显式 clip 由内部辅助限制在预览矩形内。
`internal/view.InlineLayout` 负责多行建议的原生试排、几何和资源释放，借用核心包的
有效性检查；原生回调使请求失效时释放尚未发布的资源。建议会话、发布、正文高度
及滚动范围更新仍由 SourceView 负责。单行建议和原段落不共享可变原生资源。
内部辅助不反向导入核心包，不新增 Context、文档或选择状态；缓存、线程亲和和
完整段落测量的现有边界不因内部拆分而改变。

## 长段落片段布局目标（2026-10-20 修订）

2026-11-14 随机分页方向修正：LTR 逻辑段落的局部窗口若先遇到 RTL 强字符，
在原生布局边界加入段落方向及前一强字符上下文；接缝测量使用同一规则。
普通以 LTR 强字符开头的窗口不增加前缀。方向前缀不进入模型，映射时扣除其 UTF-8 字节，
不改变有界窗口、原生资源所有权、页面上限或绘制预算，也不通过忽略接缝错误继续显示。
依据 Unicode [UAX #9 P2/P3](https://www.unicode.org/reports/tr9/#P2) 的段落基方向，
以及 Pango [auto_dir](https://docs.gtk.org/Pango/method.Layout.set_auto_dir.html) 的逐段方向推断；
这是本仓自有分页策略的修复，不修改 GOUI typography。
独立原生回归用显式 LTR 参考逐行核对起点、长度、X 与宽度，旧版失败、修正后通过；
该回归在 Linux / Pango 1.50.6 执行；Windows/macOS 原生运行尚未重验。

Reflow 及其接入已经通过 Git 回退。TextLayout 保持文字、格式、约束输入以及
测量／渲染输出；片段范围、测量值缓存、可视区布局、调度和失效由上层负责。
同一输入的度量副本可以脱离原生布局保存，不要求 typography 参与缓存运算。
共用设计见 GOUI 的
[文本片段测量与布局](../../goui/doc/DesignIncrementalTextLayout.md)，本仓接入见第 11 节。
这是相邻检出下的开发设计，不是已发布版本能力。

先有限样本估计范围，再测当前几屏，保存范围及只读度量，按事件循环分步补齐。
SourceView 继续独立管理语法、折叠投影和装饰；不等待后端增加可恢复分析接口
才能验证片段缓存。边界上下文正确性单独验证，未确认片段不能伪装成准确几何，
也不退回同步整段。允许文字和着色延迟，Paint、命中与快照不强制补齐整段。
同步 SetSelection 的 cluster 校正需明确处理，不能隐藏阻塞回退。

当前使用自有 `internal/text.Geometry.LineAtY`／`SelectionLines`，选择、搜索、词出现
及预编辑装饰只为可视行及相邻边界候选生成矩形。保留完整矩形高度，避免因
提前裁剪而改变预编辑下划线位置；最终像素裁剪仍由 Painter 完成。
短范围的配对装饰也受益于 Geometry 的逻辑行索引。

2026-10-21 已接入普通值 Fragment：保存独立度量快照，超过 32 个有序显示行时
按需创建详细几何，每个 Geometry 最多缓存 4 页。原生布局释放后快照仍可查询。
这仍只优化已取得的度量。2026-10-21 的视口调度进一步把已挂载视图的缺失段落
交给帧回调逐个准备，见第 12 节；每次 native 调用仍测完整逻辑段落，单条极长
段落的调用无法中断，不能宣称已解决其卡顿。最近两个有效宽度的完整布局可直接恢复。
原型、依赖与验证见
[长段落实施记录](PlanIncrementalTextLayout.md)。

## 1. Widget 与滚动组合

SourceView 嵌入 WidgetBase，实现 Widget、IMClient、Scrollable、
ScrollIntoViewRequester。正文的焦点、IME 和语义属于 SourceView；内部配套输入
保留各自的焦点、IME、选择与语义，不参与正文滚动范围。
行号是该 Widget 的源码侧栏，不为每一行创建子 Widget。

使用方式为 SourceView 放入 GOUI ScrollView。Scrollable 路径把 SourceView 安排为
实际视口大小，通过 LayoutVisible(viewport, offset) 交付偏移；
SourceView 自己应用正文偏移。不能再把 Arrange 的原点减一次 offset。

没有滚动宿主时，Arrange 使用本身 Size 和零偏移安排可见内容；
不会隐式创建第二套滚动状态或全局滚轮处理器。
滚动条、滚轮物理行为及宿主范围钳制仍属于 GOUI。

2026-11-25 锚点有效期补充：宿主交付了不同的滚动偏移，且当前没有待定位的
锚点或显式 Reveal 时，前一视口的文本锚点立即失效。目标视口的帧预算排版完成后
再捕获新锚点；在此之前的外部编辑保留当前偏移，不回放前一视口的位置，也不为
保留尚未测量的显示行而同步排版。已有的待定位锚点与 Reveal 仍按各自生命周期解析，
不将它们自身的偏移校正当作冷滚动失效。见[GOUI 更新验收](PlanGOUIUpdate20261125.md)。

Measure 遵循 GOUI 的 Constraint/MinSize/MaxSize 契约；未知视口不测量整个文档。
Arrange 先调用 WidgetBase.Arrange 保存矩形。正文估计范围改变时请求正常布局，
不在 Paint 中递归 Arrange，也不在单帧中为收敛滚动条无限循环。

## 2. 坐标与固定侧栏

设 `g` 为侧栏宽度，`p` 为正文内边距，`sx/sy` 为宿主偏移。
段落原点 `(x,y)` 位于未滚动正文坐标，包含正文 padding：

- 正文绘制点：`(g + x - sx, y - sy)`。
- 正文命中点：`(localX - g + sx, localY + sy)`。
- 行号 X 固定在侧栏内，Y 使用同一段落/显示行的 `y - sy`。
- 正文 clip 为 `[g, viewportWidth)`，侧栏 clip 为 `[0,g)`，两者都限制在控件局部边界。
- 不折行的内容宽度为 `g + p + 已知最大正文宽度 + 1 DIP 光标宽度 + p`，内容高度为段落累计高度加上下 padding。

因此侧栏不水平滚动，正文的可用宽度为 `viewportWidth-g`。
Wrap 开启时排版宽度为 `max(0,viewportWidth-g-2p)`；
宽度为 0 时不发非法排版约束，保留空显示及可靠范围。

为让 caret 不藏到固定侧栏后，正文矩形 `(x,y,w,h)` 的 reveal 请求为
`(x,y,g+w,h)`，交给宿主的未滚动内容坐标协议。
这是把 caret 的可见区从 [0,V] 缩成 [g,V] 的左右不等式推导，不能再额外加 g 到起点。
超宽目标按宿主“优先 leading edge”契约处理。需要真实横向滚动集成用例验证此公式。

## 3. 逻辑行、显示行和高度

当前实现一个逻辑行（不含 LF）通常创建一个 TextLayout，生成 1 个或多个显示行；
目标片段方案将一次测量范围与逻辑行解耦，见第 11 节。
模型 LF 保持逻辑段落边界，软折行只改变视图，不能写回文档。

每个视图持有 HeightIndex，未度量行用基准行高估计；
实际字体 fallback 或 Wrap 可以使行高不同，不能强制与代码字体常量相同。
LayoutVisible 查询覆盖视口的逻辑行及其后一个逻辑行；已挂载视图把缺失结果交给
帧回调测量，未挂载的离屏调用保留同步行为。准备完成后更新实际高度并请求正常布局。
可见范围重新查询并迭代一次；仍有修正时请求下一次正常布局，不无限追算全文。

全文 Reset、SetDocument 和挂载需要重建全部段落时，失效立即登记排版工作，不等待 Paint
遇到缺失缓存才排队。这三种情况另登记一次可见区域初始化：首次有效 Arrange / LayoutVisible
允许准备当前可见段落及后一段落，逐段收缩超出实际可见范围的估计行；每次调用仍至多两轮。
初始化持续到首次有效 Paint 开始，使 ScrollView 的有限次滚动条布局改变宽度时，
当帧仍能准备新宽度的正文。普通编辑、滚动和后续宽度变化继续使用帧预算；Paint 不补测正文。
显式收起/展开长行以及修改已收起行后恢复显示，也使用这次有限初始化，以衔接滚动条占位变化；
保留各宽度的原生缓存，不因收起而重建文本。详见 [长行收起](DesignLineCollapse.md)。

初始化只属于登记时的文档、修订和挂载代次；新编辑、重置或资源释放取消旧请求，
连续重置以最新请求为准。原生调用重入后仍检查修订、布局代次及生命周期。零视口保留初始化请求；
超长段落复用 ParagraphLayout 的有限次分页准备，不同步排全文。这是全文重建时的有限初始化，
不承诺原生单次排版可中断或有固定耗时。复现与验收见 [SetText 验收](PlanSetText.md)。

HeightIndex 与 Document lineStore 的 splice 对齐；二者不共享同一个可变索引。
重估后保持顶部锚点（LineID、行内 byte、相对 Y），借当前宿主 offset 和锚点的新位置
计算目标视口，再通过 ScrollIntoView 的视口尺寸请求实现恢复。
程序导航有未完成 caret reveal 时优先 caret，避免与顶部锚点请求来回竞争。
若行被删除，锚定到相邻存活逻辑位置；禁止复用已失效行号。

Caret reveal 保留当前文档、修订、选区代次和挂载代次对应的逻辑请求，而不是只发送一次
基于估计高度的矩形。每次可见区布局先测量覆盖区域，再查询一次覆盖范围；仍有变化时
交给下一次正常布局，不预排全文。用更新后的 HeightIndex 和原生 caret 几何重新请求最小滚动。
发送请求前，额外测量从目标前约一个估计视口至目标后一行的段落，避免先滚动再补测目标上方行
而把光标再次推到视口外；基准行高是实际段落高度的下界，因此该范围能覆盖目标下边缘定位需要的行。
只有收到宿主 `LayoutVisible` 的当前偏移、覆盖区域已经测量且目标可见时才完成请求，
然后重新捕获顶部锚点。`Arrange` 使用的保留偏移仅供临时布局，不能确认请求完成：
重挂载时宿主偏移可能已归零，而控件仍保存上次偏移。

零视口或尚无 typography 时等待首次有效分配；首次挂载可接续未失效的请求。
新选区（包括指针选择）、文档修改/替换及卸载取消旧请求；原生调用和滚动信号返回后
核对请求身份、修订和生命周期，不能覆盖回调创建的新请求。请求完成后的普通滚动不追随 caret，
没有未完成请求的折行、字体和主题操作仍保持顶部锚点。目标大于视口时按 ScrollView
优先 leading edge 的契约完成，不为无法容纳的完整矩形持续请求布局。

参考与取舍（2026-10-18 核对）：

- [GTK 4.20.2 gtktextview.c](https://github.com/GNOME/gtk/blob/4.20.2/gtk/gtktextview.c#L2760)
  的 queue/flush scroll 保留 mark，flush 时先验证目标附近的布局并更新 adjustments；
  源码明确说明后续验证可能把目标推到屏幕底部之外。借鉴逻辑请求和先验证布局的顺序，
  复用 GOUI 的事件循环与 ScrollIntoView，不引入 GTK mark/adjustment 对象。
- [VS Code 1.105.0 viewLines.ts](https://github.com/microsoft/vscode/blob/1.105.0/src/vs/editor/browser/viewParts/viewLines/viewLines.ts#L566)
  保留横向 reveal 请求，在目标行渲染后计算水平位置；这是该版本源码的横向行为，
  不能据此声称 Monaco 使用本项目的可变行高策略。采用“几何可用后完成”的原则，不引入 DOM 或动画调度。
- [Scintilla SCI_SCROLLCARET](https://www.scintilla.org/ScintillaDoc.html#SCI_SCROLLCARET)
  文档承诺需要时滚动至当前光标；采用最小可见性目标，不增加 caret policy 配置矩阵。

以上是参考源码/文档；本项目的旧版复现和本轮实测结果另见 [中大文件验证](PlanLargeFiles.md)。

换字体或 Wrap 会使高度估计重建；配色不重建高度。仅宽度／侧栏变化保留旧高度作为
估计，当前宽度的结果逐步替换，不能用旧高度宣称准确折行。避免把全部高度立即压成
单行、隐藏滚动条、改变有效宽度，再显示滚动条而触发第二次排版。
不折行时水平范围来自已度量行，维护带行身份的已测宽度索引及其有效性：
不能在最长已测行被删除后永久保留旧横向范围，也不为求精确最大宽度每帧排全文。
尚未度量的行可能更宽，因此这是已知下界，不能称为全文件宽度上界；
进入长行后扩大范围，后台分帧工作可以补齐估计，诊断记录中明确范围的可信度。

## 4. 段落缓存与 Geometry

缓存至少记录 LineID/ContentVersion、投影代次、字体/字号/Tab、WrapWidth/模式、
typography Context 身份、TextLayout、度量与 Geometry。
不能以全局 Model.Revision 作为唯一 key，让一个字符编辑摧毁所有未改变段落。

- 文本、字体、Tab、Wrap 或 Context 改变：销毁/替换 native layout，重建度量与 Geometry。
- token/代码配色/选区前景变化：更新范围颜色和栅格状态，保持几何及 HeightIndex。
- 仅宽度变化：以有效正文宽度区分完整布局，恢复仍在缓存中的宽度时复用其原生对象、
  度量快照和几何。新宽度不修改旧对象，不把旧宽度坐标作为新结果。
- 根挂载、窗口或 Context 变化：所有相关 native 资源失效，不能跨 Context 复用。
- 上层复制度量切片及其嵌套 Clusters，副本在 Geometry 使用期保持只读且存活；
  副本不依赖原生布局寿命，淘汰布局不必丢弃测量值。
- 为了可见段落而创建的空行布局失败时，用可靠基准行高形成空几何，错误仍按资源操作语义反馈。

颜色路径保持度量是首版要在 M0 验证的后端前提，而非仅凭 setter 名称推断的事实。
首次应用 token 颜色应在取得最终度量之前；主题/选择颜色变化后如实测度量有变化，
必须失效 Geometry 并核对排版后端契约，不能继续使用旧命中数据或让光标与文字分离。

当前缓存按 LRU 管理：每个文本身份最多保留两个有效宽度；全视图以 128 项及各项
输入文本字节之和 8 MiB 为软界限。当前访问项、当前宽度的可见区域、未完成 reveal
邻域和顶部锚点结果保留，允许工作集超限；否则高视口超过 128 行时会反复淘汰尚未
展示的结果。缩小／离开后恢复预算淘汰，已编辑旧身份不能因行号相同而继续保留。
不是为每个宽度分别分配 128 项或 8 MiB。持续拖宽淘汰同文本的
最旧宽度，再应用全视图界限。字体、Tab、Wrap 模式、文档重置、预编辑投影、挂载及
Context 变化仍释放全部旧输入资源；局部编辑继续借助稳定 LineID 保留未变后缀。
宽度使用实际送测的 float32 值，不取整合并不同约束；不换行固定为原有测量约束。
侧栏变化按扣除后的宽度区分。Snapshot 只读当前宽度，不能命中另一宽度的坐标。
返回旧宽度时仍核对 token／主题／选区前景指纹，按需更新颜色，不恢复过期着色。

淘汰先移除缓存所有权，再释放原生对象。销毁回调切换文档或销毁控件时，终止旧调用，
不发布已释放的段落。不同视图仍拥有独立缓存，不共享可变 TextLayout。
原生对象的真实内存不能用输入字符串字节数冒充，验收还要观测进程与后端资源。
首版不另造文字位图缓存，优先让 Painter.DrawTextLayout 复用既有后端缓存。

2026-11-18 补充：宽度准备期间保留一份完整视口的绘制命令及文字原生资源引用，
见第 12.1 节。已退出布局缓存但被该画面保留的资源也计入全视图软预算；最小工作集包含
最新宽度与上一完整画面，可以超出软界限。这份引用不提供第三份可查询的编辑几何。

## 5. Tab、字体与 Cluster

默认请求等宽 family、12 pt。当前 GOUI 的 textFormatFromStyle 直接把 Style.FontSize
作为 typography.FontInfo.Size（pt）使用，SourceView 沿用这一契约，不额外乘 96/72。
实际行高、空格 advance、padding 和视口坐标是 DIP，优先取排版实测度量。
字体 fallback、CJK、组合字符及双向文本始终以原生 shaping 为事实。

Tab 间隔来自 `TabWidth * 基准字体空格 advance`，由 G2 在 native layout 中表达；
模型仍保留一个 U+0009，不扩成可逐空格选择的伪文本。
反缩进按源前导空白处理，正文中的 Tab 视觉导航按 Cluster。

首版 token 不改变 font，避免分析完成后悄悄移动 caret 和折行。
以后允许 token 字重/斜体时，要将度量影响纳入同一失效契约再开放 Scheme 字段。
代码字体的连字行为沿用原生结果；没有 OpenType feature API 就不承诺可关闭连字。

Geometry 用真实 TextLine / TextCluster 重建，使用 Position.Upstream 表示软折行和 bidi
边界的视觉 affinity。上下导航按 preferredX 选最近合法视觉停靠点，
左右导航用 Geometry.Visual，删除用逻辑 Adjacent；两者不能混为按 byte 加减。

## 6. 行号和选区几何

行号以 1 起始，空文档显示 1；末尾 LF 后空行有下一行号。
仅在每个逻辑行首个显示行画一次行号，续行侧栏留空。
宽度按当前最大行号实测、左右 padding 及分隔线计算，位数跨阈值只触发布局一次；
不能依赖“所有数字必等宽”的假设。

跨行选择包含 LF 时，在行尾显示最小换行选择标记；
最后一行不存在 LF 时不额外涂出无限宽背景。
RTL 的同一逻辑选区可能分裂成多个视觉矩形，使用 Geometry.Selection，
不能将 Anchor/Caret 的两个 X 直接连成矩形。

读者隐藏行号时 g=0；改变字号、侧栏宽度或折行后，命中、候选框和 reveal 使用新几何，
不得各自补偿像素差。

## 7. 配色、绘制顺序与主题

`scheme` 提供经过验证的不可变颜色表、内置 Light/Dark 和 token fallback。
颜色以标准非预乘 color.NRGBA 存储，进入 graphics 通过既有转换；
不重复预乘。Token.Kind 未在方案中指定时使用普通前景。

当前配色接口：

```go
package scheme

import (
    "image/color"
    "github.com/golang-gui/goui-sourceview/language"
)

type Definition struct {
    Name string
    Background color.NRGBA
    Foreground color.NRGBA
    GutterBackground color.NRGBA
    GutterForeground color.NRGBA
    CurrentLine color.NRGBA
    SelectionBackground color.NRGBA
    SelectionForeground color.NRGBA
    InactiveSelectionBackground color.NRGBA
    SearchBackground color.NRGBA
    CurrentSearchBackground color.NRGBA
    BracketMatchBackground color.NRGBA
    BracketMatchBorder color.NRGBA
    Caret color.NRGBA
    PreeditUnderline color.NRGBA
    Border color.NRGBA
    Tokens map[language.Kind]color.NRGBA
}
type Scheme struct { /* private */ }
func New(definition Definition) (*Scheme, error)
func Light() *Scheme
func Dark() *Scheme
func (s *Scheme) Definition() Definition
func (s *Scheme) Color(kind language.Kind) color.NRGBA
```

New 拷贝 Tokens；Definition getter 也返回独立 map。基础前景、背景必须不透明，
未知 Kind 或不满足基础字段契约返回错误；普通叠加背景允许 alpha。
SelectionForeground 的 alpha 为 0 表示保留语法前景，并规范化为零值；255 表示活动选区的
显式统一前景。1–254 返回错误；不会把透明文字传给原生排版。
Light/Dark 返回可安全共享的不可变实例；修改以取得 Definition、修改副本、New 的方式完成。
应用不能改变共享 map 后依赖隐式刷新，也不以 Name 是否相同判断两个方案身份。

内置方案颜色如下（六位色值不透明，八位色值为 RRGGBBAA）：

| 字段 / Kind | Light | Dark |
| --- | --- | --- |
| Background / Foreground | #ffffff / #24292f | #1e1e1e / #d4d4d4 |
| GutterBackground / GutterForeground | #f6f8fa / #6e7781 | #252526 / #858585 |
| CurrentLine | #f3f6fa | #2a2d2e |
| SelectionBackground / SelectionForeground | #4682dc40 / 保留语法 | #79bbff40 / 保留语法 |
| InactiveSelectionBackground | #4682dc20 | #79bbff20 |
| SearchBackground / CurrentSearchBackground | #ffe58f / #ffd166 | #5c4b00 / #805e00 |
| BracketMatchBackground / BracketMatchBorder | #e6eef7 / #9aafc4 | #35414d / #667a8d |
| Caret / PreeditUnderline | #24292f | #d4d4d4 |
| Border | #d0d7de | #454545 |
| KindProperty | #005cc5 | #9cdcfe |
| KindString / KindEscape | #0a7f39 / #6f42c1 | #ce9178 / #d7ba7d |
| KindNumber / KindKeyword | #0550ae / #8250df | #b5cea8 / #569cd6 |
| KindDelimiter | #57606a | #d4d4d4 |
| KindTag / KindAttribute | #116329 / #953800 | #569cd6 / #9cdcfe |
| KindEntity / KindMeta | #8250df | #d7ba7d / #c586c0 |
| KindComment / KindInvalid | #6e7781 / #cf222e | #6a9955 / #f44747 |

KindPlain 使用 Foreground。这个颜色表是本项目初始设计，不是对其他编辑器主题文件的复制或兼容声明。

默认 nil Scheme 根据所属 GUI stylesheet 解析代码颜色。Basic 使用 Light；Modern 按
Options.Dark 选择语法色并适配官方正文，以主题焦点色生成真实半透明选区。SetScheme 只覆盖代码色，nil 恢复样式。
控件不订阅系统设置；应用/声明式层更新完整 stylesheet，StyleChanged 同步颜色和字体。
具体注册、样式名、UI 边界与失效契约见 [样式接入](DesignStyles.md)。

绘制顺序：

1. 编辑区和侧栏背景、边框。
2. 当前行背景。
3. 已确认括号配对的淡背景，再画普通搜索命中、当前搜索命中背景。
4. 选区背景（活动 alpha=64、非活动 alpha=32），按既有预乘颜色契约叠加到下层。
5. 括号细边框，再画语法前景；只有显式配置不透明 SelectionForeground 时才覆盖活动选区。
6. 预编辑下划线、行号/分隔线。
7. 活动 caret 与焦点装饰。

括号独立主题色、内缩边框及确认条件见 [括号设计](DesignPairs.md)，不修改语法颜色或排版度量。

段落保留已应用的基础前景及规范化的有效颜色范围：按 token 和显式选区前景的
叠加结果计算，合并相邻同色范围，省略等于基础前景的范围。分析版本、语言标识或
token 分段变化而最终颜色相同时，只更新样式身份，不调用 native SetTextColor。
新布局已从 TextFormat 取得基础色，不再重复覆盖整段。实际颜色改变时，必要的
全范围基础色覆盖清除旧 token/选区，再应用新范围，防止遗留颜色并约束后端属性
数量。范围缓存归属该段落，与 native 资源一同淘汰；各视图和近期宽度不共享可变
状态。颜色更新仍检查生命周期重入，不改变测量几何。
未完成高亮区域用普通前景；无高亮也能完整选择和编辑。

Caret 闪烁使用挂载期、焦点期计时器，失焦/隐藏停止；每次编辑/导航重置为可见。
不为闪烁启动独立 goroutine，Root 帧连接只在有实际工作时请求新帧。

## 8. 长文件与超长行边界

常规验收 profile 的规模见 [Testing](Testing.md)。
词法分析可分片，原生 NewTextLayout / MeasureMetrics 仍可能是不可中断的单次调用，
“有 2 ms 高亮预算”不等于“所有 UI 工作受 2 ms 限制”。

首版对可见逻辑行仍采用完整 native paragraph shaping，不在未知上下文处分割
复杂文字或只画前 N 字节。超长行保留完整文本、选择和编辑，但单次排版延迟需要实测；
极端单行不承诺与常规文件相同的延迟。

编辑通知按逻辑行 splice 标记被替换的旧段落，并映射未变段落的当前行号。
新行身份缺失测量时，可在现有、有界的视图缓存中寻找“已被替换、完整文本逐字节
相同、测量宽度相同”的段落，转移其唯一资源所有权到新身份，复用尺寸、Fragment
和 Geometry。退格恢复原文、撤销及重做因而可避免重复原生测量；不限定字符集。
字体、Tab、WrapMode、Context 或文档变化仍清空这些资源。词法状态可能不同，
复用时必须重新确认当前有效颜色，不能把旧 token 版本相等当成旧颜色有效。

不从仍有效的另一段落借用 native layout，不在两个当前身份下保留同一个可变对象。
旧/新文本和各宽度共同受现有 128 项、8 MiB 源字节的 LRU 约束，可见工作集依既有
规则保护；这是近期值复用，不承诺整个撤销历史常驻，也不缓存共享文档级原生对象。
缓存命中仍检查重入和销毁状态；初次遇到新文本/新宽度的原生排版没有因此变成有界。

文字位图由 GOUI Painter 按可见像素区域生成，不能为完整超长段落分配原生 surface，
也不能先生成全文位图再裁剪。`Rasterize(scale, region, buf)` 的 region 位于原布局的
光栅像素平面，返回尺寸和位置严格由 region 确定，不增加 TextBitmap.Origin。
Painter 对整个布局原点只取整一次，分块光栅化后拼接为单张可见区域图片，避免块边缘
合成接缝；SourceView 继续只调用正常 DrawTextLayout，不复制后端裁剪或字形处理。
这些能力需要 GOUI v0.2.0 之后的区域光栅化接口；已发布 v0.2.0 不能编译本轮更新的
直接 Rasterize 使用者。暂以未提交的双仓工作区联调，不修改发行版本号冒充已发布。
通用契约及限制见相邻 GOUI [区域光栅化设计](../../goui/doc/DesignTextRasterization.md)，
本仓场景及结果见 [长行验收](PlanTextRasterization.md)。区域光栅化不保证 shaping、
语法着色或 Cluster 几何查询的耗时有界。

先在第一轮布局原型验证 16 KiB、64 KiB、1 MiB 单行的输入/导航及原生内存。
若首版常规 profile 也不达标，实施计划必须暂停相关交付并设计窗口化 shaping 等
独立能力，不能通过静默截断内容、丢弃 Cluster 或随意放宽阈值掩盖问题。

## 9. 资源与语义快照

所有 native layouts 在 GUI 线程创建/销毁，Context 由 Application 持有；
视图卸载先释放 layouts，再断开最后的根引用，不销毁共享 Context。
Paint 只借用 Painter；不缓存它，不手工绘制其他 Widget 的子树。

Role 使用可扩展的 `gui.Role("sourceview")`，TextEditingInfo 报告完整 Length、
当前选区、只读状态和有界 VisibleRange/VisibleText；整份文档不重复写入 WidgetInfo.Text。
可见原文摘录上限 64 KiB，向 rune 边界截断；其范围必须与文本逐 byte 对齐。
超长行的可见摘录使用已缓存段落几何定位视口左上文字，在其前方最多保留 1024 byte
上下文，截取一个不超过 64 KiB 的连续区间，起止向合法 UTF-8 边界收敛。只读取缓存，
不为 Snapshot 创建原生布局或改变选区、视口；缓存尚未就绪时保留行首降级。
不能拼接不连续片段冒充一个 Range。

Preedit 另外报告，不能混进 committed range。
若在模型重入通知中尚未追平修订，按编辑专题暂不发布 TextEditing/Text，避免新旧状态混用。
Attributes 使用 `sourceview.language`、`sourceview.revision`、`sourceview.analysisPending`
等带命名空间的 JSON 值；不暴露 native/Model 对象。
首版只有真实焦点和输入动作，不为行号 token 伪造语义执行入口。

## 10. 着色失效与排版失效分离

段落按文本身份、字体、Tab、折行宽度和 Context 管理原生布局。
独立记录方案身份、语言 ID/定义代次和 token 版本/有效性。仅显式前景覆盖实际活动时，
将段内选区加入原生着色身份；默认选区移动和焦点变化只重绘背景，不重复设置文字颜色。
状态未变不调用颜色 setter；纯颜色变化不重建 TextLayout、Geometry、HeightIndex 或正文宽度。
StyleChanged 只在实际字体配置变化时失效度量；禁用引起的输入/预编辑取消仍按原有行为执行。

重着色先用普通前景覆盖全文，再应用当前有效 token，最后按需覆盖显式活动选区前景。
行号布局独立更新前景；旧 token、撤销的选区和旧方案不能残留。
全文颜色覆盖必须真正替换旧范围记录，不能在长寿命布局中永久累积颜色操作历史。
GOUI DirectWrite 的完整覆盖回收修正是本实现保持范围记录有界的前置条件。

初始高亮元数据完成后，同一修订/行号的临时段落缓存转接到稳定 LineID，不重新 shaping。
语言切换保留已完成的文本元数据，取消旧扫描工作并使全部词法结果失效；不重建文本布局。
同 ID 更换定义也更新颜色身份；尤其切为无扫描器定义时，即使 token 版本未变，仍清除旧色。
若索引尚未就绪仍可重新安排元数据构建，正文先保持普通前景。
模型 Reset、文本变化、字体/Tab/折行/Context 变化仍走正常排版失效。

真实活动焦点独立于规范化后的着色身份捕获；原生布局创建与颜色调用返回后仍核对
实际焦点、文档、修订、选区、挂载代次、布局代次、缓存所有者和着色状态；
重入销毁/换文档/换方案时不继续使用旧对象。缓存先移除所有权，再销毁原生资源。
原生范围样式只改变前景是本切片经实测验证的条件，不推广为任意字体属性变化都能复用几何。

参考与取舍：

- [GtkSource Style](https://gnome.pages.gitlab.gnome.org/gtksourceview/gtksourceview5/class.Style.html)
  （官方文档 API 5，页面 Library 5.21.1）分别描述 foreground、bold、italic、scale 等属性；
  SourceView 当前仅开放 token 前景，不照搬 GtkTextTag 或 token 字体机制。
- [Scintilla 样式 API](https://www.scintilla.org/ScintillaDoc.html#SCI_STYLESETFORE)
  （页面编辑日期 2026-07-22）将前景与字体样式分开设置；借鉴其职责区分，不引入消息 API 或固定行高假设。
- [VSCode 1.105.0 viewModelImpl](https://github.com/microsoft/vscode/blob/1.105.0/src/vs/editor/common/viewModel/viewModelImpl.ts#L145)
  中 token color 与 theme 使用专门的 view 事件，主题处理还会失效装饰颜色缓存。
  这说明该实现区分颜色事件；不据此声称 Monaco 所有颜色更新均不布局。
- 本模块的原生几何复用结论来自 GOUI 三后端源码核对与测试，具体样本和边界见
  [着色缓存验收](PlanColorCaching.md)，不从上述参考框架推断 GOUI 的线程、资源或度量行为。

## 11. 片段缓存接入规格（实施中）

### 11.1 身份和映射

每个片段记录稳定 LineID／内容版本、模型范围、投影范围、送测上下文及其映射，
再加字体／Tab／宽度等度量键。跨行编辑按实际 Edit 顺序更新，不能用全局 revision
清空所有片段。revision 用于拒绝旧任务；邻近上下文改变时需使受影响片段失效。
不能只以 LineID 不变判定边界状态不变。

折叠只改变可见投影。隐藏片段不主动测量；展开恢复仍有效的测量，未就绪部分
加入正常需求队列。IME 片段增加预编辑投影代次，取消或提交后释放该投影资源。

### 11.2 度量、布局和绘制分开

当前复用 GOUI 公开的 NewFragment／Fragment.Geometry，不复用 TextView 私有缓存。
完整度量复制后，详细几何按需分页；范围测量、视口片段调度及增量后缀仍待实现。
本仓只持有属于本视图的测量副本、布局索引、原生对象和 GUI 需求状态。
一屏由多个有限片段组成，不为一个超长逻辑行构造完整 Geometry。

已测片段在相同有效宽度下直接复用。测量值保留时间可长于原生对象，滚回时
仅为可见部分重建小 TextLayout。详细几何和原生资源先覆盖当前屏、上下各一屏，
加 caret／IME 目标；上层几何缓存按值预算管理，原生资源按覆盖及对象数管理。

token、主题和选区只影响颜色时，不清空度量／折行。颜色范围与片段模型范围求交
后转为布局局部 byte offset，再调用现有范围颜色接口。不能为着色拿整条长行
重新创建布局；实际后端发生的可见重绘成本需单独测量。

### 11.3 可视区、侧栏和装饰

LayoutVisible 只登记最新视口／偏移及工作范围，帧回调逐个准备有限片段。高度
估计先响应滚动，准确行组完成后连同几何发布，保持 LineID／文本位置锚点。
换宽复用值缓存和旧折点提示，优先当前区域，不等待整个逻辑行完成。

模型逻辑行首对应的显示行才绘制行号；片段起点不产生重复行号。折叠标记及固定
侧栏沿用现有坐标。选择、搜索、出现词、配对及预编辑装饰先与已发布片段求交，
再用片段 Geometry 生成局部矩形；不能为一个小装饰建立整段几何。

点击已显示文字只查询片段索引及局部 Geometry。未显示区域的交互请求保留
修订／布局代次，后续输入或滚动取消旧请求；不能显示估计 caret 或迟到地覆盖
新选择。复制与搜索使用模型文本，不为了取得内容而测量。

### 11.4 验证和依赖

先验证有限样本估计、值缓存、同宽滚回、换宽行组发布、局部编辑和后缀复用；
再验证复杂文字边界。完整正确性包含 bidi／isolate、上下文形式、连字、Tab、
组合字和 emoji；固定重叠不视为证明。已知 RLO 失败样本保持验收门槛。

第一阶段不新增 typography 接口。NewFragment 的本地接入依赖未发布 GOUI 提交，
不修改用户已有依赖配置。本节其余条款仍为目标，没有把提案当作已发布能力，也不要求 GOUI
反向依赖本模块。原生／窗口测试在两仓各自组织，未完成排版时必须仍可操作窗口。

选区策略参考：

- [Scintilla Selection styles](https://www.scintilla.org/ScintillaDoc.html#SCI_SETSELFORE)
  （2026-10-17 查阅）明确默认保留原前景，并支持文字下方透明背景；采用该默认，复用 GOUI 绘制顺序。
- [Monaco/VS Code 1.105.0 编辑器颜色](https://github.com/microsoft/vscode/blob/1.105.0/src/vs/platform/theme/common/colors/editorColors.ts)
  将普通主题的 selectionForeground 设为 null，高对比度主题可给出具体色；本项目用现有 NRGBA alpha 表达可选覆盖。
- [GtkSourceView 5 Style Scheme](https://gnome.pages.gitlab.gnome.org/gtksourceview/gtksourceview5/style-reference.html)
  分别定义 selection 与 selection-unfocused；沿用活动/非活动背景区分，未增加新的模式体系。

### 11.5 上下文携带实验的边界

测试原型在每个有限候选前注入零宽方向标记和仍活动的显式 embedding／override／
isolate 控制符；导出时显式移除注入前缀的 byte offset，不删除模型中的控制字符。
注入前缀也计入 512／2048 字节送测上限。前缀占宽、与正文合成 cluster 或单独成行时
拒绝映射，不强行裁剪。FSI 和深度溢出尚未实现，只在实验中明确拒绝，不用于控件。

Pango 1.50.6 下，长 RLO／LRO／RLI 和混合 Unicode 样本的完整行及 cluster 可与整段
一致，但长中性序列、数字和跨窗口括号仍产生不同坐标或方向。反例已成为独立回归，
不能据前几类成功样本将该实验接入正式路径。原有无上下文 RLO 反例仍保留。
方向属性来自已有 x/text v0.22.0（Unicode 15.0 表）；不据此声称与三个原生后端的
Unicode 版本或所有行为一致。扫描段落基础方向的实验也未实现 GUI 分时扫描。

依据 [Unicode UAX #9 rev.52 的 W／N／N0 规则](https://www.unicode.org/reports/tr9/tr9-52.html#Resolving_Neutral_Types)
和[Pango 的段落上下文契约](https://docs.gtk.org/Pango/func.shape_full.html)，活动控制符只是
显式状态的一部分。后续上层方案须处理隐式方向、括号依赖及上下文塑形，准备工作本身
也要分步；不能仅增加固定重叠、反复扩大窗口或同步整段回退来掩盖反例。本节记录
实验限制，不是新增 typography 能力或完整 bidi 支持的承诺。

## 12. 当前视口的段落分帧准备

这是完整段落路径的改善，不把第 11 节的通用上下文片段测量写成已完成能力。
`TextLayout` 仍是同步基础原语，不新增调度接口，不在后台线程测量，也不递归泵送事件。

挂载后，`LayoutVisible`、正文 Paint、caret Paint、IME 位置更新和 Snapshot 不因缓存
缺失而测量完整正文。普通冷滚动仍可逐步准备缺失正文；纯尺寸变化时按第 12.1 节
保留上一完整呈现。颜色滞后时可暂用同一几何的旧颜色并排队更新。
小字号探针、行号仍沿用既有原生路径。词出现边界只读至多相邻四个 UTF-8 字节，不能
为已滚出屏外的选区调用 cluster 导航；默认关闭的空白装饰不扫描整条段落。

复用每个 Root 的 ConnectFrame 和 ConnectBeforePaint：Root 共享约 4 ms，每视图约 2 ms；每次开始下一段
之前检查期限，超时请求下一帧。视图按轮转顺序处理，随后用余量推进共享文档的词法工作。
这只是批次软预算，不能截断一次 native shaping／栅格化，不能承诺每帧不超过 4 ms。

后续大 XML 验证把纯分析从重绘驱动中分离：同一个 frameQueue 的普通 GUI Timer
每 8 ms 推进约 2 ms，只在可见词法结果改变时绘制；帧回调负责正文准备。上述
“帧余量推进”只保留为 Timer 不可用时的后备。具体所有权见 [高亮设计](DesignHighlighting.md)。

只保存“仍有工作”的状态，下一步读取最新宽度、文档和视口；连续缩放／滚动不会累积
已经过时的测量队列。优先顶部锚点和 reveal 目标及其邻域，再准备实际可见区域；这两片
范围分别处理，不能把一次首尾跳转变成扫描整个中间文档，也不能遗漏目标下方可见行。
高度修正最多重查两轮覆盖范围，后续交给下一帧。原生调用返回后核对文档、修订、挂载、
布局代次与销毁状态，失效结果释放后丢弃。

自动创建失败按输入身份保留有界失败缓存，避免同一保留项每帧重报；显式编辑请求可重试，
新输入身份也可重试。卸载、重置及布局资源整体失效时取消工作并释放缓存。
Snapshot 的 `goui.sourceview.layoutPending` 描述尚有视口准备任务；不增加语义动作，
读取快照不测量、不更新颜色。显式 SetSelection、命中及编辑导航仍要求准确 cluster，
冷的极长单段落因此仍可能同步阻塞；后续需要满足上下文正确性的范围测量方案。

参考核对（2026-10-21）：[Scintilla Editor.cxx，提交 c4f1619](https://github.com/mirror/scintilla/blob/c4f161912f4afff81b0697f52f78ad7f0620ac25/src/Editor.cxx#L1508)
分别处理 visible／idle wrapping，Idle 推进尚未完成的折行；
[布局缓存文档](https://www.scintilla.org/ScintillaDoc.html#SCI_SETLAYOUTCACHE)
列出 visible 加 caret 的 page 缓存。采用可见工作集与事件间隔推进原则，复用 GOUI 的
Root 帧事件；不引入其消息 API、全文件预排或多线程测量。与 Monaco 的行身份及测量
复用取舍见第 3、10 节和 GOUI 的 TextEditing 设计。实测与输入来源见
[真实文档验证记录](PlanCorpusLayout.md)。

### 12.1 调整容器尺寸时的完整呈现（2026-11-18）

帧前回调运行时宿主尚未分配新宽度。视口段落准备改在同一 frameQueue 的
`ConnectBeforePaint` 中推进，读取本帧分配后的实际宽度。帧前的输入、列选区等工作与布局后
准备共享 Root 的 4 ms 和每视图 2 ms 软预算，不叠加第二份预算。此处只更新自身排版派生
数据；高度、滚动范围或顶部锚点变化仍请求下一帧普通布局，不同步重新分配控件。

完整可见范围的当前宽度段落都已准备、分页段落也报告视口页完整，且顶部锚点和 reveal
已确认时，Paint 记录一份控件本地坐标的绘制命令。命令只保存不可变的坐标、颜色、
路径副本和原生文字引用，不保存 Painter、Widget、段落 helper 或可变 Geometry 指针。
缩略图沿用自己的当前绘制路径，不保留帧内图片。新尺寸未完整时重放上一份命令；旧画面
保持 DIP 比例，与新旧分配求交后裁剪，每个内部 clip 都受该边界约束，扩大区域填当前背景。
新视口完整后替换整份命令并释放旧份；不维护拖动历史宽度的呈现队列。

挂载时使用视图私有的 typography Context 转发层，应用继续拥有底层 Context。普通缓存
和呈现各自持有文字资源；缓存淘汰或长段落 `SetWidth` 清理旧页时先放弃自己的所有权，
最后一个呈现引用释放后才调用原生 Destroy。实际绘制继续向 GOUI 传原生 TextLayout，
保留后端的类型判断与栅格缓存。呈现订阅原生 `ConnectChanged`，着色或其他原生变更使
旧命令同步标为无效；回调中不销毁正在变更的对象。释放时先脱离所有者、断开变更连接，
再释放原生引用，支持销毁回调重入。视图间不共享这些可变资源。
外观失效比较实际 Scheme 及部件颜色；悬停或几何变化产生的无实质变化样式通知不能
仅因通知代次改变而丢弃完整画面。

每份呈现上限为 65,536 条命令和 8 MiB 去重后的原生输入文本，超限候选不提交。
它只保留上一完整视口，原生退役项与缓存共用软预算；不将文本字节上限等同于后端原生
内存上限。没有可用完整画面或候选超限时，继续使用原有分帧绘制，不为生成回退画面而同步测量正文。

回退仅适用于同一文档修订下的尺寸变化。文档、选区、预编辑、字体、Tab、换行、折叠、
配色、缩放、焦点、搜索和显示装饰等不兼容变化使旧画面无效；普通滚动也放弃旧位置的画面。
挂载变化与整体布局失效立即释放呈现。命中、选区、caret、IME 和 Snapshot 只读当前
宽度的几何，不读这份命令；新几何缺失时沿用原有准备或显式编辑路径。本项不将新动作
加入语义快照，不改变保存、历史或正文。

参考核对（2026-11-18，源码行为，非本模块的跨平台实测承诺）：

- [GtkSourceView 5.14.0 size_allocate](https://github.com/GNOME/gtksourceview/blob/5.14.0/gtksourceview/gtksourceview.c#L543)
  先调父 GtkTextView 分配；[GTK 4.16.13](https://github.com/GNOME/gtk/blob/4.16.13/gtk/gtktextview.c#L142)
  说明改宽后需在绘制前验证可见行，size_allocate 显式 flush 首轮验证。
- [Scintilla c4f1619](https://github.com/mirror/scintilla/blob/c4f161912f4afff81b0697f52f78ad7f0620ac25/src/Editor.cxx#L1842)
  绘制前执行 visible wrapping，高度改变时可以放弃本次绘制并完整重绘；另有 idle 推进路径。
- [Monaco / VS Code 1.95.3 viewLines.ts](https://github.com/microsoft/vscode/blob/1.95.3/src/vs/editor/browser/viewParts/viewLines/viewLines.ts#L604)
  renderText 先建立可见行 DOM，再处理滚动揭示，可延后昂贵的宽度统计。

采用可见结果一致后呈现的原则；本仓保留原生线程亲和及分帧软预算，不移植 DOM、
消息体系或同步整视口验证循环。修复前负对照与本机结果见 [调宽呈现验收](PlanResizePresentation.md)。

## 13. 独立 advance 索引与原生工作边界（2026-10-22）

后续宽度缓存分为已塑形测量、折点／行组、详细编辑几何和绘制资源。字体和实际
上下文未变时，换宽保留前者；仅新建换行迭代，逐个确认当前锚点和视口的显示行。
局部编辑从受影响的塑形／方向上下文边界失效，后缀只有在内容及入口状态均收敛后
才能复用。估计及二分只用于选候选，不能成为最终 caret／选择坐标。

GOUI 新增 `textedit.WrapMeasurements`／`WrapIterator` 的普通值索引，支持前缀
advance、Unicode 字素／换行机会、独立迭代与新行 Tab 原点。这是供本控件接入的
基础算法，**当前 SourceView 尚未使用它替代原生整段折行**。完整度量的构建仍是
前置，不能把快速重算折点的算法基准解释成首屏或真实输入耗时。

GOUI 的 Pango／DirectWrite 批量度量导出已直接用于原来的布局路径；Pango 的区域
栅格化只遍历 ink 与 region 相交的原生行。这些改动不改变控件语义、模型或线程；
仍保留原生完整 shaping／bidi，CoreText 当前已有 run 批量导出，无须为统一而改写。
有限范围塑形的 Pango／CoreText 验证仍为实验，尚无三后端公共范围布局契约；不复制该原生
实现到本模块，不引入 GOUI 私有依赖，也不重新引入 typography Reflow／调度。

详细算法、原生事实与参考版本见
[GOUI 文本片段设计](../../goui/doc/DesignIncrementalTextLayout.md#14-度量索引与换行分离2026-10-22)。
有限工作单元、事件循环推进和完整 Unicode 正确性继续是验收目标；当前冷的超长单行
仍可能阻塞，不能将这一批度量／渲染改进宣称为通用分帧排版已经完成。


普通边界的视觉导航按 GOUI Geometry 的 float32 表示误差处理，不复制其内部
停靠点算法。本轮原生回归覆盖三后端和大坐标不换行文本，真实 Shift+Left／删除
仍走正常事件。与同 byte 的舍入边缘不同，bidi／软折行 affinity 必须保留。
本轮结果与剩余缺口见 [测量优化验证](PlanMeasuredTextLayout.md)。

## 14. 初始高度估计与局部编辑的滚动范围（2026-10-22）

对超过 4096 byte 的单逻辑段落，首次自然尺寸查询用至多 512 byte 的 UTF-8 前缀，
按当前字体、Tab、换行模式和候选宽度估计总高度。样本立即释放，每次高度索引重置
后最多一次。目的在于让 ScrollView 在完整段落测量前保留滚动条空间，减少在两个
分配宽度重复折行。显式不换行和 IME 投影不参与此估计。

该结果只进入暂定高度，不能进入 Fragment、Geometry、caret、选择、命中或绘制。
前缀分布可能与后文不同，甚至很多 byte 没有 advance；完整段落的原生度量始终覆盖
估计，不改变 bidi、连字或组合字符的最终结果，也必须能移除不必要的滚动条。
不通过扫描整段来寻找样本边界，不把“可估计”扩大为“可独立塑形”。

无折叠映射且一次 splice 以一个逻辑段落替换一个段落时，保留它原有的确切高度作为
新输入的估计；几何和原生布局仍按新文本身份失效。待测量期间若退回一行高，会让
滚动条消失并产生中间宽度。多段增删继续更新索引，真实短文本测量后正常缩小范围。

本模块继续通过公开 GOUI 契约测量、排版和滚动，没有引入新平台接口。GOUI 同期
为 TextView 的长段落复用少量近期完整宽度，本模块已有的每文本两个宽度缓存不扩大。
两者都是消除重复工作，尚未完成有限行组、跨宽度 advance 复用或局部编辑后缀收敛。
参考原则、缓存所有权及限制见
[GOUI 分配设计](../../goui/doc/DesignIncrementalTextLayout.md#15-避免重复分配宽度与保留近期结果2026-10-22)。
本批真实操作和失败项见 [分配验证](PlanTextLayoutAllocation.md)。

## 15. 使用现有 TextLayout 的测量与绘制

2026-10-22：撤回本日引入的独立字形工厂、度量及绘制协议。SourceView 只使用
Context.NewTextLayout 创建布局，通过 MeasureMetrics 保存普通值 Fragment，
通过 SetTextColor 更新语法和选区前景，并用 DrawTextLayout 绘制已有布局。
不再依赖 GlyphContext、GlyphLayout、GlyphMetrics 或 ShapedText／WrappedText。

现有近期宽度和历史缓存继续保留完整输入、实际宽度、字体／Tab／换行身份与原生
布局，恢复相同输入及宽度直接复用。不同宽度不共享可变布局，不同视图独立拥有
资源。Fragment 与按需 Geometry 不持有原生句柄，原生对象淘汰后普通值仍然有效。
语法颜色缓存避免重复 SetTextColor，但不承诺后端对颜色更新绝不重新塑形。

更细的测量片段、可视区优先和增量复用属于上层使用策略，沿用前文设计。不能把
任意截取的子串当作完整段落的准确替代，尤其需要保持方向控制符、连字和组合字
上下文。当前完整段落冷排版和陌生宽度仍可能阻塞；撤回前的字形复用性能不能用作
当前路径的性能结论。需要补充能力时先明确现有契约的具体缺口，不预建另一套接口。

双仓先调整 GOUI，再验证本仓使用者；开发工作区使用相邻 GOUI，不改动用户的
本地 replace。无需这次撤回的字形接口，但既有未发布通用能力仍需工作区或合适的
依赖版本，独立构建另行验证。设计边界见
[GOUI 文本布局设计](../../goui/doc/DesignIncrementalTextLayout.md)，本批记录见
[实施记录](PlanShapedWrapping.md)。

## 16. 超长单逻辑行的局部测量（2026-10-24）

超过 64 KiB 的显示段落使用自有 `internal/view.ParagraphLayout`。这一内部 helper
由 SourceView 独立拥有，负责原生窗口、普通值 Geometry、前缀方向
上下文和估计高度；不修改 typography，不要求各后端实现新的排版接口。
本节更新第 15 节中“长段落仍完整送测”的实施状态。

每次视区准备最多增加一个约 4 KiB 的原生窗口，确认的软折点与源 byte 范围一起
保留。未确认的最后显示行延续到下一窗口，不把工作分块变成文档 LF。远处的
Unicode 前缀上下文分批索引，可延迟显示，帧间继续处理最新视区需求。没有 Root
的离屏调用允许少量固定有界步骤，不同步追完整个长段落。

SourceView 的高亮和布局分别调度：语法 Scan 使用原有可恢复 State，按字节推进，
已确认的词法前缀逐步着色，未确认部分允许显示基础前景色。元数据建索引直接查询模型已有的
LineRange，不重复读取整个文件找 LF。此版没有新增逻辑行内部的编辑词法检查点；
一次长行编辑仍可能让该行颜色重新分步分析，不能报告为“着色已即时完成”。

paragraph 的 text 只保存当前已测窗口；textStart 记录它在逻辑行内的真实 byte
起点。语法／选区范围传给 helper 裁切后再应用原生颜色。Whitespace、Home／End、
occurrence 与行尾绘制必须使用这个起点，不能把局部字符串末尾当作逻辑行末尾。
搜索绘制只查询已测范围，真正的全局搜索语义保持原设计。

局部编辑保留长段落 helper，失效编辑点之后的上下文窗口，按需重建。逻辑行拆分、
合并或跨边界替换释放旧 helper；之前逻辑行的修改只映射读取范围，不让一个视图
的窗口引用另一个逻辑行。字体、投影、文档、换行、挂载等仍沿原有生命周期释放。
宽度变化在同一 helper 内更新，只保留文本上下文与估计，不保留旧宽度的长行原生
工作集；短段落已有的两个近期宽度不变。第 12.1 节的上一完整画面可以单独保留旧页
的原生文字引用，但不保留旧 helper 的工作集或几何作为当前宽度的可查询结果。

全局滚动范围和随机窗口的原点在未完全测量时是估计，局部命中、字形、caret 和
选区使用同一组实测度量。复杂双向文本、特别长的 grapheme 及非均匀 NoWrap 全局
坐标仍有适用边界，不能把有限回归覆盖写成对任意完整段落绝对等价的承诺。详见
[GOUI 有界窗口设计](../../goui/doc/DesignIncrementalTextLayout.md#17-超长单逻辑行的有界原生窗口2026-10-24)。

CurrentLine、ruler 等装饰先与视口求交再提交 Painter，避免软件绘图先构造数千万
DIP 的路径。仅设置 clip 不能替代这个几何边界。新手工程序
`tests/window/editor/paragraph` 同时验证 TextView 和 SourceView：只读实际文件，
记录加载、真实输入、窗口分配、事件循环间隔及目标原生窗口实际光栅化就绪时间。
日志和截图保留在仓库外，验收记录见 [实施记录](PlanIncrementalTextLayout.md)。

这批代码使用的 GOUI ParagraphLayout 与 Projection.Slice 已随 v0.4.0 发布。
go.mod 直接依赖该版本，独立构建不需要本地 go.work；发布验证必须关闭工作区。

语义快照只读取当前宽度缓存；分页尚未就绪、Geometry 没有显示行时，
不调用命中计算，继续按既有 64 KiB 上限读取文本。快照不能为补齐度量触发原生排版。

### 16.1 水平长行的坐标与显示行（2026-10-24）

ParagraphLayout 返回 ParagraphGeometry：普通值 Geometry 保留段落 byte 坐标，
像素坐标相对配对的 float64 原点。SourceView 保存当前视区快照的原点，绘制选区、
搜索、空白标记和字形使用同一个转换；GeometryAt／CachedGeometryAt 返回的 caret
快照则使用它自己的原点。输入先从控件坐标转到局部快照，避免在巨大 float32
滚动值上加鼠标位置。快照、右键菜单和 IME caret 同步采用这个规则。

NoWrap 的相邻缓存窗口组成一条显示行，不将缓存边界当作软换行。Home／End
面向整条逻辑行，Smart Home／End 的前后空白按需读取；既有短段落行为不变。
已测水平窗口用实际宽度衔接，未测全局位置继续允许估计。源码语言、选择范围与
文本历史的 byte offset 不因窗口或基准变化而修改。

这批适配使用已随 GOUI v0.4.0 发布的段落 helper 契约，不修改 typography 或全仓几何
类型。ScrollView 现有 float32 全局偏移仍有小增量量化边界，局部选区修复不代表
该边界已经消失。具体来源与验证见 [实施记录](PlanIncrementalTextLayout.md)。


### 16.2 超大坐标的光标显露（2026-10-24）

光标可见性使用视口局部矩形判断，不先加回全局 float32 偏移。完成请求仍检查
真实宿主偏移和排版状态。发送到 ScrollView 时，以 float64 计算目标上下左右边，
起点向下转换为可表示 float32，宽高保留从该起点到真实远端的残差并向上转换，
使请求保守包住光标及原有 padding/固定侧栏需求。不得先将全局起点和宽度相加后
再提升精度，也不添加固定几个字符的补偿宽度。

ContentSize 的正文范围与原有边距同样高精度相加后向上转换。GOUI ScrollView
对目标末端、范围减视口使用高精度运算，再向保证可见的方向取可表示偏移。
公共 Rectangle、Scrollable、ScrollIntoViewRequester 及 typography 契约不变。
这修复了远处字符虽有准确局部几何，却因显露或范围舍入被裁掉的问题；float32
滚动步进本身仍可能较粗，不宣称全局位置具有逐 DIP 分辨率。

回归包括确定的 10-DIP 字符长行、固定侧栏开关和不同视口宽度；原文件窗口验证
通过正常 Window.DispatchEvent 派发 End/Left/Right，检查字节位置与真实光标像素，
并最大化/恢复原生窗口。目标度量可按既有事件循环延迟准备，这项修复不改变
排版准备期间的导航调度策略。


### 16.3 目标度量未就绪时的编辑顺序（2026-10-24）

End／文档末尾可以立即确定模型 byte 位置，但远处的 ParagraphLayout.GeometryAt
可能返回 nil，表示其上下文还需要后续事件循环。此时不能拿当前视口的 Geometry
计算 Left、删除或插入边界，否则会跳回前面的缓存窗口，后续输入也会修改错误位置。

SourceView 在正常按键／IME 分发后保留私有输入批次：

- 无需字形的文档首尾、NoWrap Home/End、全选及历史可直接执行。需要字形边界的
  导航、选区、编辑、复制与补全，先准备当前 caret／anchor 的目标度量；已有批次
  时，后续按键、提交文本和预编辑按到达顺序跟随，不抢先使用旧选区。
- 度量准备复用 ParagraphLayout.GeometryAt 与既有帧队列，在 layoutStep 后处理。
  每次最多执行 8 个操作，共用每视图 2 ms／全帧 4 ms 的软预算；单次原生调用不能
  被硬中断，预算不承诺严格的最长回调时间。不扫描或同步排版整条逻辑行。
- 若显式选区曾在未测量时只能按 rune 校正，执行编辑前再以目标实测 cluster
  校正 caret／anchor，组合字符不因延迟布局被拆开。普通短段落保持原来的即时路径。
- 只保留操作参数与调用闭包，不保留 EventContext 或原生 KeyEvent.Handled 指针。
  后者只在本次分发中响应；快照与 change 信号始终反映已实际应用的模型状态。
- 批次属于当前文档、修订、选区代次、挂载、语言、快捷键代次与只读状态；每次操作
  前后验证。自身的一次修改可以推进批次，外部修改或回调替换上下文则取消余项。
  有效的异步粘贴回复可推进所属批次；失效回复继续遵循既有取消契约，不能在后来
  的选区补写旧文本。后续输入不会因为本批合法的换行、Tab 或粘贴而被当作外部修改。
- Escape、失焦、原生窗口失焦、卸载及错误立即释放待处理项；禁用、隐藏或其他
  上下文变化在继续处理前取消。显式 SetSelection、ReplaceSelection、Undo／Redo、
  SelectLine 表达调用方的新操作，取消旧输入。Find／Replace／GoTo 立即切换焦点，
  同时取消旧批次，避免用户在查询框的输入滞留在正文后面。

批次由视图持有，空间随尚未执行的输入增长；每个已执行闭包立即释放，取消或销毁
释放整个批次。它不保存原生资源、不跨线程，也不引入公开调度接口或另一套输入协议。
公共编程式修改仍按现有同步契约运行；本节描述正常 GUI 输入的延迟准备策略。

参考与取舍：

- [GTK 4.20.2 gtktextview.c](https://github.com/GNOME/gtk/blob/4.20.2/gtk/gtktextview.c#L4741)
  的源码用 idle 分批 validate；这支持继续复用事件循环准备度量，但没有证明 GTK
  采用本节的输入批次。SourceView 的批次是对当前 GeometryAt 可暂不可用契约的适配。
- [VS Code 1.105.0 CursorMoveCommands](https://github.com/microsoft/vscode/blob/1.105.0/src/vs/editor/common/cursor/cursorMoveCommands.ts#L51)
  在行首移动中区分 model／view state；本项目同样区分逻辑文档端点与实测显示位置，
  不引入其光标对象体系，也不以 UTF-16 位置替换既有 UTF-8 byte 坐标。
- [Scintilla 2026-10-01 文档的位置说明](https://www.scintilla.org/ScintillaDoc.html#SCI_POSITIONRELATIVE)
  区分文档 byte 位置、字符计数和显示坐标。该文档不承诺 GOUI 原生 shaping 的
  cluster 停靠行为；因此不直接用 byte ±1 或 rune ±1 替代已有实测导航。

验证包括目标度量分步准备、导航紧跟输入、组合字符、预编辑、选区替换、历史、
Tab／换行、异步粘贴及上下文取消；实际原文件的窗口输入另见
[编辑测试约定](Testing.md)。不把有限文本样本等同于任意复杂段落的
完整 Unicode 等价保证。


### 16.4 拖选的滚动目标（2026-10-24）

鼠标越出视口只表达拖选方向，不能直接把鼠标坐标作为水平滚动目标：其他行的
宽度可能撑大全文范围，但当前短行已经没有更多文字可选。命中与目标 caret 矩形
从同一段落 Geometry／局部原点取得，水平滚动仅在不换行、正文拖选、鼠标横向
越界，且该命中停靠点在同方向不可见时触发。短行末尾已可见则停止向右滚动；
当前短行被已有横向偏移藏在左边时，仍可向左滚回。手动滚动条不受此策略限制。

垂直拖选继续按鼠标越界位置推进，两轴分别决定。未改变的轴发送现有偏移和零
范围，避免在巨大 float32 全局坐标上重新相加整个视口导致另一轴移动。改变的轴
复用保守显露边界。滚动信号回调可能换文档、选区或销毁视图，继续应用命中结果
前再次校验 operationState；未取得实测命中时不把估计位置写入拖选结果。

[VS Code 1.105.0 dragScrolling.ts](https://github.com/microsoft/vscode/blob/1.105.0/src/vs/editor/browser/controller/dragScrolling.ts#L184)
中的 LeftRightDragScrollingOperation 先直接 deltaScrollNow，再更新选择；其鼠标
越界滚动并不承诺本节的短行停止规则。此处按已确认的 SourceView 操作要求选择
以可选择文本为边界，复用原有 ScrollView 请求与帧调度，不照搬该滚动策略，
也不增加虚拟空白列或修改全文滚动范围。


### 16.5 行尾显露结束与手动横向滚动（2026-11-09）

GOUI v0.7.0 的 Geometry.Caret 在末尾停靠点返回 1 DIP 宽矩形；不折行内容范围将该宽度
与正文、固定侧栏、地图和两侧 padding 一并相加，并保持原有 float64／向外转换。
这样行尾目标与滚动范围使用一致的几何边界，折行模式仍使用视口宽度。

显露请求的完成条件检查实际 caret 矩形完整可见，padding 仍用于计算首选滚动目标。
宿主把滚动偏移限制在整 DIP，小数视口／文字宽度可能使不足 1 DIP 的期望边距不可到达；
不能为此保留逻辑显露请求并在后续手动拖动时再次拉回旧光标位置。
仍须收到宿主当前 LayoutVisible 偏移并确认覆盖区域已测量，不使用 Arrange 的临时偏移
提前结束，也不把未知几何或尚不可见的 caret 视为成功。请求结束后正常捕获视口锚点。

本次修正维护现有 第 4 节 的显露／滚动所有权，不增加独立滚动器，
不改变 GOUI ScrollView 的范围钳制、滑块输入或段落分页契约。
精确旧版失败、实际滑块拖动及运行限制见 [水平滚动验收](PlanHorizontalScroll.md)。
