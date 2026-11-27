# SourceView 测试与首版验收

> 状态：测试组织与验收规格。实际运行的命令、结果及缺口见 [实现记录](Plan.md)，不从本矩阵推定所有场景均已通过。
> 测试分类遵循 [AGENTS.md](../AGENTS.md)，具体切片见 [Plan](Plan.md)。

GOUI 接入专项：`go run ./tests/window/editor/goui_integration [-basic|-dark]`，
当前开发检出使用正式 GOUI v0.8.2。验证发布依赖时用 `GOWORK=off` 运行，见 [v0.8.2 回归记录](PlanGOUIV082.md)。
检查类型化输入、焦点策略、共享普通 Popover Root 复用、旧目标/客户端隔离、Closed 重入抢占取消、
查找/跳转子树与浮层内补全/菜单的宿主隔离；自动断言成功后退出。
聚焦只读切换的 F4–F7 原生输入检查见 `tests/window/editor`，不用 CommitText 替代该组原生绑定验收。
`tests/window/editor -auto` 在有上限的等待中确认滚动和编辑后的排版就绪，再核对精确文本锚点；
包内回归另行覆盖冷滚动后立即编辑，确保新几何未就绪时不恢复前一视口。
已发布 v0.6.0 使用 GOUI v0.8.0 的结果见[历史升级记录](PlanGOUIV080.md)。
其模拟输入不替代真实 Alt/Option、IME 或 Windows/macOS 原生验收。
GOUI v0.8.0 下的三端冻结源码、49 组窗口及两端原生输入结果见[本轮发布准备](PlanReleaseV060Ready.md)；
记录区分 Windows RDP、macOS 系统 CGEvent 和 VNC Alt 映射，未将系统注入写成物理键测试。

## 1. 测试落位与执行

- 语言扫描、行索引、失效传播、编辑计划、搜索及不可变配色放所属包 `*_test.go`。
- 不依赖桌面的真实 typography/离屏验证可放包内，仍遵守原生库、平台及线程亲和。
- 真实窗口、事件循环、系统剪贴板和 IME 验证放 `tests/window/<领域>/<主题>/`，
  为显式启动的 main 程序，不通过普通 go test 自动打开。
- 固定原文/期望放 `testdata/`；性能文本按种子生成，不提交数十 MiB 的重复样本。
- 预期包含 token byte 范围、分类、必要的行末模式、选区、修订与原生资源释放次数；
  不能只截图或比较两条共享同一错误算法的结果。

基础命令：

```bash
go test ./...
go test -race ./internal/... ./language/... ./scheme/...
GOWORK=off go test ./...
```

后续按实际包路径补充 bench/fuzz 与目标平台编译；GOWORK=off 的结果必须使用可解析的
GOUI 依赖版本，不以本地工作区成功代替。纯文档阶段以上命令不适用。

### 根包测试的职责与共享辅助设施

根包测试保留 `package sourceview`，直接验证已有私有状态，不为测试新增导出接口。
按实际职责归并用例，测试函数名和原有断言保持稳定：

| 文件 | 覆盖范围 |
| --- | --- |
| `sourceview_test.go` | 文档与视图隔离、通知重入、配置、换行识别及分块导出 |
| `commands_test.go` | 编辑命令、历史、自定义编辑规则、剪贴板与异步取消 |
| `input_test.go` | 指针与导航计算、预编辑生命周期、平台快捷键匹配及菜单命令 |
| `menu_test.go` | 菜单快捷键关联、配置原子性、视图隔离、解绑与旧激活释放 |
| `search_test.go` | 原始匹配与 cluster 选区、搜索范围、替换及高亮显隐 |
| `controls_test.go` | FindBar/GoToBar 生命周期、定位、配色与多语言 |
| `layout_cache_test.go`、`layout_cache_native_test.go` | 最近宽度、编辑和历史复用、资源隔离、失效、着色与光栅结果 |
| `layout_colors_test.go` | token、语言与选区前景及着色重入 |
| `layout_native_test.go` | 原生长行、初始高度估计、度量快照、上下文边界及补全省略 |
| `layout_test.go` | 可见行映射、滚动定位、帧间调度、分析计时器与工作集保护 |
| `paint_test.go` | 装饰几何和叠加顺序、可视区裁剪、只读语义快照 |
| `completion_test.go`、`completion_list_test.go` | 补全会话、提供器与列表的行为、失效及资源契约 |
| `folding_test.go`、`assistance_test.go` | 折叠与范围映射；缩进、配对、标签及标记语言联动 |
| `styles_test.go` | 主题注册、样式作用域及变化通知 |

