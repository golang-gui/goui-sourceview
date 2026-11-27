# GOUI v0.8.2 正式依赖回归

2026-11-28。SourceView 基线为 `146db0c`。模块从 GOUI `b2543994` 对应的伪版本升级到
正式 v0.8.2，`go mod download -json` 确认标签提交为
`9b6ad4a84c6c6f1d4daa5a487b350e313f5aaa72`。Go 1.24 和间接依赖版本保持原有声明。
见 [GOUI 发布说明](https://github.com/golang-gui/goui/releases/tag/v0.8.2)。

从上一轮伪版本到正式标签，`PopoverTarget` 移入 `gui/popover.go`，接口和实现一致。
库行为变化是 `a94db3d9` 对图片起点的对齐。总变换只有平移且目标物理尺寸等于源像素尺寸时，
Software、OpenGL 和 Direct2D 对齐图片起点，尺寸和裁剪沿用调用方参数。
Minimap 位图由 GOUI 绘制，滚动和命中沿用 SourceView 的逻辑坐标。
依赖文件与文档完成迁移，SourceView 生产 Go 代码可沿用已有实现。见 [GOUI v0.8.2 图片绘制设计](https://github.com/golang-gui/goui/blob/v0.8.2/doc/DesignGraphicsColor.md)。

## 验证环境

发布依赖检查和窗口程序的编译均使用 `GOWORK=off`。通过 `go version -m` 确认九个窗口程序
均使用下载的 GOUI v0.8.2。Linux 环境为 Ubuntu 22.04.5 amd64、Go 1.25.8、Pango 1.50.6，
使用本机独立的 Xvnc/Xfwm4 合成会话。Software 和 OpenGL 窗口覆盖 100% 或 150% 应用缩放，
外框用例确认实际绘制后端和缩放。键鼠沿现有窗口事件路径执行。会话使用独立桌面配置，
测试结束后清理，桌面测试未访问用户文档或剪贴板。

## 执行结果

- `GOWORK=off go test -json -count=1 ./...` 通过，2,380 个测试及子测试通过，零失败、零测试跳过。
  16 个含测试包通过，另有 60 个包无测试。
- 本地双仓工作区下的 `go test -p 4 ./...` 通过。相邻 GOUI HEAD 为 `60cba212`，
  与 v0.8.2 标签相比只有文档变更。
- GOUI v0.8.2 的 `gui`、`platform/graphics/internal/pixelsnap` 和
  `platform/graphics/software` 专项通过，覆盖共享浮层、菜单、输入绑定、滚动、外框和图片对齐。
- `GOWORK=off go test -p 4 -race ./sourceview ./internal/controls ./internal/view ./ui`
  与 `GOWORK=off go vet ./...` 通过。
- `GOWORK=off go mod verify` 通过，`GOWORK=off go mod tidy -diff` 无差异。
- Windows amd64 和 macOS arm64 的 `GOWORK=off CGO_ENABLED=0 go build -p 4 ./...`
  交叉编译均通过。

| 独立窗口用例 | 环境与结果 |
| --- | --- |
| GOUI 接入与菜单 | 两后端、Basic／Modern 亮暗主题，12/12 通过 |
| 编辑器外框、视图恢复与慢排版调宽 | 两后端、150%，6/6 通过。调宽期间两后端共检查 564 帧，正文缺失 0 帧 |
| 补全与编辑器 | 补全覆盖 JSON 边角、导航和输入。编辑器覆盖两后端、100%／150%，合计 10/10 通过 |
| Minimap | 两后端、100%／150%，4/4 通过，覆盖像素、选区、焦点与滚动 |
| GOUI `image_update -auto` | 两后端、150% 窗口，2/2 通过。原尺寸对齐、缩放采样、透明合成和裁剪另有离屏像素断言 |

共 34/34 组通过。其中 28 组沿用 [上一轮伪版本回归](PlanGOUIUpdate20261125.md) 的配置。
另通过原生 X11 键入复验聚焦只读切换。切换保持焦点，只读期间拒绝键入，恢复可编辑后重新接收 ASCII 输入。
仅移除 `RefreshInputMethod` 的仓库外对照复现恢复可编辑后输入仍失效。

本轮待验证项包括 Windows/macOS 原生窗口、Direct2D 实际绘制、物理 Alt/Option、
真实 CJK 组合输入与原生文件对话框。相关缺口见 [能力差距](DesignCapabilityGaps.md#goui-接入与验证缺口)。

验证产物位于 `/tmp/sourceview-goui-v082-88mwlcqz`。窗口配置及结果见 `matrix.json`、
`matrix-results.json`，模块和构建身份见 `logs/dependency.json` 与 `logs/window-build-info.log`，
原生键入正负对照见 `ime/results.json`。
