# SourceView 开发与验收计划

> v0.6.1 已发布。实际验收范围和待验证的平台组合见对应发布记录。
> 实际代码、命令、结果与限制见本文件及对应专题的 Plan 文档。
> 首版范围见 [总设计](DesignSourceView.md)，场景与目标见 [Testing](Testing.md)。
> 下列待办是开发切片，不构成未经用户授权就修改代码或其他仓库的许可。

SourceView v0.6.1 使用 GOUI v0.8.2。v0.6.0 使用 GOUI v0.8.0。
历史联调和依赖失败按对应版本保留。

## v0.6.1 发布（2026-11-28）

v0.6.1 包含调宽呈现、聚焦输入策略、滚动锚点和共享补全浮层修复。
三端原生测试、官方 Go proxy 下载和无工作区消费验证通过。
详见[双语发布说明](ReleaseV061.md)与[发布记录](PlanReleaseV061.md)。

## 本地 GOUI SharedPopover 适配（2026-11-17）

按本地 GOUI `763e5e1` 将补全改为 SharedPopover 客户端，实际 Root 由 Surface 缓存普通
Popover；迁移 PopoverTarget 枚举和帧观察，正常处理重入抢占取消。实现、反例、两仓验证、
平台范围及未发布依赖条件见[适配记录](PlanGOUISharedPopover.md)。
当时需要本地工作区。依赖后续已升级到正式版本，见 [GOUI v0.8.2 回归记录](PlanGOUIV082.md)。

## v0.6.0 发布（2026-11-15）