共享辅助设施集中在 `test_helpers_test.go`，包含纯文档观察器 `observe`、输入法复位替身、
确定性排版、JSON 着色样本、通用绘制记录器及原生调用计数、度量副本和光栅范围辅助。
这些夹具不自动建立桌面会话，不通过全局可变对象共享视图或原生资源，
模拟排版和绘制记录也不能代替真实后端验证。

`native_helpers_{linux,windows,darwin}_test.go` 仅保留各平台 Context 工厂，
借文件名参与平台选择；不能为减少文件而引入跨平台运行时分支或混合原生依赖。
各原生用例仍负责实际执行 goroutine 的锁线程和资源销毁。

只在某一领域使用的夹具、故障注入和断言辅助函数留在该领域，
不为每个辅助类型或回归场景新增文件，也不建立额外测试框架。

`layout_experiment_test.go` 集中维护尚未接入控件的有界分段测量与上下文实验。
这些用例继续参与默认 `go test`，保留成功样本、明确反例及基准，
不能据此推断 SourceView 已启用该优化，或有限上下文可替代任意完整 Unicode 段落。
实验范围与当前局限见 [长段落实施记录](PlanIncrementalTextLayout.md)。

内部包同样按领域归并：`internal/editor/editor_test.go` 验证编辑计划、行和移动，
`search_test.go` 验证字面量、计数和正则；`internal/highlight/engine_test.go` 验证引擎、
行元数据和上下文，`scanner_test.go` 保留扫描适配器及各语言回归样本。
`language/language_test.go` 集中内置语言、Markdown 与折叠规则；
`language/definition_test.go` 保持 `package language_test`，继续从外部验证公开契约。

补全列表的缓存、布局、颜色、省略及原生资源测试位于 `internal/controls`，
以独立会话替身验证呈现契约；根包继续验证真实 SourceView 的会话、编辑、
主题变化和失效行为。折叠校验与可见行随机枚举位于 `internal/folding`。
不为跨包白盒测试给公开 SourceView 增加访问器。

窗口验证保留现有入口路径；`tests/window/editor` 是基础集成程序，
各子目录是专题场景，`tests/window/experience` 是跨功能交互验证。
`go test ./...` 编译这些入口但不会执行其窗口场景，窗口验收必须单独启动并记录。

`tests/window/editor/binding` 专门验证声明式选区属性更新：父 ComposeView 和
WidgetView.Update 计数保持不变、无关属性不重放、正常方向键回写、修饰方法覆盖顺序、
来源切换和带有效绑定的卸载／重挂载。文档状态在构建外创建，退出时检查无残留订阅。
该程序不借助 DevServer，也不把声明式卸载等同于控件最终销毁。

## 2. 必需的独立断言

