# GOUI 更新适配与缺口复核

2026-11-25；SourceView 实现前基线 `53b105a`，分支 `feature/goui-shared-popover`。
GOUI 核对到已提交的 `b2543994430be446bec82264333afe7e6497ce8e`。
对应[集成设计第 14 节](DesignGOUIIntegration.md#14-goui-本地更新与可解析依赖2026-11-25)与
[能力差距](DesignCapabilityGaps.md)。本记录不授权恢复暂缓的编辑功能或发布新版本。

## 范围与版本

- 本轮只提交 SourceView 仓库，未修改 GOUI。GOUI 工作区中未提交的绘制设计讨论的是未来方向，
  没有新的场景图公开契约，不据此重写编辑器绘制。
- 公开代理已成功解析并下载 `github.com/golang-gui/goui v0.8.2-0.20261125020825-b2543994430b`，
  对应上述 HEAD；这是可获取的伪版本，不代表正式 v0.8.2 已发布。
  go.mod/go.sum 同步该版本及其 NanoVG v0.0.16，保留 Go 1.24，无机器专属 replace。
  NanoVG 仍为 GOUI 的间接依赖，Go 要求为 1.24、许可证为 zlib（LICENSE.txt 的来源与通知条款保留）；
  不在 SourceView API 暴露其类型，也未引入新的字体或图片分发资源。
- 正式 GOUI v0.8.1（`a8c1dbde75abc6a0317e75126af0265767192e85`）已包含 SharedPopover
  和 RefreshInputMethod。当前检出的独立依赖阻塞已解除；此前
  [SharedPopover](PlanGOUISharedPopover.md)和[调宽呈现](PlanResizePresentation.md)记录中的失败
  是当时事实，原样保留。已发布 SourceView v0.6.0 的 GOUI v0.8.0 基线也不改写。
- 本地 go.work 仅用于联调，不提交、不修改全局 Go 环境；独立模块验证明确使用 GOWORK=off。

## 契约检查与实现

| GOUI 变更 | SourceView 处理 |
| --- | --- |
| `2615dbc9` 聚焦输入策略刷新 | 复用既有配套分支 `fix/ime-context-refresh` 的 `7695230` / `d017aaa`：SetReadOnly 调用公开 RefreshInputMethod，回调后检查销毁；补 F4–F7 原生键入检查，不切换焦点补偿 |
| `8ce2a92b` 新 SetScrollX/Y 取消旧 Reveal | 沿用 ScrollView 的滚动意图顺序；检查视图状态、远处 caret、指针与正文锚点，不增加 GOUI 内部偏移补偿 |
| `9abf5001` 分隔条扩展抓取区参与手势竞争 | 无需增加 SourceView 手势系统；保留分栏调宽、滚动条与选择的独立程序 |
| `2c71a8e4` Software 图片采样，`865f4508` 分数 clip，`74cf0eef` 样式共同轮廓 | 两处 recordingPainter 补齐固定 1x、恒等变换下的 SnapRect，按边缘取整；不改正文几何或放宽像素断言 |
| `cde94623` / `0d78bcc1` Direct2D 曲线 | 不加 SourceView 平台补偿；本轮仅交叉编译，原生 Direct2D 待验 |
| `0e294d97` 每个实际 Surface / Popover 独立缓存子共享浮层 | 增加外层普通 Popover 内 SourceView 的补全、接受、菜单、缓存隔离与过期目标回归 |
| `7038f37d` / `f6d74779` 菜单关闭后再验证并执行所选动作 | 原有生产菜单会话校验与正常输入路径通过回归，无需扩大重构 |
| `0a507e8a` 文件扩展名契约，`b2543994` Portal 关闭 | 确认 Extensions 不带点或通配符；宿主文件读写不进入编辑 API |
| Command checked、MenuBar/级联菜单、外部滚动条、ui.Target/CommandScope、NoKeepRunning | 属于宿主组合能力，不自动加到 SourceView 公共 API 或示例交互中 |

新增嵌套回归通过普通 PointerDown/Up 聚焦外层 Popover 中的编辑器，并经公开
DispatchEvent 打开和接受补全、打开和关闭菜单。子共享缓存复用同一个普通 Root，
与窗口共享缓存独立，不替换或关闭外层呈现。Popover.Destroy 仅卸载调用方提供的内容，
所以断言 Root=nil 后可重新加入窗口，最终由 Window.Destroy 销毁控件；不假定未公开的焦点或销毁接口。
该用例不代表浮层原生 IME 已通过。

本地原有未跟踪 `example/temp/main.go` 的旧 FileFilter.Patterns 已按 Extensions 迁移，
只修改该字段以保持用户临时示例可编译；未将整个临时目录纳入提交。
原件备份留在证据目录。原有 `doc/Doing.md` 和 GOUI 工作区修改未动。

README、中英文接入说明、应用 skill、集成/补全设计、能力差距与 Roadmap 同步版本条件，
区分当前开发能力、已发布 v0.6.0 和暂缓功能；未修改发布标签。

## 回归发现与修正

1. 最新 StyledBox 会调用 Painter.SnapRect，原测试替身的嵌入 nil Painter 导致 panic。
   两个包补真实的固定网格行为，原颜色与几何断言保留。
2. 初版嵌套测试误以为 Popover.Destroy 销毁其内容，六组失败；核对公开生命周期后改为
   卸载、复用、窗口最终销毁的严格断言，修正后六组通过。未修改框架实现来迎合错误预期。
3. 首次补全启动漏传 -auto，只输出 READY，两个用例超时退出，不计作通过。
   修正启动参数后 json/corners、navigation、typing 的两后端共六组通过。
4. 原编辑窗口在固定 300 ms 后检查远处 Reveal，出现一次失败、原样重跑通过；
   改为有五秒上限的排版状态等待后检查原有 caret/滚动断言。
5. Software 150% 的文首插入断言发现可见范围从 `{10727 11185}` 跳到 `{33593 34018}`。
   仓库外日志确认：12000 DIP 处的新视口仍 layoutPending，旧锚点却仍指向文末。
   这属于 SourceView 普通锚点失效遗漏，不是 GOUI 的旧 Reveal 再次生效。
   收到不同宿主偏移且无待定位锚点/Reveal 时立即废弃旧锚点，新位置就绪后重新捕获。
   未测量期间的外部编辑保留偏移，不承诺精确显示行不变，也不触发同步补排。
   新增无桌面回归覆盖滚动后立即插入；移除修正的负对照失败，正常版本通过。
   原窗口的稳定视口检查改为排版就绪后执行，仍严格比较字节偏移增量和顶部文字，未放宽断言。
6. 最终矩阵中 Software 150% 外框程序曾在 stage 0 超时；单独复跑又遇到首次视口仍为零的边距断言失败，
   随后两次原样通过。该程序原先在已有的双向滚动条就绪检查之前调用外框几何断言，
   已把断言移到就绪检查之后，保留 30 秒上限及全部边距、像素和拖动断言。
   修正后 Software 150% 连续三次通过，OpenGL 150% 也通过。
   首次超时未单独确证根因，不把并行编译/race 的同时运行推断成已证实原因；原始失败日志保留。

## 验证环境与隔离

Ubuntu 22.04.5 amd64，Go 1.25.8，原生 Pango 排版。本机独立 Xvnc 1920×1440、24-bit X11，
Xfwm4 开启合成；单独 Xauthority、配置与缓存目录。Software / OpenGL，100% / 150%；
frame 程序断言实际 painter 图片类型和 PixelScale，不只依据环境变量。
两仓工作区与关闭工作区的模块构建均运行；GOUI 专项使用 HEAD 的干净归档副本，避免混入用户改动。

未操作现有用户桌面或 Delve，桌面验证未访问用户文档、剪贴板或系统配置。模拟键鼠都走正常
Window/Popover.DispatchEvent；原生键入使用私有 X11 会话的 xdotool。无 DevServer 或编辑动作捷径。
窗口、窗口管理器和 Xvnc 在结束后清理；生成的程序、截图、日志只保留在仓库外临时目录。

## 最终结果

| 检查 | 结果与范围 |
| --- | --- |
| `go test ./...` | 工作区全量通过，最后一次测试包含外框检查修改 |
| `GOWORK=off go test ./...` | 独立依赖全量通过；另一次非缓存 `-json -count=1` 记录 2,380 个测试/子测试通过，0 失败、0 测试跳过；16 个有测试包通过，60 个包无测试，不将其计作测试通过 |
| `GOWORK=off go test -race ./sourceview ./internal/controls ./internal/view ./ui` | 四包通过 |
| `GOWORK=off go vet ./...` | 通过 |
| `GOWORK=off go mod verify`、`GOWORK=off go mod tidy -diff` | 模块校验通过，tidy 无差异 |
| Windows amd64 / macOS arm64，`GOWORK=off CGO_ENABLED=0 GOOS=… GOARCH=… go build ./...` | 全量交叉编译通过；不等于原生运行 |
| GOUI HEAD 干净副本，GUI 输入/共享浮层/菜单/滚动/样式专项 | 相关测试通过；未在用户 GOUI 工作区修改或提交代码 |
| Linux 独立窗口 | 最终覆盖 28 种配置均有通过记录，范围见下；原始失败与修正结果分开保存 |
| Linux 原生 ASCII 键入 | 正向及预期失败负对照均符合预期，范围见下；不是 CJK 验收 |
| 冷滚动后立即编辑回归 | 正常版本通过；仓库外 overlay 仅恢复修正前 layout.go 时，新回归失败 |
| 文档 | 本轮修改文档的本地链接检查通过，git diff --check 通过 |

GOUI 干净副本的具体命令：

```sh
GOWORK=off go test ./gui -run 'Test(RefreshInputMethod|InputMethod|SharedPopover|Menu|Scroll|Styled)' -count=1
```

窗口配置：goui_integration 与 menus 各六组（Software/OpenGL × Modern Light/Dark/Basic，100%）；
frame、view_state、resize_presentation -slow 各两组（两后端，150%）；
completion -auto 的 json -corners / navigation / typing 共六组（两后端，100%）；
editor -auto 四组（两后端 × 100%/150%）。最后的外框程序改动后仅重跑受影响的外框配置，
Software 连续复跑三次；没有将早期 READY、超时或错误生命周期断言的运行算作通过。
合并索引 `verified-final-results.json` 指向每种配置实际通过的日志，初始 `final28-results.json`
仍保留那次超时，不用后来的通过覆盖历史失败。

原生键入由 F4 建立只读初始焦点，F5 在保持焦点时恢复可编辑，经 X11 正常键入 Alpha；
再次只读后输入 BLOCKED，F6 要求文本未变；再次恢复后输入 Omega。最终正向文本恰好增加
10 个 ASCII 字符，Alpha/Omega 各一次、无 BLOCKED，三次焦点检查通过。
负对照从最终源码仅移除 RefreshInputMethod 调用重新构建，同一路径中焦点正确但正文始终未改变，
准确复现原生绑定未恢复。正/负窗口均正常关闭，不使用 CommitText 代替此项。

## 剩余验证与功能边界

- 本轮未进行 Windows/macOS 原生窗口、新依赖下的 Alt/Option 物理输入、真实 CJK 组合输入、
  原生文件对话框和 Direct2D 曲线验收。交叉编译、Linux ASCII 键入与旧 v0.6.0 真机结果均不替代这些项目。
- 嵌套浮层仅验证补全/菜单及生命周期，不声称 GOUI 新增 Popover 原生 IME 支持。
- 保留 [能力差距](DesignCapabilityGaps.md)中暂缓的补全详情、片段、范围装饰等路线；
  大文件首次查询同步路径仍是待测质量项，本轮未测其延迟，也不作性能改进结论。
- 用户临时 example/temp 未纳入版本；当前检出可独立获取依赖，不等于已完成新版本发布验收。

证据目录：`/tmp/sourceview-goui-nov25-uzwy_zr9`，保存初始失败、修正后日志、
正/负对照、模块解析、GOUI 干净源码副本、独立桌面 runner 和临时示例原件。