[正式 Release](https://github.com/golang-gui/goui-sourceview/releases/tag/v0.6.0) 已公开并标记 Latest，无手工二进制附件。
annotated tag `v0.6.0` 指向 `c17b728834adc2fefbc7499f8d4c9102ccfd7c58`，已进入 origin/main 历史。
官方 Go proxy 来源 SHA 一致；仓库外全新模块缓存、无 replace 的消费模块已下载、构建并运行
sourceview、ui、language、scheme，正文编辑、保存点和 Undo 检查通过。
[发布说明](ReleaseV060.md)列出 API 迁移，三端复验与最终身份见[发布记录](PlanReleaseV060Ready.md)。
下列历史章节保留各阶段当时的状态，不代表当前仍未发布。

## v0.6.0 发布准备复验（2026-11-15）

正式 GOUI v0.8.0 下三端各 2362 项原生包测试和 49 组窗口通过，Linux 全仓 race 通过。
Windows RDP Alt 手势、macOS 系统 CGEvent Option 手势，以及两端真实拼音多选区 IME 已验收；
VNC Alt 映射为 Command 的环境限制单独记录。保存点和特殊字符也已在示例复验。
本轮仅提交准备文档，尚未推送、打标签或创建 Release。详见[本轮验收](PlanReleaseV060Ready.md)
与[中英文说明](ReleaseV060.md)，历史暂缓记录保留。

## GOUI v0.8.0 正式依赖（2026-11-15）

将本地适配切换到已发布的 GOUI v0.8.0，保持 Go 1.24。正式库代码与此前联调基线
没有差异，无需新增生产代码适配；关闭工作区检查公开模块、测试和构建。
当前依赖与窗口验证见[升级记录](PlanGOUIV080.md)。解除本地 GOUI 依赖阻塞，
不把该依赖升级等同于完成 Windows/macOS 真机重验或恢复 SourceView 发版。

## GOUI 本地更新适配（2026-11-14）

按用户指令适配 GOUI 本地 `538ed4f` 的类型化输入、Surface 和共享瞬态面，
修正跳转栏字段冲突及正文指针聚焦绕过策略的问题。当时公开依赖仍为 v0.7.0，
需要本地工作区；历史范围、验证与未覆盖项见[迁移记录](PlanGOUILocalMigration.md)。
本轮不修改 GOUI，也不恢复此前暂缓的发版流程。

## v0.6.0 原生验收与暂缓发布（2026-11-12）

三端最终各 2359 包测试项、42 组原生窗口通过；跨平台测试适配与长行视图恢复修正已独立提交。
Windows 真实 Alt 鼠标失败已定位 GOUI v0.7.0，macOS 远程 Option 手势未通过，真实 IME 未完成验收。
维护者决定只记录问题、暂缓发版，本轮不修改 GOUI；详见[准备与验收记录](PlanReleaseV060.md)
和[中英文发布草稿](ReleaseV060.md)。未推送、未打标签或创建 Release。

## 输入长行后的水平滑块（2026-11-09）

补足不折行内容范围中的光标宽度，以实际光标可见结束显露请求，避免手动拖动被旧请求拉回行尾。
六组固定度量与旧版真实滑块用例复现，修复后全量测试、race、vet、交叉构建及独立窗口 9 组通过。
设计见 [布局设计](DesignLayout.md)，环境、失败记录及平台限制见 [验收记录](PlanHorizontalScroll.md)。
功能提交 `5e34018`，尚未发布。

## 持续输入补全稳定性（2026-11-09）

词内输入、Backspace 和 Delete 复用已有补全弹窗，以精确一次编辑许可防止外部／回调修改继承旧会话。
慢速 Provider 保留禁用的旧列表预览，校验修订与最新请求后替换；原有撤销分组保持。
设计见 [持续输入补全](DesignCompletionTyping.md)，旧版失败、独立窗口、原生事件观察及限制见
[验收记录](PlanCompletionTyping.md)。功能提交 `b11292f`，尚未发布。

## 剩余语言基础折叠收尾（2026-11-09）

用户已授权连续完成四批：脚本／模板、文档、记录／多行值、Mermaid 显式块。
完整范围、进度、实际验证与限制统一见 [收尾计划](PlanFoldingRemaining.md)，不以语言数量为目标，
不增加完整解析器或语义求值。四批已完成，补充 13 项有限规则；87 个内置定义中 80 个有默认 provider，7 个有意无默认规则。
独立桌面最终 36 组、全量测试／race／vet／Windows/macOS 交叉构建通过，原生平台限制见收尾计划；尚未发布。

## Dockerfile 基础折叠第十三批（2026-11-09）

新增 FROM 阶段、已结束的显式续行指令和 heredoc 折叠，复用现有词法边界，
修正空行／注释提前结束 Docker 续行，以及续行中同形 escape 注释改变设置的问题。
不增加 Shell／镜像依赖解析。设计见 [代码折叠](DesignFolding.md)，精确范围、词法回归、
分片／并发、独立桌面 28 组及限制见 [第十三批验收](PlanFoldingLanguages13.md)。尚未发布。

## SSH 配置／HTTP 请求折叠第十二批（2026-11-09）

新增 SSH Host／Match 分节及 HTTP／REST 请求块，复用已有扫描器，兼容首个请求无分隔符
和明确 HTTP(S) URL 省略 GET 的写法。正文保持整体，不求解 SSH 条件或执行网络请求。
设计见 [代码折叠](DesignFolding.md)，精确范围、长行／并发、独立桌面 26 组及限制见
[第十二批验收](PlanFoldingLanguages12.md)。尚未发布。

## 基础 DOT／Diff 折叠第十一批（2026-11-08）

新增 DOT 的显式图／属性括号和多行字面量／注释，以及普通 Git／unified Diff 的
文件／hunk 文本区域。沿用已有扫描器，HTML-like label 和二进制正文不透明，
不增加语法语义解析或补丁应用。设计见 [代码折叠](DesignFolding.md)，
精确范围、分片／并发、独立桌面 24 组和限制见 [第十一批验收](PlanFoldingLanguages11.md)。
尚未发布。

## 基础配置文件折叠第十批（2026-11-08）

新增 Nginx 配置块、go.mod／go.work 括号分组和 INI／GitConfig／EditorConfig／
systemd／Desktop Entry 分节折叠。采用已有扫描器确认的词法／文本边界，
范围收敛为基本代码编辑器，不增加编译器语法树或语义解析。
设计见 [代码折叠](DesignFolding.md)，逻辑与独立窗口验收见
[第十批验收](PlanFoldingLanguages10.md)。尚未发布。

## F# 与 Haskell 布局折叠第九批（2026-11-08）

新增 F# 声明／控制／同列分支与 Haskell 布局列表的专用折叠，复用扫描器真实边界。
修正相关跨行字符串、string gap、多 dollar 结束符和 quoted name 的词法分类。
设计见 [代码折叠](DesignFolding.md)，精确范围、独立桌面、临时构建产物异常与复验见
[第九批验收](PlanFoldingLanguages9.md)。尚未发布。

## 函数式语言折叠第八批（2026-11-08）

新增 Elixir、Erlang、Julia、OCaml 的显式终止块、代码括号及多行字面量／注释折叠。
处理 Elixir do: 简写、Erlang 函数引用、Julia 推导式与索引关键字、OCaml done/end 区分，
修正 Julia 块注释前缀和 OCaml quoted string 跨行结束标记的词法边界。
设计见 [代码折叠](DesignFolding.md)，精确范围、分片／并发、独立窗口及限制见
[第八批验收](PlanFoldingLanguages8.md)。尚未发布。

## 查询与 reader 折叠第七批（2026-11-08）

新增 Nix、jq、PromQL、Clojure、EDN 折叠，复用扫描器边界。
处理 Nix 绑定段、jq 条件／函数分号、独立插值状态、Clojure/EDN 完整丢弃形式。
设计见 [代码折叠](DesignFolding.md)，精确范围、分片／并发、独立窗口与限制见
[第七批验收](PlanFoldingLanguages7.md)。尚未发布。

## 语言 profile 折叠第六批（2026-11-08）

新增 Objective-C、Objective-C++、SCSS、Less、Perl 折叠，复用词法边界观察。
补充 Objective-C 声明／协议与表达式区分、SCSS 插值、Perl 多段引用／修饰符／heredoc／POD。
设计见 [代码折叠](DesignFolding.md)，精确范围、分片／并发、独立窗口及限制见
[第六批验收](PlanFoldingLanguages6.md)。尚未发布。

## 结构化语言折叠第五批（2026-11-08）

新增 Zig、R、GraphQL、HCL/Terraform、Protobuf、Starlark 折叠。
复用词法边界观察，处理 Zig 连续行串、HCL 模板指令与所属字符串、Starlark 专用缩进头。
设计见 [代码折叠](DesignFolding.md)，精确范围、分片／并发、独立窗口与限制见
[第五批验收](PlanFoldingLanguages5.md)。尚未发布。

## 关键字语言折叠第四批（2026-11-08）

新增 Lua、Ruby、Shell、CMake、SQL 的专用词法控制结构、字面量／注释折叠，
修正 SQL dollar 标签跨物理换行误闭合，处理 Ruby heredoc 挂起状态的折叠恢复。
设计见 [代码折叠](DesignFolding.md)，边界回归、独立窗口、交叉构建与限制见
[第四批验收](PlanFoldingLanguages4.md)。尚未发布。

## 混合文档折叠第三批（2026-11-08）

新增 JSX/TSX 标签、Fragment、表达式／模板字符串，以及 PHP 代码、字面量、
替代控制结构和静态 HTML 的混合折叠。设计见 [代码折叠](DesignFolding.md)，
边界回归、独立窗口、跨平台编译与限制见 [第三批验收](PlanFoldingLanguages3.md)。尚未发布。

## 编程语言折叠覆盖第二批（2026-11-08）

新增 Kotlin、Swift、Dart、Scala、Groovy、PowerShell 的词法折叠，复用字面量边界观察器，
处理插值、多行字面量、注释和显式 region。Scala 3 缩进块和混合文档保留为后续专项。
设计见 [代码折叠](DesignFolding.md)，独立桌面、逻辑回归与限制见
[第二批验收](PlanFoldingLanguages2.md)。尚未发布。

## 编程语言折叠覆盖第一批（2026-11-08）

新增 C、C++、Java、C#、Rust 的词法折叠、闭合多行字面量／块注释和显式 region。
设计见 [代码折叠](DesignFolding.md)，精确范围回归、独立桌面、跨平台编译及限制见
[本轮验收](PlanFoldingLanguages.md)。这部分为 v0.4.0 发布后的变更，尚未发布。

## v0.4.0 发布（2026-11-08）

发布说明见 [v0.4.0](ReleaseV040.md)，冻结源码、三平台测试、窗口验收及官方
Go proxy 消费验证见 [发布记录](PlanReleaseV040.md)。未提交的提案和临时示例未纳入发布。

## 菜单 Command / Shortcut 接入（2026-11-07）

内置菜单与 editor 示例使用 GOUI v0.7.0 的独立快捷键列，实时反映当前绑定，
保留现有输入和动作语义。实施、独立桌面回归和平台限制见 [菜单验收](PlanMenuCommands.md)。

## GOUI v0.7.0 接入（2026-11-07）

迁移完整四角圆角、阴影和背景/边框绘制，保留编辑 API、代码配色和输入路由。
依赖变动、回归场景、独立桌面结果和既有 vet 诊断见 [升级验收记录](PlanGOUIV070.md)。

## GOUI v0.5.0 发行版接入（2026-11-01）

设计见 [接入设计第 10 节](DesignGOUIIntegration.md#10-goui-v050-正式版2026-11-01)。

- [x] 从模块代理获取 GOUI v0.5.0，标签提交为 `14b394d94227cc0a9d5a9bc9a95e8a711330b333`；
  移除旧伪版本的 go.sum 条目，保持 Go 1.24 和其余已有库版本。
- [x] 新增间接依赖 `godbus/dbus/v5 v5.2.4`，由 GOUI 的 Linux Portal 实现引入；
  模块要求 Go 1.20，BSD-2-Clause 许可。SourceView 不直接管理 D-Bus 连接或原生模态状态。
- [x] 核对四边 Padding、局部选区绑定、ScrollView 和显式窗口最小尺寸契约，
  核心控件不需要新的适配层；同步中英文 README、示例和接入技能的当前版本说明。
- [x] 同步本机既有未跟踪 `example/temp`：OpenFile 传入 `"main"`，提供有名称的筛选器，
  区分请求分发错误与完成错误，在回调结束前关闭所有 FileAccess。该目录保持原有未跟踪状态。
- [x] Linux amd64 / Ubuntu 22.04.5 / Go 1.25.8：`go test ./...`、
  `GOWORK=off go test ./...`、`GOWORK=off go test -race ./...`、
  `GOWORK=off go vet ./...`、`GOWORK=off go mod verify`、`GOWORK=off go mod tidy -diff` 通过。
- [x] `GOWORK=off CGO_ENABLED=0 go build ./...` 的 Windows amd64 / macOS arm64
  交叉构建通过；没有运行这两个系统的原生测试或窗口程序。
- [x] 独立 TigerVNC :87 / Xfwm4 compositor on / Pango / Software，关闭工作区构建：
  binding 1×、frame 深色 1.5×、completion scroll 1.5×、find 1× 全部通过已有自动断言。
  覆盖局部更新和解绑、双滚动条拖动、窗口重排及内容缩短、补全滚轮/拖动/接受/撤销、
  查找替换和声明式重建隔离。
- [x] 同一会话内，通过真实 X11 输入打开本机示例的 Portal/GTK 文件选择器，
  WM_TRANSIENT_FOR 指向所属主窗口，存在模态状态；读取本仓 README 后呈现 Markdown 高亮。
  Cancel 按钮取消后保留原文；编辑输入与撤销由上述 find/completion 窗口断言另行覆盖。
- [x] `skill-creator` 的 quick_validate 通过；未修改技能发现或权限规则。

初次工作区编译只有本地 `example/temp` 仍调用旧 OpenFile 签名而失败；迁移后全仓通过。
实际选取时也发现旧筛选器未提供显示名称，Portal 返回 `invalid filter: name is empty`；
补齐名称后读取成功。快速 Escape 尝试时原生服务曾返回 response 2，示例按完成错误报告，
原文与输入能力保留；不将该次操作算作正常取消验收，正常取消以上述 Cancel 按钮为准。

日志、二进制与观察截图位于 `/tmp/sourceview-goui050-y5sP2j/`。没有写回所选文件或操作剪贴板，
文件选择器按桌面服务自身机制维护最近文件。未修改 GOUI 仓库、go.work、全局 Go 环境或系统设置。
验证应用与本轮专用 X11 / D-Bus 会话已退出，保留原有用户桌面。
未验证真实 IME、跨屏缩放、远端文件选择器或作出性能改进结论。

## GOUI 当前接口适配（2026-10-31）

设计见 [接入设计第 9 节](DesignGOUIIntegration.md#9-goui-当前接口适配2026-10-31)。

- [x] 迁移查找／替换／跳转栏、命令式示例和 frame 窗口验证的四边 Padding。
- [x] BindSelection 使用 BindValue 局部属性更新，并对齐 Selection／OnSelection 的覆盖顺序。
- [x] 增加不依赖桌面的声明顺序、延迟读取和 Padding 回归；新增 binding 窗口程序验证
  真实协调器、正常键盘输入、切换来源、卸载、重挂载和文档历史。
- [x] 声明式示例展示稳定选区状态和局部状态栏，更新接入文档及公开可获取依赖。
- [x] Linux amd64／Go 1.25.8：本地工作区 `go test ./...`、关闭工作区后的
  `GOWORK=off go test ./... -count=1`、`go test -race ./... -count=1`、`go vet ./...`、
  `go mod verify`、`go mod tidy -diff` 通过；后三类 Go 命令同样关闭工作区。
- [x] `GOWORK=off CGO_ENABLED=0` 的 Windows amd64／macOS arm64 全仓构建、
  `go test -exec=true ./...` 通过；仅为编译验收，未在这两个系统执行测试或窗口程序。
- [x] Ubuntu 22.04.5 amd64／Pango／独立 Xvnc :111、:112／Xfwm4 4.16.1，
  窗口正常 DispatchEvent／CommitText 自动断言通过：
  binding 为 Software 1x、OpenGL 1x／2x；find 为 Software 1x；
  find_appearance 为 Software 1x／2x（高倍实际测得约 2.00077）；
  frame 为 OpenGL 1x、Software 2x。

适配前 `go test ./...` 因旧式 Padding 无法编译。窗口回归的首次 binding 断言曾错误要求
声明式卸载立即 Destroy；按公开生命周期契约修正为检查 Root 脱离、有效订阅释放、旧控件
不再触发声明回调，并增加带有效绑定卸载和重新挂载验证；修正后上述三组均通过。
验证会话与应用已退出；没有操作用户桌面、剪贴板、文件内容或系统设置。

额外尝试 `GOWORK=off CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build ./...` 失败：
GOUI `platform/linux/libs/libc/syscall_linux.go` 使用 arm64 不提供的 `syscall.SYS_PIPE`、
`syscall.SYS_POLL`。已核对 GOUI v0.4.0 也有相同引用，因此这是上游既有适配缺口，
本轮未修改 GOUI。Windows/macOS 原生运行、真实 IME 和混合 DPI 未执行；
不将交叉编译和模拟事件验收描述为这些场景通过。

命令日志与窗口验证产物保留在 `/tmp/sourceview-goui-compat-yxpjmauq`。

## v0.2.0 发布（2026-10-26）

### 公开发布结果

- [x] v0.2.0 annotated tag 的源码提交为
  `9ae7d29c60a5c22d8db17ff593d9c4614402c410`；远端 peeled SHA 一致。
  标签对象为 `7428eb90af7348b24cdc9b8e4ff2bee60f83c3ac`，候选已推送到 main。
  发布说明为该提交的 ReleaseV020.md，公开内容仅列变化、迁移和明确通过的验证。
- [x] 冻结提交的 git archive 在仓库外关闭工作区再次验证：go mod verify、
  go mod tidy -diff、go test -json ./... -count=1、go vet ./...、
  go test -race ./... -count=1 全部通过；520 PASS、0 FAIL、0 SKIP。
  CGO_ENABLED=0 的 Linux amd64／Windows amd64／macOS arm64 全仓构建通过，
  LICENSE 与 GOUI v0.4.0 逐字节一致。源码与此前三端原生包测试候选相同。
- [x] 创建并检查 Draft 后，于 2026-10-26 19:41:11（Asia/Shanghai）正式公开
  [GOUI SourceView v0.2.0](https://github.com/golang-gui/goui-sourceview/releases/tag/v0.2.0)，
  Draft=false、Prerelease=false，Latest 指向 v0.2.0。发布 Go 库与源码示例，
  无手工附件；不包含示例二进制、签名或公证产物。
- [x] 通过 GOPROXY=https://proxy.golang.org、GOWORK=off 和全新 GOMODCACHE 下载
  v0.2.0，Origin.Hash 与标签源码一致。模块校验值为
  `h1:oEsMYSX3iJDAaCW9MHMEC/VWhjb0u96yQH32EoJ1Kw4=`。
- [x] 新建无 replace、无本地工作区的消费模块，实际通过公开代理下载 v0.2.0 及
  GOUI v0.4.0，go mod tidy、go mod verify、CGO_ENABLED=0 go run . 通过。
  检查 root／language／scheme／ui 公开入口、声明式配置、默认快捷键和 CRLF 导出；
  日志为 PASS public root/language/scheme/ui consumer and CRLF export。
- [x] 公开验证后同步中英文 README 的 v0.2.0 安装命令。收尾文档提交不移动标签。
  assistance／paragraph 的未提交试验修改、Doing.md 和用户 example/temp 均保留，
  没有纳入发布或收尾提交。

最终归档、测试及消费模块日志保留在 `/tmp/sourceview-v020-release.TdISTr`。
以下为各阶段准备和诊断的历史记录，不将未定性的自动化现象视为已确认产品缺陷。

### 发布决定

维护者明确要求“别查了，先发布吧，后续有问题再迭代，当前都是早期版本”。本次停止
继续诊断或实现，接受下方已知窗口失败及默认字体限制，发布已提交源码；不把接受
发布等同于用例全部通过。工作区 assistance／paragraph 测试草稿、Doing.md 和
example/temp 均不纳入标签。此次仅发布 Go 库及源码示例，不分发示例二进制附件。

补充诊断：macOS 15.7.7／CoreText 实测 monospace、mono 均回退为 Helvetica，
12 pt 空格／i／W 宽分别为 3.3339844／2.6660156／11.326172；Menlo 的三者均为
7.2246094。仓库外仅替换实际及参考字体为 Menlo，保留已提交用例的像素断言，
Basic／Modern／深色在 100%／150%／200% 及 Basic 9／18 pt 共 11 组全部通过。
原生窗口并排比较也确认了默认字体非等宽；本版尚未修正默认选择，应用可显式覆盖。
维护者另行报告 Windows 本地手工操作全部正常。菜单自动回归仍有间歇性失败，
同一回调内连续打开菜单并发送 End 的时序解释尚未最终确认，保留到后续迭代。
字体探针、结果和截图位于 `/tmp/sourceview-macos-font.cAb009`，窗口已关闭。
维护者进一步确认 GOUI 标准菜单验证流程没有发现问题，并要求公开说明不将未定性
的自动化现象描述为产品缺陷。公开 Release Notes 据此只列功能变化、迁移和明确
通过的验证结果；原始用例结果保留在本记录，不将不确定现象改写为已确认代码问题。

- [x] GOUI v0.4.0 已正式发布；模块代理下载来源为
  `665f2946665fd5f45b2f3e419588f74b4528eea3`。go.mod / go.sum 更新到该版本，
  其余依赖版本及 Go 1.24 最低要求保持不变；未修改 GOUI、本地 go.work 或用户 example/temp。
- [x] 同步示例、设计与接入技能中的依赖条件；双语 README 说明当前源码的依赖，
  安装命令保留已公开的 v0.1.0，待新版本公开并完成代理验证后更新。
- [x] 增加 [v0.2.0 双语发布说明](ReleaseV020.md)，记录内置查找／定位栏的迁移、
  声明式类型入口、换行导出、空白标记、长段落与操作改进，以及适用边界。
- [x] Linux amd64／Go 1.25.8：干净源码关闭工作区后，go mod verify、
  go mod tidy -diff、全仓非缓存测试、race 和 vet 通过；520 PASS、0 FAIL、0 SKIP。
  go list -m 确认使用模块缓存中的 GOUI v0.4.0，无替换；LICENSE 与该版本逐字节一致。
  本地原工作区 go test ./... 同样通过。
- [x] Windows 10 19045 amd64／Go 1.25.8／DirectWrite，macOS 15.7.7 arm64／
  Go 1.24.9／CoreText：同一源码独立原生全仓各 520 PASS、0 FAIL、0 SKIP，
  verify、tidy -diff、vet、CGO_ENABLED=0 go build ./... 通过。三端 108 份
  Go／module 文件逐一 SHA256 相同，没有借用相邻 GOUI 源码。Windows 首次日志
  汇总遇到 PowerShell 字符解码错误；改用 cmd 保留 UTF-8 JSON 原始输出后重跑成功，
  未修改测试预期或系统安全配置。
- [x] Linux amd64、Windows amd64、macOS arm64 的 GOWORK=off／CGO_ENABLED=0
  全仓交叉构建通过，包含示例与窗口程序；技能中完整 main 构建及 quick_validate 通过。
- [x] 代码候选为 `fdd2c1fbc5f39c56374946cb2b0588a5db26c296`，依赖与快照修复
  分别提交。从该提交的 git archive 关闭工作区再次 verify／tidy／全仓非缓存测试通过，
  520 PASS、0 FAIL、0 SKIP；108 份 Go／module 文件与三端已验证源码逐字节一致。
  后续发布说明提交只改文档；正式打标签前仍需核对最终候选。
- [x] Linux Ubuntu 22.04.5／Pango／独立 Xvnc :86／Xfwm4 合成开启／Software：
  find 在 100%／150%、frame 深色 150%、assistance Basic 100%／Modern 150%／
  深色 200%、completion scroll／navigation 150%、resize_cache 150% 的正常
  Window.DispatchEvent／CommitText 自动断言通过。250 KiB 单行的输入和不折行 End、
  原 184500131-byte 文件的自动换行输入／替换／删除／撤销重做及不折行正向拖选通过。
  文件只读，编辑仅在内存；未启用真实剪贴板选项。
- [x] 修正语义快照读取待排版空 Geometry 的崩溃；旧代码在新增固定回归上仍 panic，
  新代码保持 64 KiB 文本上限且不触发测量。原宽度隔离测试改为明确准备缓存几何，
  不再让不支持软折行的确定性夹具驱动真实分页；原有隔离与无测量断言保留。
  窗口输入用例先在较小样本因“必须延迟”假设失败，现同时检查正确即时完成和未就绪
  保持原文两条合法路径，保留后续文本／选区／历史断言；中大两个样本复验通过。
- 性能边界：本轮 176 MiB 自动换行验证记录同步加载约 400 ms，整段验证的事件循环
  最大间隔约 567 ms；只是本环境观察，未做同条件前后性能比较，不宣称已消除阻塞。
  此次基础验证尚未包含 Mac／Windows 窗口专项；后续窗口结果见下方候选复核。
  真实 IME、混合 DPI 或全部 Painter 组合仍未验收。
- [ ] 冻结候选后核对标签、Draft、正式发布及 Go proxy 消费方；本轮为发布准备。

完整源码、清单和日志在 `/tmp/goui-sourceview-v020-8g4ptcop`；远端专用目录为
Mac `/private/tmp/sourceview-v020.bh738A`、Windows
`%TEMP%/sourceview-v020-a4dcf8f9bb454740bb0aff54a008384e`。
已关闭本轮独立显示和窗口管理器；保留原有远端连接与用户工作区。没有修改 GOUI、
剪贴板或系统配置，没有推送或创建 v0.2.0 标签／Release。远端原生窗口结果见下方；
公开发布仍按 Release.md 执行，历史 v0.1.0 验收不能替代本轮未执行项。

### v0.2.0 候选复核（2026-10-26）

本次以已提交的 `8e11d8df7c246094cbdfb25e03819d5bc67d91d5` 为源码候选重新核对
发布材料。
工作区两份未完成的窗口测试修改、未跟踪的 Doing.md 和用户 example/temp 均未纳入
候选，不继续此前的测试修改或编辑器优化。下列窗口失败仍是已有证据，不能因本次
重新准备而写成通过。

- [x] 核对 origin：main 为 `464dfb59e3ea17dbb67cd2fafdd30c8df4659013`，本地
  候选在其之后有 29 个提交；v0.2.0 标签不存在，GitHub 只有正式 v0.1.0 Release，
  没有 v0.2.0 Draft。此状态为本次检查时的结果，实际发布前仍须重查。
- [x] 从候选 git archive 建立 `/tmp/goui-sourceview-v020-ready.hXJCgF/source`。
  Linux amd64／Go 1.25.8：GOWORK=off 的 go mod verify、go mod tidy -diff、
  go test -json ./... -count=1、go vet ./... 和 go test -race ./... -count=1
  全部通过；520 PASS、0 FAIL、0 SKIP。根工作区的 go test ./... 也通过。
- [x] 干净候选的 GOWORK=off／CGO_ENABLED=0 全仓构建在 Linux amd64、Windows
  amd64、macOS arm64 三个目标通过，包含示例与窗口程序。这是本次交叉构建结果；
  三端原生包测试是上方已记录的结果，本次未重复远端运行。
- [x] go list -m 确认使用发布的 GOUI v0.4.0，无 replace；LICENSE 与该依赖版本
  逐字节一致。已核对 v0.1.0 以来的实际提交和公开方法，双语 Release Notes 包含
  内置配套栏迁移、声明式入口、换行导出、空白标记与长行行为的变化。
- [x] 核对此前远端桌面日志：macOS 15.7.7 arm64／CoreText／OpenGL 的 15 个场景
  中 14 个明确通过，Basic 100% 空白圆点检查失败。Windows 10 19045 amd64／
  DirectWrite／Direct2D 的 15 个场景中，12 个明确通过，3 个失败。通过范围包括
  查找 100%／150%、外框深色 150%、Modern 空白 150%／深色 200%、补全滚动亮暗
  150%／导航 150%、宽度缓存 150%、编辑体验 150%、长行自动换行输入 150% 及
  不折行 End／左右导航／调整窗口 150%；Mac 还通过两项长行指针用例。
- [ ] 两端 Basic 100% 的空白圆点断言失败：Mac 日志的单元宽度约 3.33 DIP，
  原采样范围没有完整像素；Windows 日志为 1×2 物理像素。已有测试采样修正草稿，
  但未在两端重建复验，本次不纳入候选，也不宣称绘制或测试已修正。
- [ ] Windows 150% 的 4,800,014-byte 单行样本在 paragraph 的 `-nowrap -verify-pointer`
  场景报 final-character forward selection 失败，在 `-nowrap -verify-forward`
  场景报视区内拖选时 ScrollX 改变。日志可见 End
  后横向偏移继续收敛，采样时序可能有关；此为待验证的解释，不是已确认结论。
  尚未复验的 paragraph 测试调整仍留在工作区。不能删除原断言或直接接受该失败。
- [ ] Windows 总控脚本的子进程 ExitCode 为 null，虽然计划任务本身返回 0，仍须以
  各场景明确 PASS／panic 为准；后续重跑应记录实际退出码。先前 Windows 结果不作为
  “15 个场景全部通过”的证据。
- [ ] 窗口失败确认并处理后，重新冻结候选，核对正常桌面示例和未执行范围，再进入
  推送、标签、Draft、正式发布及代理／消费模块验证。此次只完成发布资料与独立
  构建验证，没有推送、打标签或发布；README 保留公开可用的 v0.1.0 安装命令。

本次复核仅更新 Plan 与 ReleaseV020，未修改 GOUI 或 SourceView 产品代码。
干净候选测试和 race 日志保留在 `/tmp/goui-sourceview-v020-ready.hXJCgF/logs`；
此前远端日志位置见上一段，保留失败用于继续验证，不将临时产物作为 Release 附件。

### v0.2.0 远端复验（2026-10-26）

候选为 `4b002fa0512fc09c19d13dc515caf4c52b42aa55`。从 git archive 传输到两端，
归档 SHA256 均为 `80c22359c51c2bc53d4a43e7538ab1dd86155b71b651478ac86d09bf5d65104d`。
GOUI 为发布的 v0.4.0，GOWORK=off、GOTOOLCHAIN=local、CGO_ENABLED=0。

- [x] macOS 15.7.7 arm64／Go 1.24.9／CoreText 与 Windows 10 19045 amd64／
  Go 1.25.8／DirectWrite：重新执行 go mod verify、go test -json ./... -count=1、
  go vet ./...，两端分别 520 PASS、0 FAIL、0 SKIP；窗口程序与示例原生构建通过。
- [x] 在已连接的 Mac VNC／OpenGL 和 Windows RDP／Direct2D 桌面重跑 15 项候选矩阵。
  查找 100%／150%、外框深色 150%、Modern 空白 150%／深色 200%、补全滚动亮暗
  150%／导航 150%、宽度缓存 150%、4,800,014-byte 单行自动换行输入 150%、
  不折行 End／左右导航／调整窗口 150% 在两端通过。Mac 的两项长行指针用例也通过。
  Windows 使用 Diagnostics.Process 保存每个实际 ExitCode，已消除 null 退出码问题。
- [ ] 本次矩阵的 Basic 场景首次因未创建 capture-dir 指定目录而提前退出，这是本次
  启动参数错误，不能计作像素验证结果。创建目录后分别重跑旧二进制和测试调整版本：
  Mac 旧采样为空，调整后是 2×1 像素，仍触发“至少 2×2”断言；单元宽约 3.33 DIP，
  按当前半径规则圆点直径约 0.95 物理像素。Windows 旧采样为 1×2，调整后完整通过
  空白显示、选择、CRLF／EOF 和定位断言。此证据支持重新检查采样及亚像素断言，
  不代表已修改产品绘制；此次保留工作区测试草稿，没有提交或放宽断言。
- [x] Windows 旧长行指针二进制再次分别以 exit 2 失败；工作区 paragraph 版本等待
  三个事件循环中的光标像素及偏移稳定，再重新取 EOF 坐标，两项均 exit 0。Mac
  对应两项也 exit 0。模型字节位置、正反向最后一字符选择、选区像素、视区内偏移
  不变和最终光标位置断言均保留。此对照支持布局收敛期间使用旧屏幕坐标的时序解释；
  工作区调整尚未提交，不能将候选旧用例标为通过。
- [ ] Windows experience 用例首次报 menu keyboard selection missing；额外三次复跑
  为 1 失败、2 通过，合计 2 失败／2 通过。Mac 首次及三次复跑均通过。失败尚未
  确认为框架回归或菜单初始化与事件时序假设，不以重复运行中的成功覆盖失败记录。
- [x] 通过远端普通键鼠，在两端原生 editor 示例做应用缩放 150% 的人工检查：
  输入后撤销恢复 811 bytes／30 lines；Ctrl／Cmd+F 输入 editor 显示 Matches: 2；
  Escape 关闭后 F2 打开补全，滚轮可移动列表；右键及 Windows Shift+F10 后 End
  选中最后的 Unfold all。菜单边界完整，无意外横向滚动条。两端示例退出码均为 0。
  Mac 输入时观察到系统拼音预编辑，Enter 后提交；这不是完整的真实 IME 验收。
- [x] 本地 go test ./... 与 GOWORK=off go test ./... 通过。此次没有修改产品、依赖、
  框架或两份既有测试草稿，只更新验收文档；用户 example/temp 保留。

结果、实际退出码、完整日志、Basic 截图和桌面截图保留在本机
`/tmp/sourceview-v020-remote.sY9Kp6/artifacts`；远端分别为此前目录下的 recheck。
两端测试与示例窗口已关闭，Mac 本次打开的三个 Terminal 窗口已关闭，Windows 本次
创建的 Recheck／Followup／Example 三个计划任务已删除；原有连接、会话和窗口保留。
保留专用目录供失败排查；未改变剪贴板内容、用户文件或系统安全设置。
正式发布仍需处理 Mac 亚像素检查、确认 Windows 间歇菜单失败，并将通过的测试调整
纳入新候选重新冻结；真实 IME、混合 DPI 和全部后端组合仍未执行。


## CheckButtonGroup 使用方迁移（2026-10-26）

- [x] 编辑器示例以 widgets.NewCheckButtonGroup 替代旧构造器，命令式 SetGroup
  继续接收组对象，交互与选择逻辑保持原有实现。所需 GOUI 提交为 `8c7f104`；
  go.mod 仍为 v0.3.0，继续通过不提交的 go.work 联调，独立发布验证待依赖更新。
- [x] 仓库外源码副本在 Linux amd64／Go 1.25.8、macOS 15.7.7 arm64／Go 1.24.9、
  Windows 10 amd64／Go 1.25.8 执行 go test ./... -count=1，各 519 PASS、0 SKIP、
  0 FAIL，包含示例编译。原生组交互验收与远端桌面连接限制记录在 GOUI Plan，
  不将其写成 SourceView 编辑器窗口的全面验收。

原始日志及副本在 `/tmp/goui-button-groups-ddl7s1_4`，两仓迁移分别提交，未推送。

## GOUI 声明式契约同步（2026-10-26）

- [x] SourceView 基线 `89f045e`，对照 GOUI `d65dc95` 引入的 View／ComposeView／
  ObjectView 契约，与已提交的 GOUI `6a2ae2f` 联调。SourceViewView 和窗口测试
  探针移除 return-self Build，仅提供 WidgetView 的 Mount／Update／Unmount；
  原有类型别名、构造器、Document 和信号管理保留。
- [x] 检查声明式入口与所有示例。命令式编辑器仍使用组对象及 SetGroup，符合
  GOUI 现有契约；没有需要迁移的声明式 Group 对象参数。设计与 AI 接入参考
  标明新声明契约的提交条件，go.mod、go.sum 与本地 go.work 内容均未修改。
- [x] 扩展现有 find 窗口用例，以 ComposeBase／ComposeView 构建首个编辑器，
  明确断言组合 State 跨重建及空内容保留，声明 ID 不创建或重命名 Widget。
  保留原有编辑器复用、查找状态、多视图隔离、移除／重挂载、信号与销毁断言。
  通过正常 Window.DispatchEvent／CommitText 验证交互，没有语义动作捷径。
- [x] Linux amd64／Go 1.25.8／Pango，在仓库外两仓已跟踪文件副本中，通过
  临时 go.work 联调：`go test -json ./... -count=1` 为 519 PASS、0 FAIL、0 SKIP；
  `go test -race ./ui -count=1` 与 `go vet ./...` 通过。Windows amd64／macOS
  arm64 的 CGO=0 全仓交叉构建通过；未做两端原生运行、Direct2D、真实 IME
  或混合 DPI 验收。
- [x] 独立 Xvnc／Xfwm4、XMODIFIERS=@im=none：find 窗口程序在 Software
  100%／150%、OpenGL 200% 三组均通过全部自动断言并正常退出；日志探针
  记录实际图像资源和 PixelScale。该结果包含原生窗口与事件循环，不替代
  系统输入法、系统保留快捷键或物理键盘的验收。
- [ ] `GOWORK=off go test ./...` 未通过：GOUI v0.3.0 缺少已有 ParagraphLayout／
  ParagraphGeometry、HeightIndex.Top64、Projection.Slice 等接口，新声明契约
  也需要后续 GOUI 版本。没有提交机器专属 replace 或伪造已发布版本；待包含
  所需能力的 GOUI 发布后，更新依赖并补独立验证。

源码副本、日志和窗口程序位于 `/tmp/sourceview-view-contract-uu9yd0i8`。
本轮适配、回归用例与文档一并提交，未推送；验证未修改 GOUI、用户 example/temp、
剪贴板、用户文件或系统设置，独立显示与窗口管理器已关闭。

## 行尾拖选反馈（2026-10-24）

- [x] 宽首行／短次行的越界拖选按目标停靠点判断横滚，维持两轴独立和回调安全；
  单元及原生窗口反例、三种缩放／两套主题与 OpenGL 150% 验证通过。
- [x] 补冷 End 后末字符鼠标拖选及选区像素回归，直接验证 example/temp。
- [x] 后续截图对应 GOUI TextView：已复现并在框架修复拖选的 64-DIP 偏移回退，
  增补 TextView／SourceView 组合窗口回归；10-24 的未复现记录保留为当时结论。
  详细结果及边界见 [补充记录](PlanEditingRegression.md#反馈补充行尾鼠标拖选与短行横滚)。

## 编辑功能回归与冷定位输入（2026-10-24）

- [x] 修复超大坐标下 End 光标显露；SourceView `3b9a9c6` 与 GOUI `5734836`。
- [x] 目标字形度量未就绪时，按序保留导航／编辑／IME 输入；上下文改变取消，
  复用既有帧预算，不修改 typography 或增加公共接口。
- [x] 修复覆盖层关闭或首次进入正文时的悬停坐标；原生配色回归等待既有帧更新，
  保留像素与资源复用断言。具体设计见 [布局](DesignLayout.md#163-目标度量未就绪时的编辑顺序2026-10-24)。
- [x] 全包逻辑／原生离屏、race、vet、窗口功能矩阵及 176 MiB 原文件验证，
  具体结果及未覆盖项见 [编辑回归记录](PlanEditingRegression.md)。
- [ ] 独立依赖与 Windows／macOS 原生验收仍待后续完成；不把跨平台编译写成原生通过。

## 水平长行选区精度（2026-10-24）

- [x] 用局部 Geometry + 双精度文档原点统一显示、命中、选区、caret／菜单坐标；
  修正不换行的缓存窗口被当作多条显示行，以及 Home／End 的缓存边界语义。
- [x] 固定模型与原生小参考回归、真实 176 MiB 单行文件跨片段拖选、连续相邻移动、
  Software 100%／OpenGL 150% 和自动换行 200% 检查；详细边界及验证命令见
  [实施记录](PlanIncrementalTextLayout.md#水平长行选区与坐标基准2026-10-24)。
- [ ] ScrollView 的 float32 全局偏移仍有小增量量化限制；本批需要未发布的 GOUI
  `69c8d99`，独立依赖与远端原生验证缺口继续保留。

## 超长单逻辑行（2026-10-24）

- [x] TextView／SourceView 复用 GUI 层有界原生窗口；源码着色、选区和 caret 保持
  模型 byte 坐标，原生测量、绘制与普通值几何使用同一局部片段。
- [x] 局部编辑与跨行拆并失效、巨大背景裁剪、视区有效颜色比较、缩进局部读取，
  以及读取已有模型行索引，补充纯逻辑／原生／实际窗口回归。
- [x] 指定 176 MiB 单行样本的真实输入、删除、撤销、滚动和拖宽验证；两仓分功能
  提交，不改 typography。详细命令、观察值和限制见
  [实施记录](PlanIncrementalTextLayout.md#超长单行窗口与实际编辑验收2026-10-24)。
- [ ] 本批依赖未发布的 GOUI `9c25dd0`；go.mod 当前仍为 v0.3.0，关闭工作区
  因缺少新公开 API 构建失败。发布包含该提交的 GOUI 版本后补独立依赖验收。
- [ ] 继续降低同步加载及零星 0.2 秒级间隔，补任意复杂 Unicode 和远端原生验证。

## 文档换行与末尾 CRLF（2026-10-24）

- [x] NewDocument 在模型归一化前检测 LF/CRLF/CR，混用选择出现最多的格式，
  同数选择其中最先出现的格式；DetectLineEnding 额外返回混用标志。
  模型继续使用 UTF-8/LF，NewDocumentWithModel 默认 LF，已知原格式可显式配置。
- [x] Document 提供 LineEnding、SetLineEnding、ConnectLineEndingChanged 和 WriteTo。
  输出配置不修改文本、修订、选区或文本历史，不冒充可撤销的格式转换命令。
  WriteTo 按最多 32 KiB 的规范化文本块导出，保留末尾换行数量，返回实际输出量、
  底层错误或短写错误；writer 回调修改文本或格式代次时停止，格式改回也能识别。
- [x] 原有 sourceview_test.go 增加格式、混用、EOF、跨块 Unicode、真实临时文件、
  修改与撤销、共享视图、订阅重入和 writer 失败用例；assistance_test.go 验证
  CRLF 只有一个逻辑行尾标记，最后空行不再添加标记。没有新增零散测试文件。
  示例状态栏显示输出格式及编码后的字节数；应用参考与专题设计同步更新。
- [x] Linux amd64 / Go 1.25.8 / Pango：修改前 428 PASS、0 FAIL、0 SKIP；
  修改后 `go test ./...`、`GOWORK=off go test -json ./... -count=1` 通过，
  后者 460 PASS、0 FAIL、0 SKIP，原有全部用例保留。
  `GOWORK=off go test -race ./... -count=1`、`GOWORK=off go vet ./...` 通过。
- [x] 关闭工作区构建的示例在独立 X11 / Xvnc / Xfwm4 合成桌面运行，
  Software / Pango、150% 应用缩放，读取仓库外 `abc\r\n\r\n` 样本。
  通过 XTest 执行 EOF 插入 x、Enter、两次撤销、删除末尾换行及撤销，逐张观察截图：
  CRLF 标签保持，行数／输出字节数依次为 3/7、3/8、4/10、3/8、3/7、2/5、3/7。
  本机无 OCR，窗口标签为人工读图核对；实际导出字节另由包内明确断言验证。
  原输入文件字节未变化，未增加保存按钮或写入用户文件。
- [x] `GOWORK=off CGO_ENABLED=0` 下，Windows amd64 / macOS arm64 的根包
  `go test -c` 及全仓 `go build ./...` 通过；未执行两端原生运行。
  本轮未修改 GOUI；独立依赖为 v0.3.0，工作区 GOUI 为
  `5f30e52b5de7c14c90688fda91f1fd0b310f753d`。
  日志、截图与程序在仓库外，用户 `example/temp/` 未修改或纳入提交。
  示例正常关闭，专用 X11 与窗口管理器均已退出，用户桌面会话未动。
- 未包含混合换行逐行保真、可撤销格式转换、其他文件编码、原子文件保存、
  异步快照导出或真实 IME 验收；具体边界见 [换行设计](DesignLineEndings.md)。

## 补全期间的左右导航（2026-10-23）

- [x] 普通左右键沿原生视觉／Cluster 几何移动正文光标，同一词范围内重新计算默认
  候选或请求自定义 Provider，复用 Popover、ScrollView 和列表。前缀缩短可恢复候选，
  按编辑内容保留选中项；词首空前缀继续本次会话，越界、扩选或普通选区 setter 关闭。
- [x] 仅键盘导航显式保留当前会话；选区更新即标记 pending，旧候选不能通过键盘、
  hover、点击或语义动作提交。新请求取消旧请求，仍限一个运行任务和一个最新待处理项。
  第一次结果尚未显示时左右移动也更新请求，迟到结果不能覆盖新状态。当前请求错误关闭
  预览并报告一次。嵌入语言按光标处有效 Definition 检查，允许确认 Markdown 围栏内的 JSON 补全。
- [x] 包内增加词内保留、边界／扩选／普通 setter 关闭、选区回调重入、pending 禁止提交
  和语义动作的回归。既有 completion 窗口程序增加 `-case navigation -auto`，经正常
  Window.DispatchEvent 验证候选变化、弹窗对象不变、完整词替换与一次撤销，以及受控的
  慢 Provider、过期响应、首次结果未显示、错误一次报告和回调换文档。
- [x] Linux amd64 / Go 1.25.8 / Pango：`go test ./...`、
  `GOWORK=off go test -json ./... -count=1` 通过，428 PASS、0 FAIL、0 SKIP；
  相对 `1b6ed8c` 原有 418 项全部保留。本次两个功能共增加 10 项（包含父／子用例）。
  `GOWORK=off go test -race ./... -count=1`、`GOWORK=off go vet ./...` 通过。
- [x] 独立 X11 / Xvnc / Xfwm4 合成桌面、Software / Pango、150% 应用缩放：
  navigation 的 Modern 亮暗和 Basic 三组通过；原有补全 scroll、Modern dark json、
  find、keybindings 窗口用例通过。同一 navigation 用例在 `1b6ed8c` 冻结检出上于
  `right arrow closed/recreated completion or failed to move caret` 失败。
- [x] 在声明式示例中以 XTest 输入 `tr`、F2 和左右键，实际原生窗口集合不变；
  截图确认光标移动、弹窗保留以及候选 `true` 的匹配强调由 `tr` 改为 `t` 后再恢复。
  XFixes 读取实际原生指针，正文为 `xterm`、行号为 `left_ptr`、折叠按钮为 `hand2`，
  三者像素数据不同；不是只检查 SourceView.Cursor 的返回值。
- [x] `GOWORK=off CGO_ENABLED=0` 下，Windows amd64 与 macOS arm64 的根包
  `go test -c`、全仓 `go build ./...` 通过。两端仅交叉编译，未做原生窗口验收；
  真实 IME、系统保留键、混合 DPI 和左右导航触发视口滚动的组合未验收。
  未修改 GOUI，依赖 v0.3.0；工作区 GOUI 为 `d7280cb`。日志、程序、原生指针与
  截图均保存仓库外，未写剪贴板、用户文件或系统设置。
  示例正常关闭，专用 X11 与窗口管理器已退出，用户桌面会话未动。

## 侧栏与折叠指针（2026-10-23）

- [x] 正文保留配置的文本指针；行号及侧栏空白使用箭头，可点击的折叠按钮与
  已绘制占位标记使用手形。拖选期间保持起始区域的指针；内部查找／定位输入
  的指针隔离不变。命中读取已有段落几何，不因鼠标移动创建原生布局。
- [x] 现有 input 测试增加命中区域、拖选起点、自定义正文指针和缺少缓存时
  不测量的断言；folding 窗口程序通过正常 PointerEvent 验证实际分发与拖选。
- [x] Linux amd64 / Go 1.25.8 / Pango：`go test ./...`、
  `GOWORK=off go test -json ./... -count=1` 通过，419 PASS、0 FAIL、0 SKIP。
  独立 X11 / Xvnc / Xfwm4 合成桌面、Software、150% 应用缩放，folding
  亮暗两组通过。同一新窗口用例在 `1b6ed8c` 冻结检出上于
  `fold toggle retained text cursor` 失败，确认能够复现修正前行为。
- 本轮没有修改 GOUI，依赖仍为 v0.3.0；Windows/macOS 原生指针外观尚未验证。
  日志与程序保存在仓库外，不写剪贴板或修改用户文件及系统设置。

## 内置查找、替换与定位（2026-10-23）

- [x] SourceView 默认处理查找、替换和定位命令，内部栏首次打开时创建，
  查询和替换文字在隐藏后保留。查找／替换与定位互斥，卸载关闭并释放订阅，
  重新挂载后可再次打开。各视图的输入、焦点和生命周期相互独立。
- [x] 公开操作收敛到 `ShowFind() error`、`ShowReplace() error`、
  `ShowGoTo() error` 与 `HidePanel()`；默认快捷键及 `KeyBindings` 配置方式不变。
  解除绑定后应用可收到原按键，直接操作仍可使用。不增加面板枚举或声明式可见状态。
- [x] 删除根包公开 FindBar／GoToBar 类型和 ui 对应绑定；调用方不再声明 Overlay、
  Target 或互斥回调。示例、窗口验证、设计与应用技能参考同步迁移。
  此变更尚未发布；已发布 v0.1.0 的旧组合接口与当前 main 不同，详见
  [内置界面设计](DesignFindBar.md)。
- [x] 内部子树通过 GOUI 公开 Widget 契约参与布局、命中、焦点、输入和语义。
  浮层固定在视口右上角、保留 8 DIP 边距，不参与正文大小或滚动范围。
  正文拖选和右键菜单限于 Target 阶段，栏内输入不改变正文选区或重复打开菜单；
  正文 I-beam 不向内部工具栏继承，输入字段仍使用自己的文本指针。
- [x] Linux amd64、Go 1.25.8、Pango：`go test ./...` 和
  `GOWORK=off go test -json ./... -count=1` 通过，后者 418 PASS、0 FAIL、0 SKIP。
  以改动前 `7197dd8` 的冻结检出为基线，原有 416 项全部保留，并新增未挂载操作
  不创建子树、隐藏保留查询与选区的两个包内回归用例。
  `GOWORK=off go test -race ./... -count=1`、`GOWORK=off go vet ./...` 通过。
- [x] 独立 X11 / Xvnc / Xfwm4 合成桌面，Software / Pango、150% 应用缩放：
  keybindings、search 的亮暗组合，find_appearance 的字号 14 / 18 及亮暗作用域，
  find、localization、shortcuts、assistance 亮暗和 markup 全部通过。
  keybindings 额外断言打开浮层不改变正文滚动范围、滚轮使正文滚动而浮层边界不变，
  亮暗两组均通过。find 保留计数、替换、撤销、只读及重入断言，增加延迟创建、
  重建、多视图隔离、解除绑定、移除／重挂载、栏内拖选、右键菜单和指针回归。
- [x] 同一独立桌面运行声明式示例，以 XTest 鼠标与按键打开查找、输入 `editor`、
  切换到定位并 Escape 关闭；截图观察确认结果高亮、浮层互斥和正文焦点恢复。
  应用技能文档中的完整最小示例在关闭工作区后构建通过，变更 Markdown 的
  本地链接路径和代码围栏检查通过。
- [x] Windows amd64 与 macOS arm64：`GOWORK=off CGO_ENABLED=0` 下根包
  `go test -c` 及全仓 `go build ./...` 通过。本轮未做两端原生窗口验收，
  未验证真实 IME、系统保留键或混合 DPI；交叉编译不计作这些场景通过。
  本轮未修改 GOUI，模块依赖仍为 v0.3.0；本地工作区 GOUI 为
  `d7280cb08ff08e0ac31ef5e8c87a194f5d440a63`。
  程序、日志及截图均放仓库外临时目录，测试未写剪贴板或修改用户文件、系统设置。
  示例正常关闭，专用 X11 与窗口管理器进程已退出，用户桌面会话未动。

## 进一步合并源码与测试文件（2026-10-23）

- [x] 按用户要求继续合并同类小文件：根包源码从 38 个减少到 22 个，
  主题注册及控件样式集中到 `styles.go`，分析和排版工作集中到 `scheduler.go`；
  补全队列和面板、查找范围切换、折叠绘制和工作队列、编辑辅助绘制、剪贴板和
  注释命令、可见行映射及生命周期分别合入所属功能文件。
- [x] `ui/bars.go` 合并查找与定位绑定；语言的上下文查询合入内置定义，
  高亮引擎的上下文和 token 辅助集中维护，字面量与正则搜索放在同一实现文件。
  不新增包、接口或依赖，源码合并提交为 `e922bb3`。
- [x] 根包测试从 45 个减少到 21 个，全仓测试文件从 67 个减少到 32 个。
  共享辅助设施集中到 `test_helpers_test.go`，编辑、输入、辅助、补全、折叠、
  配套控件、布局、原生验证及实验分别按领域合并。内部 editor 和 highlight
  各保留两个测试文件；语言内部用例集中到 `language_test.go`。
- [x] 保留三个通过文件名选择平台的 Context 工厂，以及 `package language_test`
  的外部公开契约测试；不为合并文件改成运行时平台选择或绕过包边界。
  窗口程序与示例的入口路径不变，用户 `example/temp/` 未修改。
- [x] 仓库外脚本逐项核对：254 个测试／基准等入口全部保留，
  各包的 1046 个非 init 源码声明和 383 个测试声明的语法树保持一致。
  Basic、Modern 的两个 init 合为一个，原有注册调用及先后顺序不变。
  未删除断言、修改期望或扩大跳过条件。最新落位见 [测试约定](Testing.md)。
- [x] Linux amd64、Go 1.25.8、Pango：整理前后 `go test -json ./... -count=1`
  均为 416 PASS、0 FAIL、0 SKIP，逐项结果相同；
  `GOWORK=off go test -json ./... -count=1` 同样通过。
  工作区 GOUI 为 `d7280cb08ff08e0ac31ef5e8c87a194f5d440a63`，关闭工作区使用
  GOUI v0.3.0，未修改 GOUI、模块依赖或本地工作区配置。
- [x] `GOWORK=off go test -race ./... -count=1`、`GOWORK=off go vet ./...` 通过。
  `GOWORK=off CGO_ENABLED=0` 下，Windows amd64 与 macOS arm64 的根包测试程序
  `go test -c` 及全仓 `go build ./...` 通过；本轮仅交叉编译，未做远端原生运行或窗口验收。
  无桌面、剪贴板及系统设置副作用，验证脚本、日志和二进制均放仓库外临时目录。

## 第一轮代码与测试组织整理（2026-10-23）

- [x] 按职责拆分原 `layout.go`：视口布局、段落缓存、命中与滚动定位、绘制分别维护。
  合并同类编辑命令，剪贴板与搜索独立成文件；生命周期及样式变化处理回到对应职责。
  SourceView 字段按用途分组，不新增状态对象、公共 API 或 GOUI 改动。
  源码整理提交为 `805096e`；职责入口见 [总设计](DesignSourceView.md#3-包与依赖)。
- [x] 根包测试文件从 55 个归并为 45 个。共享文档观察器、输入法复位替身、模拟排版、
  绘制记录器及原生调用计数与度量辅助设施集中维护；搜索、着色、缓存、编辑命令、
  快捷键和定位用例按领域归位。窗口程序、示例与其他包的路径保持不变。
- [x] 有界分段排版原型改名为 `layout_experiment*_test.go`，仍参与默认测试，保留反例
  和基准，未接入生产控件。使用仓库外临时脚本核对 254 个测试／基准等入口全部保留；
  逐声明比对 Go 语法树，除 SourceView 字段重新分组及三个测试辅助类型重命名外，
  声明与函数体一致，字段名称和类型也保持一致。未删除断言或扩大跳过条件。
- [x] Linux amd64、Go 1.25.8、Pango：整理前后的 `go test -json ./... -count=1`
  均为 416 PASS、0 FAIL、0 SKIP，逐项用例与结果相同；
  `GOWORK=off go test -json ./... -count=1` 同样通过。
  工作区 GOUI 为 `d7280cb08ff08e0ac31ef5e8c87a194f5d440a63`，关闭工作区时使用已发布的
  GOUI v0.3.0。未修改 GOUI 或用户的 `example/temp/`。
- [x] `GOWORK=off go test -race ./... -count=1`、`GOWORK=off go vet ./...` 通过。
  `GOWORK=off CGO_ENABLED=0` 下，Windows amd64 与 macOS arm64 的根包 `go test -c`
  及全仓 `go build ./...` 通过；仅为交叉编译，本轮未执行远端原生运行或窗口验收。
  不以无测试的窗口程序包编译成功代替其场景通过。验证产物保存在仓库外临时目录，
  无新增窗口、剪贴板或系统设置副作用。

## v0.1.0 正式发布（2026-10-23）

- [x] 候选 `fcacbe5e27030494aed0b33d06e9e460c665d36e` 已在 origin/main，
  annotated tag 的远端 peeled SHA 与其一致；未移动既有标签。LICENSE 与 GOUI
  的 MIT 及版权署名逐字节一致。依赖与发布说明已提交，未纳入用户 example/temp。
- [x] 从候选 git archive 再次关闭 workspace 验证，Go 1.25.8 / GOUI v0.3.0：
  Linux 全仓非缓存测试 416 项通过、零失败/跳过，vet 零诊断，模块 verify、
  tidy -diff 及 Linux amd64 / Windows amd64 / macOS arm64 无 cgo 全仓构建通过。
  全部 Go / module 文件与完成 race、两端原生测试的源码快照逐字节一致。
- [x] Mac / CoreText、Windows / DirectWrite 原生根包各 268 项通过、零失败/跳过。
  Mac 原有八项、Windows 原有两项（均含父测试）已修复，未以豁免或修改容差发布。
  片段只保留普通测量值和放置坐标，严格原生比较、源范围、输入预算及原有的
  隐式上下文反例均保留。实际控件没有启用这些有界输入实验。
- [x] 桌面输入、窗口专项及副作用见准备记录。Windows 所需 ASR 规则在授权后
  临时停用，finally 恢复且最终再次核对全部 16 条规则一致；实时防护始终开启。
  本轮独立 X11 / Xfwm4、窗口、专用 Terminal 和传输 HTTP 均已关闭，保留用户会话。
- [x] Draft 的标签、标题、中英文说明和无手工附件范围核对通过；
  [v0.1.0 Release](https://github.com/golang-gui/goui-sourceview/releases/tag/v0.1.0)
  已正式公开、非预发布、Latest。只发布 Go 库与源码示例，不提供二进制 Demo，
  公证及手工附件校验不适用，不创建空 SHA256SUMS。
- [x] 仓库外 GOWORK=off / proxy.golang.org 解析到 v0.1.0 及正确候选 SHA；
  无 replace 的消费模块实际下载、tidy、verify、构造 Document / SourceView、
  配置 JSON 语言并运行通过，根包、language、scheme、ui 与 Modern 集成的三目标
  编译通过。消费方解析的 GOUI 为 v0.3.0，下载的 LICENSE 与原件一致。
- [x] 中英文 README 在公开验证后加入 v0.1.0 安装命令；随文档收尾提交，
  标签继续固定在冻结候选。完整日志与双语发布说明归档位置见下节。
- 仍未完整验证真实 IME、混合 DPI 和全部绘制后端/缩放组合；复杂超长段落首次
  原生排版仍可能阻塞。不将测试内原型通过或三目标构建当作这些能力已全面验收。

## v0.1.0 发布准备（2026-10-23）

- [x] go.mod 更新到已发布的 GOUI v0.3.0，移除本机 replace；保留忽略的 go.work
  供双仓开发。干净源码 tidy 同步 cgo v0.1.1、nanovgo v0.0.9，并正确分类
  直接使用的 x/text；同步 go.sum 及示例指南，不修改相邻 GOUI 仓库。
- [x] 增加 [发布流程](Release.md)，按 Go 库及源码示例交付；本次不分发示例二进制，
  签名、公证、手工附件与附件校验文件不适用。
- [x] 初步干净源码验证：Go 1.25.8 / Linux amd64 / Pango，GOWORK=off，
  全包非缓存测试 415 项通过、零失败/跳过；vet 零诊断，三目标全仓构建通过。
- [x] 同源快照 `GOWORK=off CGO_ENABLED=1 go test -race ./... -count=1`
  通过；模块 verify / tidy -diff 通过。没有把未跟踪 example/temp 纳入验证或提交。
- [x] Linux Ubuntu 22.04.5 / Xvnc :85 / Xfwm4 合成开启 / Pango / Software：
  150% 的 frame、experience、extensions、find_appearance、keybindings、folding、
  languages、markup 窗口自动断言通过。completion scroll 在
  1/1.25/1.5/1.75/2 倍的 Modern 亮暗十组通过；1.5 倍另重复六次通过。
  修正了首帧前取样的测试时序，旧入口三次均明确失败，未修改生产弹窗或扩大容差，
  详见 [补全记录](PlanCompletionScrolling.md)。
- [x] 正式 editor 示例由正常桌面输入检查 Linux 软件绘制 1.5 倍及 macOS 默认
  缩放：编辑、补全、查找、右键菜单及窗口调宽高。Mac 另验证真实复制/删除/粘贴、
  撤销/重做、亮暗切换；查找 editor 均显示两个匹配。Mac Integrated 日志确认为
  mode=1、enabled=true、controls=2，示例退出码 0；不分发此验证用二进制。
- [x] Mac completion scroll 和 experience 在桌面 Terminal 启动，均返回 0；
  日志确认 CoreText / OpenGL、scale=1。前者覆盖补全宽度、滚轮、拖动、Reveal、
  留白、焦点与撤销；后者覆盖双/三击、局部选区颜色、菜单、JSON/HTML 补全、
  过期异步结果、配对及原子历史。上述生产路径通过不抵消下面的实验测试失败。
- macOS 15.7.7 / arm64 / CoreText 首次原生根包测试退出 1：259 项通过、
  8 个测试及子项失败，集中在 `TestExplicitContextFragmentProbe` 的四个子项和
  `TestBoundedFragmentProbeMatchesSimpleParagraphs` 的两个子项及各自父测试。
  失败与 [原有记录](PlanRemoteEditingLatency.md#验证命令与未通过项) 一致：
  独立输入片段的纵向坐标/基线或双向几何不等于完整段落。两种实验仅存在于
  `*_test.go`，正式控件未启用，未移除断言、扩大 skip 或改变预期来制造通过。
- Windows 10 19045 / amd64 首次原生测试被阻止：下载尺寸和 SHA256 一致，
  权限含 ReadAndExecute，但两种正常启动方式均被 Defender Exploit Guard
  事件 1121 拦截，规则 ID 为 C1DB55AB-C21A-4637-BB3F-A12568109D35。
  当时保留系统安全策略并停止重复启动；三目标交叉构建不算原生运行通过。
- [x] 维护者确认许可证与 GOUI 一致：LICENSE 逐字节复制 MIT 及同一版权署名，
  中英文 README 补充许可证入口。维护者要求修复 Mac 失败，并明确授权临时关闭
  Defender 完成 Windows 验证；没有把实验失败作为已知限制直接发布。
- [x] 两个实验修正片段放置和近处上下文：占用高度不等于下一行推进，以完整重叠
  行实测基线定位；每步附带上一条已完成的真实源文本行，恢复数字解析上下文。
  输入预算、范围/行/簇/坐标/基线严格断言及隐式上下文反例均保留，未改正式控件
  或 Typography。详见 [修正记录](PlanIncrementalTextLayout.md#分段实验的原生坐标修正2026-10-23)。
- [x] Mac / CoreText 与 Windows / DirectWrite 的最终根包测试各 268 项通过，
  零失败/跳过，原生程序实际退出 0。Linux 全包 race 通过；新增固定行距回归
  不依赖宿主字体，原包测试数为 415，加入后为 416。
- [x] Windows 只临时停用命中的 ASR 规则 C1DB55AB-C21A-4637-BB3F-A12568109D35，
  通过 finally 恢复原值，并核对全部 16 条规则逐项一致；实时防护一直开启。
  真实桌面使用 RDP 1600×900、系统 DPI 96、应用 1.5，验证正常窗口到最大化、
  编辑、Tab 确认补全、真实复制/删除/粘贴、撤销/重做、查找、右键菜单及主题。
  补全 scroll 和 experience 自动断言均返回 0，日志确认 DirectWrite / Direct2D。
  桌面验证及后续原生复测后均恢复防护，无永久排除项。
- [x] annotated tag、Draft、公开 Release、Go proxy 和消费方验证，以及中英文
  README 安装指引均已完成，结果见上方正式发布记录。
- 日志、干净源码、截图、验证程序与双语发布说明草稿保存在
  `/tmp/goui-sourceview-release-v0.1.0-punsevvv`；Mac 专用目录为
  `/private/tmp/sourceview-v010.VebMVy`。Mac、Windows 真实复制验证将剪贴板文本改为
  true，未保留原内容；其余窗口自动测试不访问真实剪贴板。编辑只改内存，未写用户
  文件、修改系统缩放或修改相邻 GOUI。临时安全配置变化已恢复，真实 IME、混合 DPI
  和全部后端组合未验收。
  本轮示例、窗口专项、Mac 专用 Terminal、独立 X11 / Xfwm4 和传输 HTTP 均已关闭，
  保留原有远端连接。此前依赖及窗口验证程序提交后，干净 git archive 再次执行 415 项测试、
  vet、模块校验、tidy -diff 与三目标构建均通过，窗口修正未带来新增包测试失败。

## 编辑器统一外框（2026-10-22）

- [x] SourceView 注册 frame 与滚动条样式，示例和窗口用例显式设置宿主样式。
- [x] 独立 X11 的 TextView / SourceView 双编辑器验证，Basic / Modern 亮暗
  与 1/1.5/2 倍通过；本机包测试、定向 race 与目标交叉构建通过。
- GOUI 需要尚未发布的 `2a0dfef`、`1d3aebd`；发布依赖、既有 150% 补全
  宽度失败及桌面副作用见 [本轮记录](PlanEditorFrame.md)。

## 长段落排版优化（2026-10-20）

已优化共享几何查询与可视行装饰范围。保持完整上下文的分步原生分析、
测量复用和事件循环集成仍待完成，首次长段落自动换行仍可能阻塞窗口。
本轮需要尚未发布的 GOUI 工作区改动，依赖及验证见
[实施记录](PlanIncrementalTextLayout.md)，不以早前 v0.2.0 验证覆盖当前状态。

## 结构化文档编辑体验（2026-10-19）

折叠优先，其次编辑辅助、标记语言和查找增强；编程语言、多光标、通用装饰与语言服务后置。
具体设计见 [折叠](DesignFolding.md)、[编辑辅助](DesignEditorAssistance.md)、[标记语言](DesignMarkup.md)，
实际切片和验证统一见 [本轮实施记录](PlanEditorFeatures.md)。需要 GOUI 新契约时在该记录列出要求并跳过，不阻塞其余实现。

## 自定义语言与 Markdown（2026-10-19）

- [x] 公开不可变语言/扫描契约、自定义样式键与独立词法角色，迁移六种内置语言。
- [x] 统一词边界、多字符配对、换行/注释及有文档身份/修订防护的编辑事务。
- [x] 可取消后台补全、空前缀触发、提供者候选控制、每项范围/光标与附加编辑，薄声明式绑定。
- [x] 完全使用公开 API 的 Integrated / Modern Markdown 编辑器，纯逻辑及窗口验证。
- [x] 本机 test/race/vet、Software 1×/2×、OpenGL 1×，Windows/macOS 示例交叉构建。
- [ ] Windows/macOS 原生窗口、真实 IME/物理快捷键、混合 DPI。
- [x] 可获取 GOUI 依赖的独立构建：已接入 v0.2.0，结果见第 14 节。

具体改动、过程中发现的缺陷、命令及适用条件见 [扩展验证](PlanLanguageExtensions.md)。

## 中英文 README 与示例（2026-10-18）

- [x] 根目录英文 README、`doc/README_CN.md` 聚焦项目展示；运行前置与操作说明集中到示例指南，完整接入代码保留在示例中。
- [x] 示例目录统一为 `example/`，命令式三语言样本各自保留文档历史，两个入口均使用 HeaderBar / Integrated / Modern。
- [x] 本机 Linux / X11 / Xfwm4（合成开启）/ Software 1x 运行；命令式 ChromeInfo 确认 mode=1、enabled=true、controls=1。
- [x] 浅色 JSON、深色 HTML 与浮动替换栏的真实窗口截图位于 `doc/images/`，两份 README 复用；只截取窗口边界。
- [x] 系统输入路径检查三语言切换、主题切换、HTML 搜索 `feature` 两处匹配、编辑后切换保留、撤销及只读；声明式窗口检查 Ctrl+F 搜索 `editor` 一处匹配。
- [x] `go test ./...`、`go vet ./...`；初版 README 的 Go 程序构建和本地链接/图片检查通过；两个示例均以 CGO_ENABLED=0 构建 Linux amd64、Windows amd64、macOS arm64 通过。

GOUI 使用 `903daf8`，未修改其工作副本。截图环境为本机 Ubuntu 22.04.5 / Go 1.25.8 / Pango；
Windows/macOS 本轮仅交叉构建，未进行原生运行。真实 IME、系统保留快捷键和混合 DPI 未验收。
`GOWORK=off go test ./...` 仍在既有 ApplyBatch / BatchOptions 依赖处失败。
示例只修改内存，未改写剪贴板或系统设置；完成后关闭了本次启动的窗口。

## 中大文件功能验证（2026-10-18）

- [x] 独立常规 JSON/XML/HTML 样本及完整内容、导航、编辑、搜索替换和历史验证程序。
- [x] 首/中/尾原生语法色、共享视图、只读、重新挂载及顶部锚点断言。
- [x] Linux 十组规模/后端/缩放配置执行完成并记录失败；本机 test/race/vet、Windows/macOS 包测试及构建通过。
- [x] 冷定位保留逻辑请求、测量目标附近行、按宿主偏移确认完成；原十组窗口配置各 53 步零失败。
- [ ] Windows/macOS 中大文件真实窗口、真实 IME、分数/混合 DPI。

本阶段资源占用和性能优化后置；通过、失败及验证范围见 [中大文件验证](PlanLargeFiles.md)。

## 菜单与查找栏多语言（2026-10-18）

- [x] 本模块界面资源集中维护，编辑菜单及查找栏提示、名称和计数补齐八语言。
- [x] 旧版复现、地区匹配/英语回退、计数格式和诊断保留的包测试。
- [x] 展开菜单实时翻译、状态与焦点保留、长文本、窄宽度、卸载重挂窗口断言。
- [x] 本机 test/race/vet；Linux Software 1x/2x、OpenGL 1x；Windows/macOS 原生包测试与窗口构建。
- [ ] 母语校对、Windows/macOS 桌面、真实输入/IME、分数与混合 DPI。

范围、提交、命令及发布限制见 [多语言验收](PlanLocalization.md)。

## 代码选区与语法色（2026-10-17）

- [x] 默认保留语法前景，活动/非活动选区使用真实透明背景；保留显式统一前景选项。
- [x] 隔离根样式前景继承，规范化空选区和透明前景，保留原生回调重入保护。
- [x] 旧版复现、样式/缓存回归、三语言 × 三主题窗口像素与资源释放断言。
- [x] 本机 test/race/vet；Linux Software 1x/2x、OpenGL 1x；Windows/macOS 原生包测试与窗口构建。
- [ ] Windows/macOS 实际桌面、物理输入/IME、分数与混合 DPI。
- [x] 包含所需 GOUI API 的可获取版本及关闭工作区的独立构建：GOUI v0.2.0，见第 14 节。

范围、提交、命令与验证边界见 [代码选区验收](PlanSelection.md)。

## Basic / Modern 样式接入（2026-10-17）

- [x] GOUI 两个主题各自 Register、确定规则组合与 GUI 默认缓存延迟构造。
- [x] 根包自动登记 Basic / Modern；代码、FindBar 和补全遵循当前样式。
- [x] Scheme 限于代码色；移除控件内部固定样式表与自动配色设置订阅。
- [x] 样式覆盖、并发构造、原生资源与回调重入回归；示例统一使用 Modern。
- [x] 两仓本机测试、相关 race；Linux Software 1x/2x、OpenGL 1x 与 18 pt 字体窗口验收。
- [x] Windows/macOS 原生包测试、GOUI 受影响包测试与窗口程序构建。
- [ ] Windows/macOS 桌面外观、真实 IME、分数/混合 DPI。
- [x] 依赖包含所需 GOUI API 的可获取发行版后通过关闭工作区的独立构建：GOUI v0.2.0，见第 14 节。

范围、提交、命令及结果见 [样式接入验收](PlanStyles.md)。

## 查找替换浮层外观（2026-10-17）

- [x] 右上角 Overlay、单行查找/二行替换、矢量图标、输入内开关与窄宽度布局。
- [x] 独立配色、显式子树样式与局部阴影，更新两个示例及原有生命周期窗口验证。
- [x] 新增外观断言、旧版复现、亮暗并列截图和实际 WM 缩窄检查。
- [x] 本机包/race/vet、Software 1x/2x、OpenGL 1x；Windows/macOS 原生包测试及窗口程序构建。
- [ ] Windows/macOS 实际桌面外观、真实 IME、分数/混合 DPI。

改动、依赖提交、通过/失败命令与验证边界见 [浮层验收](PlanFindBarAppearance.md)。

## 编辑快捷键与可选查找栏（2026-10-17）

- [x] 常用编辑/导航组合键、平台修饰键、词边界、撤销和共享文档回归。
- [x] 独立命令式 FindBar、按需打开、输入/选项/计数/替换、挂载和失效处理。
- [x] 薄声明式目标接入、重建查询保留、两个示例更新。
- [x] 本机全包、race、vet，Software 1x/2x、OpenGL 1x 窗口；Windows/macOS 原生包测试与构建。
- [ ] 远端真实桌面、物理按键/IME、分数及混合 DPI。
- [ ] 程序化跨行查询的弱装饰与核心序列进一步统一，多行查询输入等按专题推进。

实现、回归证据与平台边界见 [查找栏和快捷键验收](PlanFindBar.md)。

## 逻辑行编辑（2026-10-16）

- [x] 移动、复制、删除逻辑行，部分/反向选区、下一行首排除、空行及 EOF 处理。
- [x] 原子历史、共享视图映射、32 MiB 插入预算、模式与回调重入检查。
- [x] 平台快捷键、菜单及可用状态，同步更新 API、设计和说明。
- [x] 本机全包、race、vet，Software 1x/2x、OpenGL 1x 窗口和 Windows/macOS 包验证。
- [x] 复现并修正销毁后公共编辑入口仍可修改共享文档的问题。
- [ ] Windows/macOS 实际桌面快捷键/菜单、真实 IME 及混合 DPI。

实现、分步提交与验证边界见 [行编辑验收](PlanLineEditing.md)。

## 补全列表视觉调整（2026-10-16）

- [x] 独立亮暗面板配色、名称/说明分列、前缀强调、Cluster 边界省略和词首定位。
- [x] 稳定尺寸、完整可见行、滚动位置提示，修正留白区域误接受候选。
- [x] 几何/文字颜色/Unicode/资源/取消回归，本机全包、race、vet 与 Windows/macOS 原生包测试。
- [x] 独立 X11 的 Software 1x/2x、OpenGL 1x 窗口输入及真实截图、颜色断言。
- [ ] Windows/macOS 补全面板实际桌面、分数缩放与更多字体矩阵。

实现、命令、证据及发布限制见 [补全视觉验收](PlanCompletionAppearance.md)。

## 括号提示视觉调整（2026-10-16）

- [x] 独立亮暗配色、淡底与 1 DIP 内缩边框，仅显示已确认配对。
- [x] 几何/层次/透明/共享 Cluster 回归，本机全包、race、vet 与 Windows/macOS 包测试。
- [x] 独立 X11 的 Software 1x/2x、OpenGL 1x 真实截图与颜色断言。
- [ ] Windows/macOS 新边框窗口、分数缩放与字体矩阵。

改动、命令、证据及发布限制见 [括号视觉验收](PlanBracketAppearance.md)。

## 编辑体验后续切片（2026-10-16）

- [x] 修复双击松开缩回 caret、词尾后半部误命中；加入三击和按词正反拖选。
- [x] 通过原生局部选区前景回归，补充窗口焦点/菜单活动配色失效处理。
- [x] 编辑菜单、权限与历史、通用菜单键盘导航。
- [x] JSON/XML/HTML 语言名称与附近文档词补全、提供者、弹窗、取消及重入隔离。
- [x] 括号闭合/跳过/包裹/成对删除、空括号缩进和词法匹配装饰。
- [x] ui 薄选项、本机三种 painter/scale 窗口组合、Windows/macOS 原生逻辑/排版验证。
- [x] 两仓按职责与功能分别提交，保留无关工作副本改动；未推送。
- [ ] Windows/macOS 新弹窗桌面、真实 IME、规模及独立发布验收。

具体版本、命令、通过/失败/未执行与边界见 [编辑体验验收](PlanEditorExperience.md)。

## 1. 依赖与切片顺序

```mermaid
flowchart TD
    M0["M0：验证公开接入与原型测量"] --> M1["M1：文档 / 行索引 / 命令核心"]
    M0 --> G["GOUI G1 / G2 / G3：分别实现与发布"]
    M1 --> M2["M2：独立可编辑控件"]
    M1 --> M3["M3：三语言扫描与增量"]
    M2 --> M4["M4：代码交互与呈现集成"]
    M3 --> M4
    G --> M4
    M4 --> M5["M5：声明式、示例与验收"]
```

这是工作依赖图，不要求使用并行代理。GOUI 的每项扩展分别验证；
不把给 TextView 加装饰入口放在任何阶段。

## 2. M0：能力核验与风险原型

- [x] 以实际依赖版本核对 Widget、IME、Scrollable、typography 与 frame 的公开契约。
- [x] 用外部类型嵌入 WidgetBase 的最小原型验证焦点、输入、排版、滚动、快照及 mount/unmount。
- [x] 验证固定行号侧栏的坐标和 reveal 公式，不先引入自有滚动宿主。
- [ ] 验证顶部锚点恢复与宿主 ScrollIntoView/范围钳制的相容性。
- [x] 验证 AcceptsTab、只读及 Escape 后一次 Tab 放行确实进入 GOUI 默认焦点遍历。
- [ ] 测量常规与超长行 native shaping/命中开销，确认首版 profile 的风险边界。
- [x] 验证 token/选择前景变化的三端原生度量及 Geometry 复用条件；已测样本与边界见 [着色缓存验收](PlanColorCaching.md)。
- [ ] 为 G1/G2/G3 各自保留最小复现和接口评审说明，确认依赖版本策略。

产物：真实 API 使用证据、基线测量与具体扩展切片；原型资源放临时或专门验证位置，
不把私有 TextView 实现复制成正式起点。
退出：明确能直接使用的能力、阻塞验收的通用缺口和不可承诺的规模，不留下伪造 API。

## 3. GOUI 通用扩展

详细契约见 [DesignGOUIIntegration](DesignGOUIIntegration.md)。

| 项 | 阻塞的交付 | 独立验收 |
| --- | --- | --- |
| G1 ApplyBatch / 历史前后选区 | 多行缩进、反缩进、ReplaceAll 的一次撤销 | 原子性、UTF-8、通知/修订、历史与重入 |
| G2 typography TabWidth | 用户可配置 Tab 宽度 | 三后端度量、范围、命中、RTL/折行与默认兼容 |
| G3 Clipboard 结果 | 失败安全的 Cut 和可解释的读写错误 | 原生失败、空/无文本、同步回调、旧调用点迁移 |

- [x] 按 GOUI 的 AGENTS 分别实现并验证 G1/G2/G3，记录实际接口及拆分提交，不混入源码领域依赖。
- [x] 两仓本地 workspace 联调与 Windows/macOS 原生专项结果分别记录。
- [x] 发布包含通用扩展和当前修正的可获取版本，更新依赖并通过 GOWORK=off 独立验证：GOUI v0.2.0，见第 14 节。

G 项没有完成前，相关 SourceView 功能可以开发或局部测试，但不能标记对应验收已通过。

## 4. M1：文档和编辑算法

- [x] 建模块、首批纯逻辑包和 testdata，保持实际可获取的 GOUI 依赖。
- [x] Document 对 Model 的组合、语言 epoch、挂载期订阅与复用策略。
- [x] lineStore 稳定身份、旧 byte 索引、按序 Change 映射和 Reset。
- [x] EditPlan、简单输入/删除、选区映射、历史分组与重入校验。
- [x] 基础缩进和线性字面量搜索计划；G1 未到位时先断言计划，不假装已原子提交。
- [x] 朴素参考与确定性随机编辑断言。

退出：纯逻辑测试不需要桌面；byte/line/选区/修订与独立预期一致，
跨行编辑不会让行索引和模型脱节。

## 5. M2：独立编辑 Widget

- [x] 叶子 SourceView、IMClient、Scrollable 与可见布局。
- [x] 普通文本排版、Geometry、HeightIndex、视口与 native cache。
- [x] 光标导航、鼠标选择、手势取消、焦点与挂载期资源。
- [ ] IME 投影、候选框、提交与取消；不依赖 TextView 输入控制器。
- [x] 剪贴板 pending 身份、基本 Undo/Redo、只读。
- [x] 语义快照包含有界可见原文和独立 preedit。

退出：无高亮的独立编辑器已可在真实窗口完成输入、选择、滚动和 IME；
逻辑回归、native 资源释放及首个桌面场景有记录。

## 6. M3：JSON / XML / HTML 与增量

- [x] 内置 language 元数据、Kind、三种独立扫描状态和 Scheme 映射。
- [x] 手写 token/状态样本、非法与不完整输入、分片边界。
- [x] 工作片段、预算、行末状态、dirty 区间与收敛。
- [x] 插删行对齐、语言切换、同文档多视图和 token LRU。
- [x] 冷定位 Plain 降级、任务代次、最后视图卸载停止驱动。
- [x] 三语言全部进入演示与编辑回归，HTML 不作为 XML 的别名交付。

退出：手写独立语义预期及增量对照通过；普通局部编辑不扫无关全文，
错误/未知区域不会破坏输入。

## 7. M4：完整首版集成

- [x] G1/G2/G3 实际版本接入并运行本机回归：GOUI v0.2.0；未完成的原生矩阵按专题保留。
- [ ] 行号、横向固定侧栏、折行、Tab、锚定与 reveal。
- [x] 多行缩进/反缩进、换行缩进、查找替换及一次撤销。
- [x] 亮暗、选区/搜索/当前行叠加、caret 与投影样式。
- [ ] 常规规模和极端样本，记录性能目标、资源峰值与残余限制。

退出：所有首版功能有对应测试与可观察结果；“暂缺通用扩展”的项目不能留作隐含已完成。

## 8. M5：声明式、示例与发布验证

- [x] 薄 WidgetView、稳定 Document、可选配置恢复与单份信号连接。
- [x] 挂载/卸载/文档替换时的 OnChange/OnSelection/OnError 正确管理。
- [x] 示例包含三种必需语言、可编辑与只读、行号、主题及查询。
- [x] tests/window 各主题入口注释与逐项预期。
- [ ] go test、相关 race、独立依赖与目标编译。
- [ ] Linux/Windows/macOS 关键输入、IME、Tab、剪贴板与缩放验收。
- [ ] 同步使用文档、已知限制及版本兼容；不把编译写成原生验收。

退出：能从设计链接找到 API、示例、测试与真实结果；发布所用依赖可获取。
某平台未验收时如实标注，不擅自改变三语言与可编辑的首版定位。

## 9. 实施状态说明

上面的勾选表示相关代码及已记录的验证已落地，不代表专题中的全部平台矩阵通过。
IME 投影、G1/G2/G3 三后端实现及顶部锚点已有代码；它们各自尚未完成的原生矩阵保持未勾选。
G1/G2/G3 已随 GOUI v0.2.0 发布并通过本机独立依赖验证；历史失败仍保留在 Implementation，各平台尚未完成的原生验收不受此项影响。

## 10. 设计交付

- [x] 明确独立控件、Document/视图所有权及公共 API 草案。
- [x] 细化命令、历史、IME、剪贴板、搜索及声明式绑定。
- [x] 细化三语言扫描、行身份、增量传播与预算。
- [x] 细化排版、Tab、滚动、固定侧栏、装饰与资源。
- [x] 记录已核对的 GOUI 源码及 G1/G2/G3 通用扩展提案。
- [x] 建立测试矩阵、初始性能目标及后续切片门槛。
- 文档检查结果在本轮交付说明中报告；以上勾选不表示任何实现或运行验收完成。

## 11. 着色缓存与度量稳定性（2026-10-16）

- [x] 先用回归复现配色/选区重建 native layout 和语言切换改写 LineID。
- [x] 分离着色状态与排版身份，完整覆盖旧前景；缓存初始索引转接、语言切换及重入资源释放。
- [x] 三端实际验证度量稳定、独立颜色预期位图、资源隔离与释放；DirectWrite 旧范围回收另在 GOUI 修正并复现前后差异。
- [x] Linux Software 1x/2x、OpenGL 1x 的正常焦点/选区重着色断言及原有编辑窗口断言通过。
- [x] 本机全仓/race/vet、远端全仓、目标编译及同环境前后计数/基准，见 [验收记录](PlanColorCaching.md)。
- [ ] 常规大文件、超长行 shaping、真实 IME 与跨屏矩阵仍按原计划推进；本切片不将这些目标标为通过。


## 12. TOML、YAML、Shell（2026-10-19）

- [x] 三种语言的有状态高亮、识别、基础补全与引用配对。
- [x] 分片、超长键/数字/delimiter、增量恢复、畸形语法及 Unicode 字符范围边界回归。
- [x] 原创示例、双语 README 语言列表及具体设计同步。
- 原生排版、窗口矩阵、独立依赖结果与未验证项见 [验收记录](PlanLanguages.md)。

## 13. 应用开发 Skill（2026-10-19）

- [x] 在本仓库维护 `skills/goui-sourceview-app`，入口按需加载应用接入、语言与补全定制两份参考；覆盖命令式/声明式组合、文档、主题、公开扩展及线程/字节坐标契约。
- [x] 增加独立安装说明及双语 README 入口；GOUI 的双语 README 和 goui-app 只链接本仓库，不复制技能。安装与应用 Go 依赖升级分开。
- [x] 修正 example/README 的 GOUI 前置提交为 `1ada17e` 或具备相同 API 的后续版本，纳入已使用的 TextInput Placeholder。
- [x] 两份技能入口通过 skill-creator 的 quick_validate；Markdown 本地路径、技能内部引用、代码块和图片路径检查通过。新增远端技能链接按本地目标核对，提交尚未推送时不宣称在线可用。
- [x] 从参考文档提取的完整应用编译通过；定制包测试验证词边界/内置定义隔离、语言绑定、补全过滤和取消。样例与临时测试均在仓库外，未安装个人技能。
- [x] Linux amd64 / Go 1.25.8：本仓库 `go test ./...` 工作区验证通过（GOUI `136e775`，SourceView 基线 `1cc09d7`）；GOUI `GOWORK=off go test ./...` 在独立 X11/Xvnc/Xfwm4 测试桌面通过。首次测试桌面进程退出导致 GOUI 无法连接显示，保持服务存活后重跑通过；未修改断言或 skip。
- 独立验证 `GOWORK=off go test ./...` 仍因声明的 GOUI v0.1.1 缺少 `textedit.Model.ApplyBatch` / `BatchOptions` 构建失败；本次为文档和技能改动，未发布或升级依赖。
- 本次未做跨平台窗口体验、IME 或技能工具的实际安装验收；GOUI 既有测试的窗口/图片副作用限定在测试桌面及原有输出路径，不代表新增示例的桌面行为已验收。

## 14. GOUI v0.2.0 发布版依赖（2026-10-19）

- [x] 从模块代理获取并校验 GOUI v0.2.0，模块来源为官方仓库的 `798a523a5e231ecfc163b8d375c797cd826d2f6a`。该版本包含批量编辑、Tab、剪贴板、样式注册及 TextInput Placeholder 等已使用接口；Go 1.24 要求、MIT 许可及其余选中依赖版本保持不变。
- [x] go.mod / go.sum 直接声明并记录 v0.2.0，`GOWORK=off go mod verify` 通过，`GOWORK=off go mod tidy -diff` 无差异；不需要 replace 或相邻 GOUI 检出。
- [x] 本机被忽略的 go.work 移除 `../goui`，仅保留本模块；普通和 `GOWORK=off` 的 `go list -m -json github.com/golang-gui/goui` 均选中模块缓存中的 v0.2.0，未使用本地替换。此次代理下载重试仅对单条命令设置 GOPROXY，未修改全局 Go 环境。
- [x] 示例环境说明和应用开发 Skill 改为正常模块依赖；接入设计及本计划更新当前发布状态，早期按日期记录的依赖失败保持原样。
- [x] Linux amd64 / Go 1.25.8 / Pango：`GOWORK=off go test ./...` 与普通 `go test ./...` 全仓通过，原 v0.1.1 缺少 ApplyBatch / BatchOptions 的独立构建阻塞已解除。
- [x] `GOWORK=off CGO_ENABLED=0 go build ./...` 在 Linux amd64、Windows amd64、macOS arm64 三个目标通过，包含全部示例与窗口验证程序；技能格式和文档链接/锚点/围栏检查通过。
- 本轮只修改 SourceView 的依赖与文档，没有修改 GOUI 或新增控件行为；Windows/macOS 仅交叉构建，未做新窗口、真实 IME、剪贴板或混合 DPI 操作验收，不将这些项目计为通过。


## 2026-10-24 空白字符显示

- 增加 Boundary 模式，支持 NBSP、窄 NBSP 和全角空格；保留已有模式枚举值及默认关闭。
- 复用已测量字符几何，按帧预算构建块索引，水平/垂直视口过滤；逻辑行边界、半开选区、CRLF/EOF 和未覆盖 IME 段落分别验证。
- 在独立工作树（基线 743a8eb，GOUI v0.3.0）实现，保留主工作区既有长段落分页改动及未跟踪验证程序。
- `GOWORK=off go test ./... -count=1` 通过；初次回归编译时误用了 Projection 方法名，改为公开 Update；IME 回归将选区设置移至创建投影前，避免 SetSelection 正常取消投影。所有既有断言保留。
- Basic/Modern 增加 selected-whitespace；声明式省略 WhitespaceMode/ShowLineEndings 保留当前视图值，显式 None/false 可关闭。example/editor 的 View 菜单每次打开读取 getter，使用普通 Menu/Popover，不增加默认快捷键。
- Linux amd64 / Go 1.25.8 / Pango，独立 GOUI v0.3.0：`GOWORK=off go test ./... -count=1` 全仓通过，基线 460 项，本次 469 项，无测试失败或跳过；`go test -race ./...` 和 `go vet ./...` 通过。新增断言包含片段逻辑边界与公开 Geometry 适配，未删改既有断言。
- 独立 X11（Xvnc 24-bit、Xfwm4 compositor）/ Software：assistance 窗口在 Basic 1x、Modern Light 1.5x、Modern Dark 2x 通过普通 Window.DispatchEvent 选择、逐测量单元像素差异、CRLF/EOF、GoTo/导航/撤销断言。首次像素比较包含闪烁光标导致差异，按明确采样边界排除光标后通过；未放宽抗锯齿容差。
- 1.5x 示例通过 XTest 鼠标打开 View、选择 Boundary、重新打开检查当前勾选，以及观察特殊空格与 RTL Tab 箭头。截图仅作观察，窗口像素断言以 assistance 程序为准。
- 工作区联调使用相邻 GOUI `5f30e52` 加其现有未提交 ParagraphLayout 等改动；本仓 `go test ./...` 通过。分页集成仅在既有未提交 layout_long.go 增加装饰适配调用，保持与分页工作同一提交边界。本次不提交该草稿或其他用户改动。
- 临时窗口程序用 120001 字节正文（40000 空格 + x + 80000 空格，另有 CRLF），在 1.5x 横向滚至 600000 DIP，断言 All 的可见标记、前段 Trailing 无标记、尾段 Trailing 与 All 一致；输出 PASS。程序及图片均在仓库外；这是正确性验证，不作性能提升结论。
- Windows amd64、macOS arm64：`GOWORK=off CGO_ENABLED=0 go build ./...` 交叉构建通过，未执行原生桌面。物理 IME、跨屏 DPI、GPU 后端未在本轮验收；未将交叉构建等同平台运行。
- 未修改 GOUI、go.mod 或全局 Go 配置。桌面副作用仅限独立测试显示，结束后关闭本次应用及显示服务。


## 2026-10-24 超长行 End 光标显露修正

- SourceView 基线 `094d46b`，GOUI 基线 `69c8d99`，两仓现有 go.work 联调。原始 `/data/xuyang8/temp/test.json` 为 184500131 字节，仅只读使用；example/temp 未修改。
- 在独立 Xvnc/Xfwm4/Software/Pango 桌面复现：End 已将选区置为 184500131，但右侧尾部和光标被裁掉。新增纯逻辑回归用 27000003 个确定 10-DIP 字符，在 400-DIP 视口发现实际光标 X=420，直接复现需左移三次的舍入缺陷。
- 显露完成条件改用局部矩形；全局请求用高精度边界与残差宽高保守转换。ContentSize 的既有边距向外转换；配套 GOUI ScrollView 先高精度运算再定向转换滚动值及最大范围。未修改 typography 或新增公共 API。
- 新增 `tests/window/editor/paragraph -file FILE -nowrap -verify-end`：专用光标颜色、正常 Window.DispatchEvent、每步字节选区及 RenderWidget 光标像素断言，检查 End、三次 Left、三次 Right，以及最大化和恢复。仅适用于尾部至少三个 ASCII 字符的单行样本；像素识别允许原有抗锯齿覆盖，要求离右边缘至少 2 DIP，不使用字体金图。
- 旧版使用 Go build overlay 指向两仓 HEAD 的生产文件，保留新回归不改工作区源码；同一程序在 allocation=0/step=0 等待 20 秒后失败：光标字节位置正确但没有可见光标像素。修复后原文件在应用缩放 1x、1.5x、2x 均通过全部 21 次光标像素/位置检查及原生窗口状态变化。测试中的 RenderWidget 属于主动观察，心跳不作为编辑性能前后对照。
- Linux amd64 / Go 1.25.8：本仓 `go test ./...`、`go test -race ./...`、`go vet ./...` 通过；最终补充侧栏开关与不同宽度回归及针对性 race 通过。GOUI `go test ./... -p 1 -timeout 120s` 在同一独立桌面通过，ScrollView 专项及 vet 通过。
- Windows amd64、macOS arm64 的 `CGO_ENABLED=0 go build ./...`（工作区）通过，未执行远端原生桌面或混合 DPI。未做物理 IME 验收。
- `GOWORK=off go test . -run '^TestLongHorizontalEndRevealsCaretImmediately$' -count=1` 构建失败：已声明 GOUI v0.3.0 缺少基线已经依赖的 ParagraphLayout、ParagraphGeometry、HeightIndex.Top64、Projection.Slice；保持 go.mod 不变，不将联调通过表述为独立发布验证通过。
- 首次目标排版尚未准备好时，快速连续方向键仍可能使用旧视区的几何，另作导航调度问题记录；本次修正已准备几何的显露精度，不将这一既有调度问题标为已解决。
- 图片、日志、overlay、可执行文件均在仓库外；既有 GOUI 图片未新增或改变。验证结束关闭本次独立桌面及应用，不提交其他用户文件。

## 2026-10-25 空白标记形状

- SourceView 基线 `4b7623e`，本地工作区 GOUI `2603a67`；只修改 SourceView。空格改用等半径 FillEllipse，半径为空格宽度的 1/7，测量单元垂直居中；Tab 改为单个短箭头填充路径并保留 RTL 镜像，特殊空格同步字体比例。
- 新增绘制原语、圆形中心/比例、合并 cluster 与 Tab 路径回归。修改前，两项新逻辑用例均失败；独立 X11/Xvnc/Xfwm4、OpenGL 1x 的新窗口断言复现 `whitespace is not round: 4x1`，与用户截图一致。旧代码及新断言不改工作区生产文件，通过临时二进制保留对照。
- `go test ./...` 通过。窗口形状、选区、CRLF/EOF 及原有导航检查在 Software Basic 1x、OpenGL Modern Light 1x/1.5x、Dark 2x 通过。像素采样排除单元边界，避免 ceil 将相邻 Tab 混入，圆形宽高及中心允许误差仍为 1 物理像素，没有放宽旧断言。
- 后端名称通过仓库外 Go build overlay 在 GOUI 已有 NewPainter 调用后输出公开 Painter.Name，仅作诊断，无行为变化；四组结果均核对实际后端，未接受静默回退。RenderWidget 使用该窗口的实际 Painter；桌面实际截图及最终颜色验收在配色切片补充。
- `GOWORK=off go test . -run '^TestAssistancePaintDoesNotChangeGeometry$' -count=1` 在修改前即构建失败：GOUI v0.3.0 缺少已被主分支使用的 ParagraphLayout、ParagraphGeometry、HeightIndex.Top64、Projection.Slice。此次不修改依赖或把工作区通过视为独立依赖通过。

## 2026-10-25 空白标记配色与最终验收

- Basic/Modern 普通与选中标记默认同色，亮背景 `#33333333`、暗背景 `#E3E4E229`，参考 Monaco 的 editorWhitespace.foreground。保留两个可独立覆盖的 part；显式 Scheme 使用代码背景决定的相同默认色。测试按独立 RGBA 常量断言，并检查覆盖及选区不重建布局。
- Linux amd64 / Go 1.25.8 / Pango / Xvnc 24-bit + Xfwm4 compositor：Software 与实际 OpenGL（Mesa 23.2.1 llvmpipe，非硬件加速）分别在 1x/1.5x/2x × Basic/Modern Light/Modern Dark 的 18 组场景通过；另有两后端各一组 9pt、一组 18pt，共 22 组形状、选区、模式、原文/输出与原有编辑辅助断言全部通过。没有将 Mesa 软件执行 OpenGL 说成 GPU 硬件验收。
- 实际 OpenGL 1x 的 example/editor 经 XTest 鼠标打开 View 并选择 All；桌面捕获前后对照，在第二行前导区的四个独立标记得到 3×3、4×3、4×3、4×3 像素包围盒（包含抗锯齿），无旧版 4×1 扁条。另经真实 Ctrl+A 观察选中效果，正常 Alt+F4 退出。未接 DevServer，未改剪贴板或系统设置，图片只存仓库外。
- `go test ./...`、`go test -race ./...`、`go vet ./...` 通过；Windows amd64、macOS arm64 的 `CGO_ENABLED=0 go build ./...` 工作区交叉构建通过。未执行远端原生桌面、Windows Direct2D 或 macOS 原生运行，也未验收物理 IME/跨屏。
- `GOWORK=off go test ./...` 仍因修改前已存在的 GOUI v0.3.0 接口缺失失败（ParagraphLayout、ParagraphGeometry、HeightIndex.Top64、Projection.Slice），没有更新依赖或修改 GOUI。用户未跟踪的 example/temp 保留。

## 2026-10-25 声明式类型入口

- 在 ui/types.go 集中补齐 SourceView 配置、文档/换行、折叠数据、补全、搜索、通用文本值及 KeyGesture 的类型别名；完整转发 44 个命令常量以及 Wrap/Whitespace/LineEnding 常量。声明式公开方法和回调使用本包类型名称，保留原类型身份与全部既有协调行为。
- 增加文档构造、换行检测、默认快捷键及三种补全函数的薄转发；不增加可变函数变量或另一套模型/状态。示例与应用技能的声明式代码统一使用 sourceui，通用按键使用 GOUI ui；语言、配色仍使用各自资源包。
- 现有绑定测试改用这些 UI 名称，原有断言保留。仓库外消费程序仅导入 SourceView ui、GOUI ui 与标准库，构造文档/配置/回调/补全/快捷键并执行通过，另断言模型共享、CRLF 检测与默认快捷键表相互独立。
- Linux amd64 / Go 1.25.8，SourceView 基线 bea900d；相邻 GOUI 检出在验证期间更新至 fd86a2e，使用本地工作区复核：go test ./...、go vet ./...、声明式示例与从技能提取的完整 main 构建通过；skill-creator quick_validate 通过。Windows amd64、macOS arm64 的 CGO_ENABLED=0 go build ./... 交叉构建通过。
- GOWORK=off go test ./... 仍因主分支既有 GOUI v0.3.0 接口缺失失败（ParagraphLayout、ParagraphGeometry、HeightIndex.Top64、Projection.Slice）。本轮未修改 GOUI 或模块依赖；未运行新的窗口/输入验收，不把构建通过视为平台原生验收。用户 example/temp 保留。