| 领域 | 核心断言 |
| --- | --- |
| 行元数据 | 行数、每行长度、LF、byte->line 与简单字符串参考一致；稳定 LineID 只在确实未修改后缀保留 |
| token | 范围合法、rune 边界、有序、不重叠；片段拼接与手写小样本预期一致 |
| 增量 | 局部结果等于全量重算，但还需手写语言样本作为独立语义预期；证明已收敛后不会扫到 EOF |
| 历史 | 一个代码命令一次撤销；文本、修订、通知数量及前后双向选区准确 |
| 重入 | N 的通知不会用 N+1 文本布局；回调换文档/卸载不应用旧选区或旧分析 |
| 资源 | 原生 layout 创建/销毁匹配；卸载后 Model/Root/Timer 无视图回调，重挂载可恢复 |
| 搜索 | 全局 byte 范围、跨块/跨行、方向环绕、simple folding、WholeWord 和替换批次准确 |
| 快照 | VisibleText 恰好等于 VisibleRange 的模型切片，长度上限和 UTF-8 边界正确，preedit 独立；只读取当前宽度的缓存，几何未就绪时不命中或触发测量 |

随机编辑测试使用固定 seed 和小规模朴素字符串参考，保存最小复现输入。
例如随机插入删除 LF、多字节字符、引号和注释标记后，检查行索引及分析状态。
正确性覆盖后再用 Go fuzz 发现边界，不以 fuzz 替代固定回归。

## 3. 三种语言样本

| JSON | XML | HTML |
| --- | --- | --- |
| 所有值类型、空结构、嵌套与属性名分行 | Unicode 名称、命名空间样式名称、双/单引号属性跨行 | 大小写标签、布尔属性、未引号值、跨行属性 |
| 转义引号、反斜杠、Unicode escape 的片段边界 | Entity、数字引用、Comment、CDATA、PI 与 Doctype | Entity、注释/DOCTYPE、style/title/textarea/plaintext |
| 01、1e+、非法转义、未闭合字符串后恢复 | 引号中的 > 与内部子集中的 ]/>，未闭合状态恢复 | script data / escaped / double-escaped 的结束边界 |
| JSONC 不偷偷当标准 JSON；深嵌套预算降级 | 不加载实体、不要求文档完整或 DTD 可用 | </scriptx> 不终结；JS 字符串不改写外层 HTML 规则 |

每种语言至少包含：
全文装载、逐字键入、选区替换、跨行删除、粘贴、Undo/Redo、语言切换，
以及分隔符恰跨 16 KiB 工作片段的情况。
在较后位置另造独立 dirty 区间，确认前段收敛不会跳过它。

先直接断言内置 Kind 和行末模式，再验证 Scheme 映射。
不使用平台像素差异来解释错误 token，也不为“高亮看起来正常”省略 byte 断言。

## 4. 纯逻辑编辑场景

- 正反选区、多行末端恰在下一行首、空末行，缩进/反缩进的一次提交和撤销。
- 粘贴和 IME 提交是独立历史项；普通打字可合并，导航、换源和批次会断开。
- G1 的校验失败完全无副作用，Change.Edits 顺序能从旧文还原新文。
- 外部编辑按粘性策略映射其他视图；Undo/Redo 仅恢复发起操作视图的历史选区。
- 查询跨读取片段及 LF，替换文本包含原查询不循环；超操作预算在提交前拒绝。
- 查询只匹配 Cluster 的部分 rune 时，视觉扩展不扩大 ReplaceCurrent 的源修改范围。
- 只读下所有修改入口不改内容/历史；外部 Model 编辑仍正常更新展示。
- 剪贴板同步回调、迟到回调、失败、空文本和无文本分别断言；Cut 写失败不删除。
- 销毁/换文档/禁用/只读与新的 pending request 都能阻止旧粘贴。

## 5. 原生排版与窗口主题

按需创建下列独立主题程序，每个入口附环境、步骤与逐项预期：

| 主题 | 必须观察和可计算的结果 |
| --- | --- |
| editing | 鼠标拖选、键盘 Cluster 导航、双向文本、剪切复制粘贴、Undo/Redo 与只读 |
| ime | CJK、组合字符/emoji 的预编辑、提交、取消、候选框随滚动/缩放移动 |
| gutter | 横向滚动时行号固定，9->10、99->100 宽度变化，折行续行无重复号 |
| reveal | caret 不落在行号后；软折行/行高更新后定位；视口锚点与主动导航不互相拉扯 |
| theme | 亮暗与非焦点选区、当前行/搜索/选区叠加、token 消失后无旧色 |
| typography | G2 的重复站点、字体/fallback、RTL、折行、DIP 与真实 DPI |
| lifecycle | 同 Model 多视图、窗口间重新挂载、关闭/重建时无旧帧与原生资源残留 |
| languages | 三种语言边编辑边着色，不完整输入可继续编辑；冷定位未知区域先 Plain 再正确恢复 |

