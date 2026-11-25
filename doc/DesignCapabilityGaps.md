# 编辑器能力差距与优先级

状态：2026-11-25 核对 GOUI 更新与当前检出；官方框架对照保留 2026-11-10 的文档证据。
本文维护当前差距、职责边界和推进顺序；提案不是已实现 API，也不授权继续实现。
[P0 设计](DesignP0Editing.md) 与各 Plan 保留历史范围和验收；不能从旧“首版”清单判断当前缺口。
多光标收尾、保存点、特殊字符表示已随 v0.6.0 发布；其余新增编辑能力继续暂缓。
实施和验收见 [后续三批](PlanEditorFollowups.md)、[发布记录](PlanReleaseV060Ready.md)。
本轮 GOUI 适配不自动恢复未授权的功能路线。

## 定位与已有基础

SourceView 是供应用嵌入的基础代码编辑器。优先完整、稳定的文本编辑与可接入能力，
不以穷尽编程语言语法、构建完整 AST/语义引擎或复制 IDE 工作台为目标。

当前已经具备：

- 单/多光标 Unicode 编辑、矩形选择、完整集合历史、行操作、子词导航与结构扩选、缩进和整理命令。
- 选区撤销、跳过匹配、单独移除光标/选区；同文档同修订的完整视图状态保存与恢复。
- 随 Undo/Redo 恢复的文档保存点与修改通知；默认关闭的特殊字符位置标记及安全码点说明。
- 多语言词法高亮、混合语言、常见结构/关键字/章节/记录/多行值折叠，独立外部折叠结果。
- 基于实际显示行数的长行折叠、统一 gutter 与结构单行预览；小于三个显示行不提供长行折叠入口。
- 查找替换、正则、跨行查询、选区范围、行标记、Minimap、外部前景高亮及补全刷新。
- 普通补全列表与默认关闭的宿主提供型单行/多行影子建议；Tab 整段接受、Esc 清除、单次撤销。
- Basic/Modern、亮暗主题和内置界面本地化；补全输入、水平滚动和全文替换的专项修正。
- 当前开发检出还包含调宽期间的完整画面保留；见[呈现验收](PlanResizePresentation.md)，不倒写为 v0.6.0 已发布能力。

折叠按当前已确认的通用规则维护实际样本问题，不再按语言名称扩展深层语法解析。
内联建议已随 v0.5.0 发布，不能继续把它整体列为未来功能。

## GOUI 接入与验证缺口（2026-11-25）

本轮核对已提交 GOUI `b2543994` 的公开契约与源码；依赖固定为可下载的
`v0.8.2-0.20261125020825-b2543994430b`。正式 v0.8.1 已包含部分前置修复，不等于包含
本次所有更新。下表区分源码事实、接入和待验证项，实际结果见[本轮记录](PlanGOUIUpdate20261125.md)。

| 项目 | GOUI 当前状态与证据 | SourceView 接入与剩余缺口 |
| --- | --- | --- |
| 依赖可解析 | SharedPopover / PopoverTarget 已包含于 v0.8.1，本轮伪版本也可从公开 Go 代理下载 | 已更新 go.mod/go.sum，不再依靠 go.work 补齐接口；不改写旧轮次失败或 v0.6.0 标签 |
| 聚焦只读切换 | `2615dbc9`：RefreshInputMethod 重查当前焦点的 IMContext，同一上下文不重置组合 | 接回配套分支的 SetReadOnly 刷新与原生键入检查；本轮 Linux 键入不替代 Windows/macOS 或真实 CJK 验收 |
| 新滚动意图被旧 Reveal 覆盖 | `8ce2a92b`：有效 SetScrollX/Y 表达新意图，同值或被钳制也取消旧 Reveal | 沿用 ScrollView 契约，不增加滚动偏移补偿；另修正 SourceView 冷滚动时仍保留旧视口锚点的失效漏洞，不将此漏洞归因于 GOUI |
| 分隔条抢占相邻滚动条 | `9abf5001`：扩展抓取区参与既有手势竞争，子控件拖动优先 | 不再列为 SourceView 指针缺口，不为宿主分栏建立重复手势系统 |
| 分数 clip、图片与曲线 | `2c71a8e4` 统一 Software 缩放采样；`865f4508` 修正小数裁剪；`74cf0eef` 对齐样式轮廓；`cde94623` / `0d78bcc1` 修正 Direct2D 曲线 | 测试 Painter 补齐 SnapRect，不改正文几何补偿后端；Direct2D 本轮未原生运行 |
| 嵌套浮层缓存 | `0e294d97`：Surface / Popover 各自拥有子呈现缓存 | 增加浮层内补全、菜单、旧目标和内容卸载/复用/窗口销毁回归；不写成 Popover 原生 IME 支持 |
| 菜单关闭后操作丢失 | `7038f37d` / `f6d74779`：先释放模态输入，保留所选动作并核对身份和可用性 | 保留 SourceView 会话校验和正常菜单事件路径；不直接调用 Action 代替输入回归 |
| 文件筛选 | `0a507e8a`：GUI 使用无点、无通配符的 Extensions，平台转换由 GUI 负责；`b2543994` 修正 Portal 关闭 | 宿主按新契约配置，不增加编辑内核 API；本轮未运行三端原生文件对话框 |
| 新宿主组合能力 | 已有勾选 Command、MenuBar/级联菜单、外部滚动条、ui.Target/CommandScope 与 NoKeepRunning | 供宿主按需组合，不是必须在 SourceView 封装或自动开启的编辑功能 |

