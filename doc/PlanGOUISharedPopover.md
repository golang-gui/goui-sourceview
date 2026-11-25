# 本地 GOUI SharedPopover 适配

日期：2026-11-17。按用户要求重新核对最新提交，完成本地 SharedPopover 接入。
本轮仅修改 SourceView，不修改 GOUI、模块缓存、已发布标签或用户未跟踪文件。
该轮开发检出当时需要双仓工作区；此依赖缺口已在 2026-11-25 更新中解除，见[后续适配](PlanGOUIUpdate20261125.md)。
已发布 SourceView v0.6.0 与 GOUI v0.8.0 的结果保留在[发布记录](PlanReleaseV060Ready.md)。

## 基线与契约复核

- SourceView 起点 `bc098fba703ea5369059dd70e46fae5c9d422f06`。
- 最新本地 GOUI：`763e5e10a894c67fc43ad99ac5ed4bfa0e115081`；核心收敛提交为 `94499c9`，
  新增锚点与共享缓存回归在 `6c8285e`。不是前一轮检查的 `424cc24`。
- GOUI 的[当前设计](../../goui/doc/DesignSharedPopover.md)已替代 11-16 独立共享 Root 的方案：
  Surface 共享槽缓存普通 Popover，负责仲裁而不实现 Root；SharedPopover 是轻量客户端。
  普通/共享客户端均有 SetAnchor，但前者跨 Surface 重建自己资源，后者选择目标 Surface 的缓存。
- 复核 `gui/shared_popover.go` 的构造、Show/Closed 重入、Destroy/evict 与错误契约，
  `gui/popover_target.go` 的当次显示有效期，以及普通 Popover/Surface 的实际归属。
  NewTransientPopover 仍已移除；SharedPopover 不实现 Root；枚举是 PopoverTarget。
  能从内容 Root 类型断言为普通 Popover，不表示调用者取得缓存的所有权。
- 本次是公开接入契约迁移，不新增编辑内核、平台输入通道、浮层缓存或兼容包装层。
  原生几何、GLX 资源目标及旧呈现失效由 GOUI 负责，不在 SourceView 补偿。

## 修改范围

- `sourceview/completion.go`：会话字段改为 gui.SharedPopover，调用 NewSharedPopover；
  每个会话独立持有客户端和列表资源，关闭时仅 Destroy 自己的客户端。重入抢占的
  ErrPopoverSuperseded 是正常取消，清理仍属于本次的会话后返回 nil；其他 Show 错误保持原样。
- 补全测试替身同步嵌入 SharedPopover。已有正文、历史、回调、异步请求、布局及资源断言保留。
- 补全、菜单、本地化、语义、行命令、体验和 GOUI 接入窗口程序改用 PopoverTarget。
  三处帧观察通过内容的 Widget.Root() 借用宿主服务，连接随目标关闭或程序退出释放；
  不从借来的 Root 调用 Destroy，不从枚举目标控制共享缓存。
- 增强 goui_integration：三轮补全/外部客户端切换复用同一普通 Popover Root；
  旧目标 Widget 清空、Closed 恰好一次且拒绝输入；旧客户端配置/Hide/Destroy 不影响新补全。
  另以 Closed 回调打开第三个客户端，验证补全取消不报错、不截获 Enter，且可以再次正常补全和撤销。
- 同步[补全设计](DesignCompletion.md)、[GOUI 接入](DesignGOUIIntegration.md)、[测试入口](Testing.md)、
  中英文 README、示例和应用技能的版本条件。公开 v0.6.0 安装指引与当前开发检出分开描述。

## 依赖边界

go.mod 继续声明实际可下载的 GOUI v0.8.0，未写入不可获取的版本、机器专属 replace，
也未提交 go.work/go.work.sum。现有忽略的工作区同时使用当前 SourceView 与相邻 GOUI。
无现成工作区的本地检出可在 SourceView 根目录执行 `go work init . ../goui`；已有工作区
则按现有配置添加两模块，不能在已有 go.work 上重复 init。本轮没有修改全局 Go 环境。

**GOUI v0.8.0 不含 SharedPopover、NewSharedPopover、ErrPopoverSuperseded 及 PopoverTarget。**
当前检出的 `GOWORK=off go test ./...` 因前三项 API 未定义而失败，是明确的未发布依赖缺口，
不能用工作区通过代替独立构建通过。待 GOUI 发布后另行更新 go.mod/go.sum 并复验。
本轮不改写已发布 SourceView v0.6.0 的依赖、说明或标签。

## 验证与结果

环境：Ubuntu 22.04.5 amd64 / Go 1.25.8 / Pango 1.50.6；窗口使用私有 Xvnc + Xfwm4，
Software/OpenGL，应用缩放 100% / 150%。不操作用户 :3 桌面，不访问用户剪贴板。
所有模拟输入经过正常 Window/PopoverTarget 的 DispatchEvent 或 CommitText。