人工输入与 AI Computer Use 均走真实桌面输入。模拟逻辑输入仍需正常 DispatchEvent 路径。
剪贴板修改由测试页面上的明确操作触发，程序注释写明副作用。
不以 DevServer 代替既定真实窗口验收。

平台矩阵以 GOUI 实际支持后端为准，分别记录 Linux、Windows、macOS 的系统、
后端、字体和 DPI。应用内 1x/2x 缩放不能冒充真实混合 DPI。
首轮至少验证一个原生桌面与另两目标编译，发布前补齐三端关键输入/Tab/剪贴板；
未运行部分一直标未验收。

## 6. 规模与初始性能目标

以下是开发目标及测试 profile，不是已经实现的性能或对所有硬件的保证。
先在固定环境建立基线，再按同一资源、后端和测量范围作前后对照。
当前阶段按用户要求优先验证中大文件功能，以下延迟/资源目标保留为后续专项，
不作为本轮功能通过阈值。当前样本、操作、问题修正和回归结果见 [中大文件验证](PlanLargeFiles.md)。

| profile | 规模 | 关注点 |
| --- | --- | --- |
| 正常 | 1 MiB、约 10,000 行，单行通常 40..200 byte | 输入、滚动、初次可交互、高亮收敛 |
| 较大 | 10 MiB、约 100,000 行，单行不超过 16 KiB | 索引、局部失效、缓存上限与尾部冷定位 |
| 超长行 | 16 KiB、64 KiB、1 MiB 单行，含 Tab/Unicode | 单次 native shaping、caret/命中正确性、峰值内存 |
| 压力 | 100,000 次命中、深嵌套、密集 token、大选区 | 操作预算、取消/降级、不复制无关全文、不泄漏 |

固定参考环境上的初始目标：

- 常规单字符命令的模型修改、索引失效及命令返回 P95 目标不超过 2 ms，
  排版与实际帧另测，不能只报快的部分。
- GUI 高亮单文档驱动约 2 ms、同 Root 总预算 4 ms、片段 16 KiB，测量实际最大超额；
  预算不覆盖不可中断的原生 shaping 或单次模型提交。
- 正常 profile 事件分发到对应绘制完成的 P95 目标不超过 33 ms；
  这是应用侧帧指标，不能当屏幕合成的 end-to-end 延迟。
- 普通不改变后续语法状态的局部编辑，应只重扫受影响行/片段和必要收敛行；
  非首行小编辑不能在每次键入自动读取全文。
- 用引用数/缓存计数证明只缓存可见工作集，不为整份文件创建 native layouts。
- 反复挂载/卸载和语言/主题切换后，句柄数量与缓存占用稳定，不随次数线性增长。

记录首屏文本可见、首次可输入、全量分析完成为三个时间点，冷启动不能只测最后一个。
超长行的正确性要求不变，延迟不套用常规 33 ms 目标；保留实测与限制。
目标未达时定位模型、分析、排版、栅格或宿主调度，再调整设计，
不得通过跳过输入、截断行或临时放宽断言掩盖。

## 7. 验收记录

每个切片记录代码版本/GOUI 版本、命令、环境、通过/失败/跳过/未执行、
回归覆盖与缺口。跨编译、离屏、原生桌面分开列。
完成记录放 Plan，专题只维护契约和仍有效的限制。

## 8. 编辑体验窗口