编辑功能的剩余缺口见下方 P1/P2，不因 GOUI 增加通用控件或修正绘制而自动完成。
平台验收按每轮版本记录，不把旧版 v0.6.0 系统输入结果写成新 GOUI 依赖的本轮实测。

## 官方框架对照

核对的是公开契约，不是三种框架的桌面、性能或所有平台实测。它们提供的层次不同，
不能从“有相关 API”推断功能完全等价，也不把每个框架的全部能力作为 SourceView 的最低门槛。

| 能力 | 官方接口事实 | SourceView 的取舍与当前差距 |
| --- | --- | --- |
| 保存状态 | Scintilla 有保存点和进入/离开通知；Monaco alternative version 可在 Undo/Redo 时恢复相同值；GTK TextBuffer 有 modified 标记 | 已有自有历史身份与 Document 保存基线，撤销回保存位置恢复 clean；GTK modified 页面本身不能证明与前两者完全相同的历史身份语义 |
| 视图状态 | Monaco 有 saveViewState/restoreViewState，快照区分光标、视口与贡献状态 | 已有 SaveState / RestoreState，支持同文档同修订的选区、视口与折叠；不据此声称 Scintilla/GTK 也提供同等的一体化快照 |
| 补全呈现 | Monaco 区分 kind/detail/documentation/deprecated；GtkSourceView 有图标、正文、注释、详情列；Scintilla 可显示候选类型图像 | 当前只有 Label/Text/Detail 等编辑信息；先补类型、完整说明、弃用状态，不照搬全部 Provider 字段 |
| 代码片段 | Monaco 支持 snippet 插入规则；GtkSourceView 有默认值、编号焦点、Tab/Shift+Tab 和引用 | 缺占位符会话；这是编辑能力，不要求语义解析，但此前已决定暂缓 |
| 多选区/列编辑 | Monaco 有多选区接口；Scintilla 有多选区、矩形选择与多点输入 | 已实现完整集合、矩形生成、多点输入与历史；[设计与边界](DesignMultiSelection.md)、[验收](PlanMultiSelection.md)。不将其归为三者共同具备的能力 |
| 范围装饰 | Monaco 有 decorations；Scintilla 的 indicators 可独立覆盖正文范围 | 当前 Highlights 只改前景色，缺宿主可用的背景/边框/下划线；从实际标注需求设计最小范围，不预建任意装饰平台 |
| 不可见字符 | Monaco 有 invisible/ambiguous Unicode 高亮选项；Scintilla 可为字符配置可见表示 | 已有空白/行尾及可选特殊字符位置标记；按原生 cluster 显示菱形和码点 tooltip，不展开替代标签，也不把所有非 ASCII 字符当异常 |
| Hover/参数提示 | GtkSourceView 有外部内容提供器；Scintilla 的 CallTip 接收宿主文字并可强调参数范围 | 呈现不依赖控件内置语义分析；诊断、Hover、参数提示可按宿主接入需要推进 |
| 内联建议 | Monaco 的普通 InlineCompletion 支持替换范围、片段和部分接受通知；多行 insertText 要求范围在行末结束，替换范围本身在同一行内 | 当前行末追加是合理子集；后续考虑部分接受、匹配前缀续用、单行范围替换，不直接扩成任意多行改写系统 |