| 命令/场景 | 结果 |
| --- | --- |
| SourceView `go test -json ./... -count=1` | 2362 项通过，0 失败/跳过，包含命名子测试 |
| `go test -race ./sourceview ./internal/controls ./internal/view ./ui` | 四包通过 |
| SourceView `go vet ./...` | 通过 |
| `CGO_ENABLED=0 go build ./...`，Linux amd64 / Windows amd64 / macOS arm64 | 三目标通过 |
| 九个受影响窗口/示例入口分别构建，以上三目标 | 27/27 通过 |
| GOUI 干净副本 `go test -json ./gui ./widgets ./gui/dev -count=1` | 3739 项通过，0 失败/跳过 |
| GOUI 同三包 `go vet -composites=false` | 通过 |
| Linux 合成桌面窗口 | 50/50 通过 |
| Linux 无合成器 Software 不透明回退 | JSON / scroll 两组通过，明确断言 Transparent=false |
| `GOWORK=off go test ./...` | **失败**，正式 v0.8.0 缺少本轮所需公开接口；不计为独立通过 |

GOUI 检查使用 git archive 创建的仓库外副本，SourceView 同样取已跟踪文件及本轮适配内容，
临时 go.work 仅使用这两个副本，避免 GOUI 用户未跟踪旧用例和图片副作用混入本轮。
原仓库的 GOUI 文件未改动；SourceView 必需的全量测试也在原工作区实际执行。

50 组为 Software/OpenGL 各 25 组：GOUI 接入与菜单各运行 Basic/Modern Light/Modern Dark
×100%/150%（每后端 12 组），补全 JSON 非对称圆角、HTML、XML、scroll、typing、navigation、
wrapped、edge（8 组），以及编辑体验、本地化及 Tooltip、特殊字符、行命令和语义补全（5 组）。
断言包含输入、候选、历史、布局/像素、焦点、菜单与 Tooltip 切换、目标失效、普通 Root 复用及重入取消。
这些结果不声称穷尽全部主题/缩放与后端的笛卡尔积。

### 失败与负对照

- 适配首轮全量编译发现本地化用例还直接调用 PopoverTarget.ConnectFrame/RequestPaint；
  改为通过内容 Root 观察，保留帧完成及稳定布局断言。未弱化条件、删除测试或扩大 skip。
- 仓库外 overlay 仅移除 SourceView 对 ErrPopoverSuperseded 的正常取消处理，其余代码及
  新增窗口回归相同。Closed 回调抢占场景明确报 `popover: show request superseded`、退出 1；
  正常版本 Software/OpenGL、三外观及两缩放全部通过。这验证错误处理确实影响真实事件路径。
- 首轮矩阵把六类常规补全场景的成功标志误写为 `PASS completion`，造成十二条汇总误报；
  程序实际均退出 0，并输出源码定义的 `PASS stable size, editor hover retention...`。
  保留首轮 results-first.json，核对实际成功标志后从原始日志重新汇总，未修改程序断言。
- 无合成器首轮传了不存在的 `-surface`，两程序在参数解析时退出 2，没有进入验收。
  保留日志，改用实际参数 `-expect-surface opaque` 后两组严格通过。

## 平台缺口与清理

Windows/macOS 本轮只完成编译，没有原生窗口或物理键/真实 IME 验收。未验收 Wayland、
真实混合 DPI、多屏迁移和其他 GPU/合成器。不把 GOUI 自己或 v0.6.0 的历史原生结果计入本轮。
性能没有前后对照，因此不作速度或内存降低结论。

全部私有窗口、Xvnc、Xfwm4 和总线进程由本轮 runner 的 finally 清理；未连接或占用远端桌面，
未改剪贴板、系统设置或全局 Go 环境。保留 `doc/Doing.md`、`example/temp/` 及 GOUI 全部无关文件。

证据根 `/tmp/sourceview-shared-popover-j17b7exw`：两仓 baseline.txt 记录完整 SHA，
logs/test.jsonl、goui-test.jsonl、race.log、vet.log 与 cross-*.log 记录包检查；
matrix/results.json 为 50 个正向场景和 1 个预期失败负对照，opaque-retry/results.json 为两组回退。
negative-overlay.json 和 without-cancel-fix.go 是仓库外负对照，未提交；
`src`、`goui` 干净副本及临时工作区用于分离用户文件和验证平台构建。

收尾：工作区 `go test ./...` 再次通过；差异空白检查、185 个本地文档链接检查通过。
十个修改后的 Go 文件与已验证的隔离副本逐字节一致。适配在 `feature/goui-shared-popover` 独立提交，未推送或发布。