运行 `go run ./tests/window/experience`，环境与复位规则见入口注释。
程序逐帧检查双击/三击、字符后半部命中、显式局部选区前景、右键保留、菜单键盘和鼠标执行，
以及 JSON/HTML 候选的键盘/鼠标确认、自动触发、只读/卸载取消、提供者重入、
配对插入/跳过/包裹/删除/换行缩进及单次撤销。提前关窗按未完成退出，不能计为通过。

原生字体的字符区域由实际 MeasureMetrics 建立，局部选区位图与同后端独立排版比较。
Rasterize(1, region, nil) 返回调用方拥有的预乘 RGBA；比较相同显式区域的尺寸、stride
和全部像素，允许误差为 0。显式复用 buf 时先保存仍需比较的旧结果；
不使用跨平台字体金图。这验证文字前景范围，不代替合成后的桌面截图或背景视觉检查。
菜单新开后的行实现等到下一帧再断言；输入只用 Window/Popover.DispatchEvent 和 CommitText，
不通过私有状态或菜单 Action 回调执行模拟操作。普通测试不碰系统剪贴板。

单元回归覆盖词拖选方向、词尾命中、菜单权限/历史、配对及标记映射、字符串/注释状态、
补全替换词后缀、Unicode 文档词、候选去重与窗口边界、关闭回调切文档时不提交旧范围。
具体平台结果和发布限制见 [编辑体验验收](PlanEditorExperience.md)。

## 9. 括号提示视觉

`go run ./tests/window/editor/brackets [-dark] [-case CASE] [-auto]` 提供可复现的亮暗主题、
相邻/嵌套/跨行/折行、搜索和抑制场景。核对真实截图中的淡底、1 DIP 内缩细框及语法文字色，
READY 只确认原生窗口/焦点/布局已就绪；不能用它代替视觉和像素验证。
与单元的边界、叠加、透明及资源复用断言共同验收，平台结果见 [括号视觉验收](PlanBracketAppearance.md)。

## 10. 补全列表视觉

`go run ./tests/window/editor/completion -case navigation -auto` 经正常窗口输入验证
词内左右移动不关闭／重建弹窗，前缀缩短时恢复候选和选中项，越界或扩选关闭，
确认替换完整词并保持一次撤销；同时验证嵌入语言、Provider 顺序与过滤所有权、
pending 禁止提交、迟到结果、首次请求未显示时导航、错误报告及选区回调换文档。
此用例断言交互与语义，不代替下述列表像素、真实 IME 或系统快捷键验证。

`go run ./tests/window/editor/completion [-dark] [-case CASE] [-auto]` 提供 JSON/HTML/XML、
长名称/说明、Unicode、滚动、折行及屏幕边缘场景。核对名称/说明基线与间距、
普通/选中前缀颜色、独立背景与 1 DIP 边框、省略号、滚动提示及工作区内可见性。
`-auto` 经正常事件分发断言宽度稳定、键盘/悬停/滚轮、边缘留白不提交、指针确认及一次撤销；
READY 不代表像素验收。像素采样及平台结果见 [补全视觉验收](PlanCompletionAppearance.md)。

单元验证精确列几何、裁剪、主题与匹配范围、状态重绘不重复排版/着色、有界资源与取消/失败回滚，
并验证小工作区仅发布完整行。原生 typography 测试在实际后端对组合字符、中文、emoji 与 RTL
验证省略后的文本、宽度与基线；不把这些包测试当作远端窗口视觉验收。

## 11. 逻辑行编辑

`go run ./tests/window/editor/lines` 自动运行双视图的行编辑场景并退出，提前关闭按失败处理。
检查上下移动/复制、删除整行、EOF/空行/反向选区、共享视图位置、连续输入与命令的撤销隔离，
以及键盘和指针菜单执行、只读/边界按键消费、补全取消、宿主销毁后的修改限制。
模拟输入经正常 Window/Popover.DispatchEvent 和 Window.CommitText，不直接调用菜单动作。
销毁后额外调用公共编辑方法核验生命周期限制，这些是 API 断言，不模拟输入。