## P1：近期补齐

### 补全信息展示（暂缓）

当前 Completion 有名称、字面量、单行 Detail、替换范围、附加编辑和最终光标；
缺候选类型、独立完整说明和弃用状态。先改善用户判断候选的能力。
细化方案见 [补全呈现提案](DesignCompletion.md#p1-补全呈现提案尚未实现)。
保留 Provider 对过滤、排序、网络与分析的所有权，普通补全与影子建议继续互斥。

### 视图状态恢复（已实现）

统一捕获并恢复选区、滚动文本锚点和折叠意图，供标签页切换、虚拟化或视图销毁重建使用。
第一批只支持同 Document、同 Revision，不保存原生布局、临时补全或输入法状态，
不承诺跨进程持久化、过期偏移映射。使用现有有界排版调度，不能为了恢复同步测量全文。
见 [视图状态设计](DesignViewState.md)。该项已实现，不再列为待补能力。

### 特殊字符表示（已实现）

ShowSpecialCharacters 默认关闭，独立于空白/行尾；按原生 cluster 起点标记零宽、双向控制及明确控制字符，
悬停显示码点与安全名称，同位置合并，不展开替代标签、不改变正文或开关前后的排版/命中/保存身份。
NUL 在本仓原生边界等字节适配为空白，避免 Pango 截断后缀；模型和保存仍为原值。
普通中文和其他非 ASCII 字母不标为异常，连接字符也不等于诊断；预编辑期间暂隐藏标记。
见 [特殊字符设计](DesignSpecialCharacters.md)与[验收](PlanEditorFollowups.md#第三批验收)。

### 保存点（已实现）

Model.Revision 在编辑、Undo、Redo 时递增，不作为保存身份。
自有 Model 已有随历史恢复的 StateID，Document 组合输出行尾配置提供保存基线与 Modified 通知；
见 [保存点设计](DesignSavePoint.md)与[验收](PlanEditorFollowups.md)。
不另建历史栈或逐次复制/哈希全文，不需要 GOUI 历史扩展；实际文件写入仍由宿主负责。

## P2：按具体应用需求推进

| 方向 | 建议边界 |
| --- | --- |
| AI 建议交互 | 按词/按行接受 → 输入匹配时保留余文 → 单行范围替换；先明确撤销边界、余文坐标、过期结果及布局，不要求宿主改变 AI 服务架构 |
| 范围装饰 | 从真实的范围背景或下划线需求开始，明确修订校验、编辑失效/映射、叠加顺序与命中；不把 Highlights 扩成混杂的诊断/装饰协议 |
| 诊断、Hover、参数提示 | 应用提供范围、消息和签名；控件负责可见呈现、导航、输入与生命周期，不负责 LSP 会话或语言解析 |
| 多光标/矩形选择 | 三批已实现，见 [契约](DesignMultiSelection.md)；补全与影子建议维持单点边界 |
| 代码片段 | 保留 [暂缓设计](DesignSnippets.md)，不恢复实施；恢复时核对新增影子建议的互斥和 Tab 优先级 |

上述顺序是设计建议，不是这些功能已经具备；多光标的已实现范围以专题验收为准，片段仍为独立专项。
外部分析应用有明确需求时，可以上调诊断/范围装饰，不要求先完成所有前置方向。

## 横向质量检查：大文件查询响应性

`internal/editor/search.go` 的正则首次查询仍同步复制全文并执行 FindAllStringSubmatchIndex；
多行字面查询也会缓存完整的规范结果。计数分帧不等于首次匹配已经分帧。
这是当前源码可确认的同步路径，本轮没有重新复现冻结或测量阻塞时长。

先以正常窗口输入测量查询切换、取消、替换和编辑并发，再确定修复方案。
执行策略必须保留跨行锚点、捕获组和规范非重叠顺序，不任意切片正则或放弃正确性。
若确认明显冻结，按质量问题优先处理，不因功能排期延后。

## 后置范围与职责

- 文档符号、定义/引用目标、重命名、格式化接入按宿主需求评估；已有 ApplyEdits 可应用外部编辑结果。
- Diff/Merge 宜作为组合多个 SourceView 的配套；文件 Diff 高亮不等于差异编辑器。
- Inlay hints、CodeLens、固定结构标题、token 字重/斜体等需要独立布局设计，保持后置。
- 项目树、文件管理、编码/BOM、磁盘冲突、Git、终端、LSP/DAP 连接和 AI 模型/网络由应用或独立配套负责。
- 不要求新增长尾语言或完整语法定义生态；优先修复已有规则对真实文件的明显问题。

## 证据与适用条件

2026-11-10 查阅官方公开文档。Monaco 在线 typedoc 未固定发行号；Scintilla 文档标注
2026-10-01；GtkSourceView 使用 API 5，所查 CompletionColumn/Snippet 页面为 5.22.1，
HoverProvider 页面为 5.20.1；GTK4 modified 页面为 4.23.3。版本页面可能独立更新，
本文不从这些接口推断内部算法、性能或所有原生平台的同等实现。

- [Monaco CompletionItem](https://microsoft.github.io/monaco-editor/typedoc/interfaces/editor_editor_api.languages.CompletionItem.html)、[Snippet 插入规则](https://microsoft.github.io/monaco-editor/typedoc/enums/editor_editor_api.languages.CompletionItemInsertTextRule.html)。
- [Monaco alternative version](https://microsoft.github.io/monaco-editor/typedoc/interfaces/editor_editor_api.editor.ITextModel.html#getAlternativeVersionId)、[视图状态](https://microsoft.github.io/monaco-editor/typedoc/interfaces/editor_editor_api.editor.ICodeEditor.html#saveViewState)、[快照内容](https://microsoft.github.io/monaco-editor/typedoc/interfaces/editor_editor_api.editor.ICodeEditorViewState.html)。
- [Monaco 多选区](https://microsoft.github.io/monaco-editor/typedoc/interfaces/editor_editor_api.editor.ICodeEditor.html#getSelections)、[范围装饰](https://microsoft.github.io/monaco-editor/typedoc/interfaces/editor_editor_api.editor.ITextModel.html#deltaDecorations)、[Unicode 表示](https://microsoft.github.io/monaco-editor/typedoc/interfaces/editor_editor_api.editor.IUnicodeHighlightOptions.html)。
- [Monaco InlineCompletion](https://microsoft.github.io/monaco-editor/typedoc/interfaces/editor_editor_api.languages.InlineCompletion.html)、[部分接受通知](https://microsoft.github.io/monaco-editor/typedoc/interfaces/editor_editor_api.languages.InlineCompletionsProvider.html#handlePartialAccept)。
- [Scintilla 保存点](https://www.scintilla.org/ScintillaDoc.html#SCI_SETSAVEPOINT)、[多选区](https://www.scintilla.org/ScintillaDoc.html#SCI_SETMULTIPLESELECTION)、[范围指示器](https://www.scintilla.org/ScintillaDoc.html#SCI_INDICATORFILLRANGE)、[字符表示](https://www.scintilla.org/ScintillaDoc.html#SCI_SETREPRESENTATION)、[候选图像](https://www.scintilla.org/ScintillaDoc.html#SCI_REGISTERIMAGE)、[CallTip](https://www.scintilla.org/ScintillaDoc.html#SCI_CALLTIPSHOW)。
- [GtkSourceView 补全列](https://gnome.pages.gitlab.gnome.org/gtksourceview/gtksourceview5/enum.CompletionColumn.html)、[片段焦点](https://gnome.pages.gitlab.gnome.org/gtksourceview/gtksourceview5/snippet-reference.html#focus-positions)、[HoverProvider](https://gnome.pages.gitlab.gnome.org/gtksourceview/gtksourceview5/iface.HoverProvider.html)。
- [GTK TextBuffer modified](https://docs.gtk.org/gtk4/method.TextBuffer.get_modified.html)。

本项目的当前行为来自源码和各专项验收；上述框架能力来自文档。
优先级、简化范围和推进顺序是结合本项目定位作出的设计判断，不是外部文档的承诺。
