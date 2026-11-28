# SourceView v0.6.1 发布记录

2026-11-28 正式发布 MIT 许可的 Go 库及源码示例。见
[GitHub Release](https://github.com/golang-gui/goui-sourceview/releases/tag/v0.6.1)、
[双语发布说明](ReleaseV061.md)和[发布流程](Release.md)。

## 候选范围

- 上一版标签为 `v0.6.0`。验证使用 `7d78859392e68be5697463595a35b5db03c51a4d`
  的 `git archive` 干净副本，共 581 个文件，归档 SHA-256 为
  `690b2d4b6d6a2eecec251a90b647c7673ef1532f8340b128ea51c23f2fbed333`。
- 三台机器使用同一份归档，远端解包后核对了归档和各文件哈希。模块使用 Go 1.24，
  直接依赖正式 GOUI v0.8.2（`9b6ad4a8`）。工作区外构建，用户未跟踪文件留在原检出。
- 本补丁包含调宽呈现、聚焦输入策略、滚动锚点和共享补全浮层修复。与 v0.6.0 相比，
  SourceView 的公开包路径与编辑 API 一致。GOUI 升级对宿主的影响见正式发布说明。
- 准备阶段核对时，GitHub Latest 为 v0.6.0，远端 main 指向 `bc098fb`，是候选的祖先。
  准备开始时本地与远端均无 v0.6.1 标签，GitHub 无对应 Release 或 Draft。
  README 的安装命令指向当前公开可用的版本。

## 发布前验证

| 验证 | Linux amd64 | Windows amd64 | macOS arm64 |
| --- | --- | --- | --- |
| 环境 | Ubuntu 22.04.5、Go 1.25.8、Pango 1.50.6 | Windows 10 19045、Go 1.25.8、DirectWrite | macOS 15.7.7、Go 1.24.9、CoreText |
| 独立 `go test -json ./... -count=1` | 2,380 通过 | 2,380 通过 | 2,380 通过 |
| `go mod verify`、`go mod tidy -diff`、`go vet ./...` | 通过 | 通过 | 通过 |
| `CGO_ENABLED=0 go build ./...` | 通过 | 限制并行度后通过 | 通过 |
| 原生窗口 | 独立 Xvnc/Xfwm4，Software/OpenGL，40/40 | 实际 RDP 会话，Direct2D，12/12 | 实际 VNC 会话，OpenGL，12/12 |
| 全仓 race | 2,380 通过 | 未执行 | 未执行 |

全量包测试及 Linux race 均无失败或测试跳过，计数含命名子测试。独立包测试和构建使用
`GOWORK=off GOTOOLCHAIN=local`。Linux 验证了 Windows amd64、macOS arm64 交叉编译，
也通过本地双仓工作区的包测试。另用全新缓存从官方 Go proxy 下载 GOUI v0.8.2，核对标签来源及模块校验。

桌面使用 100% 和 150% 应用缩放。自动窗口覆盖普通编辑、补全、菜单、外框、视图恢复、
连续调宽、Minimap、多选区、保存点和特殊字符。Linux 还有两后端的 GOUI 图片像素用例。
调宽用例以慢排版覆盖短行、软折行与分页长段落，各端通过正文呈现、命中、编辑、撤销及释放断言。
桌面键鼠通过正常输入路径，自动矩阵使用测试文档且无需接入剪贴板或修改系统设置。

Linux 另通过原生 X11 ASCII 键入验证聚焦只读切换，仓库外仅移除刷新调用的对照复现旧问题。
Windows 微软拼音和 macOS 系统简体拼音分别通过 RDP、VNC 的普通键盘事件测试。
两端均观察到 `ni` 预编辑和系统候选，切换只读期间正文不变，恢复可编辑后可以继续提交汉字。
再次预编辑后按 Escape，正文保持不变。此项覆盖聚焦编辑器的只读切换。

Windows 首次原生全仓构建的并行链接报告 `VirtualAlloc failed with errno=1455` 和
`out of memory`，一个链接子进程挂起。终止本次构建树，保留失败日志，使用
`GOMAXPROCS=4 go build -p 2` 重跑，11 个窗口入口及全仓构建均通过。
两端模块下载等待较长，最终均由本次脚本配置的代理成功完成，备用依赖包未用于原生构建。

本轮未执行物理 Alt/Option、混合显示器 DPI、Wayland、原生文件对话框、辅助技术，
以及 Windows ARM64 或 Intel macOS 上的原生运行。

验证产物位于 `/tmp/sourceview-v061-ready-99nsu5ym`。源码身份见 `candidate.json`，
Linux 测试见 `linux/` 和 `matrix-results.json`，远端日志与窗口结果见 `mac/evidence/`、
`win/evidence/`。Windows 首次构建失败记录见 `win/evidence/logs/build.stderr`。

## 发布材料

- [双语发布说明](ReleaseV061.md)包含行为修复、Go/GOUI 依赖及宿主迁移。
- 准备提交只变更 Markdown。最终归档重新比对所有非 Markdown 文件的哈希，并通过本地文件代理
  检查无 replace 的消费模块。最终提交与归档哈希见 `final-candidate.json`，可用于 GitHub 的
  双语正文见 `release-body.md`。

## 公开发布与消费验证

- 主分支从 `bc098fb` 快进至已冻结提交 `898ec453fe9c1d01fb374ee40a0ef8aeb9be229f`，
  推送后确认远端 main 一致。最终归档含 583 个文件，SHA-256 为
  `530d305f9af25dc0d820df3dc1b834e95a77d128d7b95ceb55c0153cd55a8496`。
  所有 452 个非 Markdown 文件与三端验收归档一致。
- 签注标签 `v0.6.1` 的对象为 `b814d67793b5a81ffbab2d594ff1c452dda0cbce`，远端解析到冻结提交。
  核对 Draft 的双语正文、目标提交和零手工附件后，于 `2026-11-28T03:04:04Z` 公开为 Latest。
- 全新模块缓存使用 `GOWORK=off GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org`。
  首次下载通过，Go proxy 返回的标签与提交和 GitHub 一致。模块校验值为
  `h1:ceSkEh/TD70OXFCGV74nwnnhwWrWNMHu3BEFPyz/FqI=`，与隔离缓存中的候选试装结果一致。
- 独立消费模块用安装文档中的 `go get` 取回公开包。确认选用 GOUI v0.8.2，模块图无 replace，
  mod verify、tidy、构建和运行通过。实际导入 sourceview、ui、language、scheme，
  正文编辑、撤销及保存点行为通过断言。

发布证据位于 `/tmp/sourceview-v061-publish-I741UZjj`，包括 `draft.json`、`release.json`、`remote-tag.txt`
以及 `public-checks/` 下的模块来源、命令、退出码与消费方运行日志。