纯逻辑测试包含明确的原文/期望与固定 seed 的整行字符串切片参考，验证 UTF-8、换行、
前后选区、一次修订和一次撤销；预算错误不得修改文档。平台结果与缺口见 [行编辑验收](PlanLineEditing.md)。

## 12. 编辑快捷键与内置查找栏

`go run ./tests/window/editor/shortcuts` 自动检查插入行、缩进、整行扩选、词操作、括号及搜索导航，
并验证 Unicode、撤销、共享视图、只读消费和未绑定组合键的传播。解除绑定的编辑器不得拦截应用的查找入口。

`go run ./tests/window/editor/find` 在真实声明式树中检查查找栏开关、查询种子、选项、计数、
替换/撤销、焦点，以及重建、多视图隔离、移除和重挂载、取消绑定、未完成计数失效、外部回调与宿主销毁。
两者的输入均经正常 Window.DispatchEvent / CommitText；源码入口说明启动环境和逐项预期。
固定文本及分块计数与独立 strings.Count 比较；重叠匹配采用明确的原文范围预期。
已执行命令、后端/缩放和未验收项见 [本轮记录](PlanFindBar.md)。


## 13. 查找浮层外观与隔离

```bash
XMODIFIERS=@im=none GOUI_PLAT_PAINTER=software go run ./tests/window/editor/find_appearance
```

程序在真实窗口中并列放置亮/暗编辑器，检查浮层开关不改变正文分配、紧凑尺寸、控件边界、
选中语义、独立配色、替换展开、焦点及正常命中。通过 Window.DispatchEvent 的 SizeEvent
模拟较窄/恢复的逻辑分配，验证隐藏与恢复次要项、Enter 查找和 Escape 关闭；这部分不声称完成
原生窗口管理器的 resize 验收。`-inspect` 在自动检查后保留窗口供实际拖动、悬停与键盘检查，
完成后正常关闭。`-capture-dir /tmp/<已有目录>` 输出 RenderWidget PNG，不写源码目录。

像素断言只采样远离文字/描边/圆角抗锯齿的实色表面，image.At 经 NRGBAModel 转换为
非预乘 sRGB NRGBA，使用内建配色独立常量逐通道精确断言；不比较字体金图。
实际桌面截图另行对照，窗口启动、离屏断言和桌面目视检查分别记录。
本轮后端、缩放、旧版复现及平台缺口见 [浮层验收](PlanFindBarAppearance.md)。

## 代码选区与语法色

运行 `go run ./tests/window/editor/selection`，可用 `-capture-dir` 写入仓库外现有目录。
程序的固定文本和独立 token 预期在 `tests/window/editor/selection/testdata/syntax.json`，
不从扫描器生成。对 Basic、Modern 亮/暗分别验证 JSON/XML/HTML：
默认全选、移动、反向选择、失焦/恢复保留语法且不重着色；显式统一前景、取消、失焦与
菜单活动正确恢复。原生布局身份与创建数不变，窗口销毁后文档布局计数归零。

前景以逐 byte 颜色和独立构造的同后端原生位图双重断言，不使用字体金图。
背景在选区内的尾部空格采样，排除 glyph AA、caret、边框；比较当前行/搜索背景与
选区的预乘 source-over，sRGB 不透明输出允许 1 byte 量化误差。
输入只经正常 Window.DispatchEvent；未验证真实 IME 或桌面合成器。
现有 editor、experience 程序保留显式统一前景的原断言，不以新默认行为删除这些覆盖。
本轮环境、命令、结果与未验证项见 [代码选区验收](PlanSelection.md)。

## 菜单和查找栏界面语言

`go run ./tests/window/editor/menus [-basic] [-dark] [-capture-dir DIR]` 验证
GOUI Command/Menu/Shortcut 的集成：标题与提示分列、实际文本框右边界一致、
打开期间重绑/解绑及错误配置保留、只读/选区状态、语言变化、菜单点击和撤销、
卸载重挂及文档替换。输入经 Window/Popover.DispatchEvent，临时捕获只作观察；
具体环境和结果见 [菜单接入验收](PlanMenuCommands.md)。

运行 `go run ./tests/window/editor/localization`，可指定 `-capture-dir` 为仓库外现有目录。
对简中、英、日、韩、德、法、俄、阿拉伯八语言，使用独立 testdata 核对展开菜单全部文案、
查询/替换名称、提示和计数，并验证活动项/动作、可用状态、焦点、选区、历史及查询保留。
长菜单标签与原生测量比较，另验证查找栏缩窄/恢复、主题替换及卸载/重挂/销毁。
初始状态、输入路径、副作用与退出规则见入口注释；具体结果见 [多语言验收](PlanLocalization.md)。

## 中大文件功能

运行 `go run ./tests/window/editor/largefiles -language json -mib 10`，语言还可选 xml/html，
本轮常规规模为 10/50 MiB，另以 1 MiB 对照和 100 MiB JSON 探测。
原始文件运行时生成到仓库外并删除；文字、行数、首/中/尾高亮、导航、编辑、查找替换、历史、
只读、共享视图、重新挂载及折行/主题锚点都有明确断言。
可见性失败单独记录并继续检查独立内容状态，最终仍以非零退出；不能只读取 COMPLETE 日志计为通过。
样本来源、观察边界与操作见入口及 testdata/README；实际结果见 [中大文件验证](PlanLargeFiles.md)。


## 空白字符显示

`tests/window/editor/assistance` 同时验证普通编辑辅助与空白标记：

```sh
XMODIFIERS=@im=none GOUI_PLAT_PAINTER=software GOUI_PLAT_SCALE=1 go run ./tests/window/editor/assistance -basic
XMODIFIERS=@im=none GOUI_PLAT_PAINTER=software GOUI_PLAT_SCALE=1.5 go run ./tests/window/editor/assistance
XMODIFIERS=@im=none GOUI_PLAT_PAINTER=software GOUI_PLAT_SCALE=2 go run ./tests/window/editor/assistance -dark
```

需要桌面及窗口管理器；在独立显示运行，程序自动关闭，提前关闭失败。
正常 Window.DispatchEvent 选择全部文本，对比同一次捕获条件下 None、All、Boundary、
Selection 的实际像素，并检查特殊空格单元、CRLF/EOF、输出及撤销不受显示选项影响。
排除闪烁光标区域，不使用跨平台字体金图；记录实际捕获比例、后端与主题。
逻辑包测试另外覆盖 Trailing、半开选区、长行索引预算/视口过滤、软换行、IME 映射和分片边界。
物理输入法和混合 DPI 仍需单独验收，截图观察不替代这些断言。

## 特殊字符显示

运行 `XMODIFIERS=@im=none GOUI_PLAT_PAINTER=software go run ./tests/window/editor/special_characters`，
用 `-basic` / `-dark` 与 `GOUI_PLAT_SCALE=1/1.5` 检查主题和缩放。
需要独立桌面；正常事件点击开关、悬停和 Delete/Undo，成功自动退出，提前关闭失败。
独立原生 A+ZWSP+B 的 cluster 度量确定标记位置，再断言新增红色像素、另一视图不变、关闭逐像素恢复、
码点 tooltip、正文/修订/保存身份不变及删除/撤销重建。采样和颜色判据见程序入口注释。
包内另验原生 NUL 后缀、零宽合并、预算、分页滚动、长行收起/展开和预编辑隔离。
该项默认关闭，不将普通非 ASCII 文本当异常；契约见 [特殊字符设计](DesignSpecialCharacters.md)，
实际环境、结果及未执行平台见 [本轮验收](PlanEditorFollowups.md#第三批验收)。


## 全编辑功能回归

按现有功能分别执行 `tests/window/editor`、`experience` 与 editor 的专题程序，
不能以 `go test ./...` 只编译窗口入口代替桌面操作验收。已执行的后端、缩放、
主题、语言组合与未覆盖项见 [编辑回归记录](PlanEditingRegression.md)。

超长行新增自动场景：

```bash
go run ./tests/window/editor/paragraph -file /outside/repo/long.json -verify-end -nowrap
go run ./tests/window/editor/paragraph -file /outside/repo/long.json -verify-input -nowrap
go run ./tests/window/editor/paragraph -file /outside/repo/long.json -verify-input
```

`-verify-input` 从冷的文档末尾立即派发 Left／CommitText，随后验证替换、双向删除、
换行、只读、撤销重做，并在退出前精确比较全文。可加 `-clipboard` 验证系统剪切／
粘贴；它覆盖测试显示的剪贴板，只能在独立桌面启用。输入文件只读，不保存回原路径。
`-verify-end` 另检查正常／最大化／恢复窗口的光标像素，二者不能同时使用。

语法和选区颜色更新包含按帧推进的工作。基础 editor 程序的 20 轮配色检查保持原有
逐像素断言及原生资源复用断言，每轮允许两帧处理已请求的更新；不能在同一个 timer
回调连续修改 20 次后，要求中间每次原生位图已同步更新。


拖选补充场景：`paragraph -file /outside/repo/long.json -verify-pointer -nowrap`
从冷 End 的实际光标像素开始，按半 DIP 递减拖动至前一个停靠点，要求模型精确
选中最后一个 ASCII 字符，再反向拖回 EOF 并检查真实选区底色；没有先按 Left
准备末尾几何。`-width 640` 可改变初始窗口宽度。输入文件不写回，成功自动关闭。
`frame` 另持有鼠标跨多个帧验证“宽首行／短次行”向外拖选：短行横向偏移保持零，
长行仍增加偏移。对应的未复现项与结果另见编辑回归记录，不能把测试通过当作
已解释用户机器上的所有现象。


`paragraph -file /outside/repo/long.json -verify-forward -nowrap -width 800`
单独覆盖用户补充的顺序：冷 End 后先从左向右拖选尾部，每个事件循环只推进
一个带左键按住状态的 PointerMove。拖动之前不按 Left，也不先反向选中末字符；
逐步检查选区锚点、模型长度与水平偏移，结束时要求到达 EOF，且实际光标像素
仍在原来的末尾坐标。该用例通过仅表示这组环境未复现移动，不能作为缺陷已修复
的证据。输入文件不写回、不访问剪贴板，提前关闭或超时失败。


`editor/frame` 同时检查 GOUI TextView 和 SourceView 的长短行拖选，按当前字体的
实际内容高度定位 TextView 第二行，不假定两种控件行高相同。窗口探针输出实际
绘图资源类型及 PixelScale；明确指定 Software／OpenGL 时若发生回退则失败。
GOUI 的原文件冷 End 正向拖选另由其 `tests/window/gui/text_caret -file ... -width 800`
验证，通用修复保留在 GOUI，不从框架反向导入本扩展。

空白外观回归还需分别设置 `GOUI_PLAT_PAINTER=software` 和 `opengl`，并可用
`-code-size 9|12|18` 验证字体变化。`-capture-dir DIR` 可将 None/All/Selection
捕获写入仓库外现有目录。圆点同时核对实际 FillEllipse 的等半径、1/7 空格宽度和原生单元中心，
再用单元内完整像素排除相邻 Tab 的抗锯齿。直径至少 2 物理像素时要求二维覆盖；
更小的圆可呈 2×1 覆盖，仍要求正确绘制调用、有限像素范围与居中，4×1 扁条或矩形必须失败。
纯逻辑负向回归另拒绝无椭圆调用、错误半径/中心和不可见标记；不依赖平台字体金图。
程序不会声称 RenderWidget 等同桌面合成；实际后端需要单独记录，不能把请求 OpenGL
后的静默降级算作 OpenGL 通过。
