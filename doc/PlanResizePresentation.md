# 调宽期间的完整呈现验收

2026-11-18；实现前 SourceView 基线 `d5cf741`。对应 [布局设计 12.1](DesignLayout.md#121-调整容器尺寸时的完整呈现2026-11-18)。

## 范围与原因

自动换行时，新分配的宽度尚无段落缓存，Paint 已填背景并跳过正文。原先的两宽度
缓存解决返回最近宽度时的复用；收起长行的同帧准备只覆盖预览，均未保证连续新宽度的
完整画面。本次只修改 SourceView，不修改 GOUI 或 MarkDoc。

- 视口准备在 Root 布局后推进，与帧前工作共享软预算，不在 Paint 同步补排正文。
- 保留一份完整可见绘制命令，新视口完整后整份替换。长段落宽度更新后的旧页可以
  释放缓存所有权，原生文字延至呈现引用释放时销毁。旧画面不提供编辑几何。
- 限制命令和文字保留量，退役原生资源参与视图缓存软预算；替换、失效、卸载时释放。
- 以实际外观比较处理样式通知，无实质变化的通知不应丢弃完整画面。

## 环境与隔离

- Linux amd64，Go 1.25.8；本机新建 Xvnc 1920×1440、24-bit X11 与 Xfwm4 合成会话。
- 原生排版为 Pango；Software / OpenGL，100% / 150%。既有 frame 窗口程序同时断言
  实际 painter 图片类型及缩放，未仅凭环境变量判断后端。
- 最终验证使用仓库外固定源码副本和临时工作区：GOUI
  `57687d955039426a8da5d4dccbd4174a21d96108`，SourceView 为本次待提交改动。
  未在模块配置中写入本机 replace。
- MarkDoc 固定为 `406d7666f52ee281cae0d5d93ee13a8ee6b5c96d`，实际 CLI 窗口使用本次
  SourceView 副本；单独 Xauthority、配置、缓存、文档和桌面。
- 不连接、暂停或修改现有 Delve；不操作用户桌面。剪贴板回归只发生在私有 X11 会话；
  窗口与服务完成后关闭。未修改系统设置或用户文件。

## 回归与负对照

新增 `tests/window/editor/resize_presentation`：

```sh
XMODIFIERS=@im=none GOUI_PLAT_PAINTER=software GOUI_PLAT_SCALE=1 \
  go run ./tests/window/editor/resize_presentation -slow
```

初始为左侧自动换行源码、右侧共享文档的独立视图。普通 `Window.DispatchEvent` 拖动分栏，
经过短行、实际换行段落、超过 64 KiB 的分页长段落三组。每次实际 Paint 检查正文；
短行样本还要求正文覆盖视口下半部，防止只剩首行却被算作通过。松手等待当前布局完成，
以独立 ASCII 排版宽度定位鼠标点击，断言 caret 在 byte 3；通过正常 `Window.CommitText`
投递文字，验证撤销、重做、共享文档和关闭后的原生资源配对释放。

`-slow` 在每次源码 native layout 创建前延迟 3 ms，使普通短行也需跨帧准备；这是确定性
压力条件，不作性能结论。`-basic` / `-dark` / `-selected` 覆盖外观和多选区。
`-negative` 只用于修复前对照，要求确实发生无正文帧，不用于正常验收。

- 用户提供的 36/41 次空白是用户的独立实测，不冒充本轮数据。
- 本轮首次修复前对照：282 次实际绘制中 160 次没有源码文字；独立桌面像素
  采样 63 次中 36 次无正文，截图中左侧空白、右侧对照视图正常。
- 初版修正后的“至少一次 DrawTextLayout”断言不足以保证完整画面：慢排版的 100% 桌面
  采样仍出现 13/81 次空白区域，150% 为 47/282。排查确认无实质外观变化的样式通知
  增加代次并过早丢弃旧画面。已增加保留无变化通知、失效真实部件颜色变化的独立回归，
  并加强逐帧正文覆盖断言；未删除断言或放宽容差。修正后该慢排版复查 79 次采样为 0 次空白。

桌面像素使用 X11 合成后 root 画面，读取客户区的实际位置。SourceView 样本采用客户区
`(20,14)-(190,100)` DIP 的正文内部，根据缩放转为像素，不包含边框或滚动条。读取
RGB8 设备字节（不透明窗口，无 alpha 反预乘），以水平相邻像素通道差 >32 的边缘数量
>50×scale² 识别文字；空背景计数为 0。不比较字体抗锯齿金图。采样前后核对拖动阶段，
排除切换文档或关闭窗口的时段；采样不等于覆盖每次呈现，逐次 Paint 由窗口程序断言。

## 最终验证结果

- `go test ./...`：通过；固定源码副本 `-json` 记录 2,379 个测试/子测试通过，0 失败。
- `go test -race ./sourceview ./internal/view ./ui`：通过。
- `go vet ./sourceview ./internal/view ./ui ./tests/window/editor/resize_presentation`：通过。
- Windows amd64 / macOS arm64：`CGO_ENABLED=0 go build ./sourceview ./ui ./tests/window/editor/resize_presentation`
  交叉编译通过；未在这两个 OS 运行窗口，不以编译替代原生验收。
- 首轮兼容性窗口矩阵 52/52 通过；外观失效修正后重跑最终受影响矩阵 28/28 通过：
  `resize_cache`、`line_marks`、`line_collapse`、`inline_multiline`、`multiselection`、
  `minimap`、`frame`，各跑 Software/OpenGL × 100%/150%。近期宽度不重复排版的
  计数断言、选区、列选区、滚动、颜色、内联预览、销毁释放断言均保留。
- 最终调宽像素矩阵：10/10 通过；Software/OpenGL × 100%/150% 各跑普通/慢排版，
  另跑 Basic 多选区、Modern Dark 多选区慢排版。2,800 次实际绘制检查均通过；
  1,099 次桌面像素采样，0 次空白。相同固定 GOUI 的最终旧代码负对照为 62 次采样中 37 次空白。
  一次 OpenGL 采样在程序已 PASS 并关闭后遇到 X11 BadDrawable，采集器按阶段/进程结束识别
  该关闭期无效采样，并重跑未完成用例；未把该采样计作通过或削弱正文断言。
- 最终 MarkDoc 实际分栏：通过；X11 原生指针按下、连续拖动、反向拖动、释放，81 次
  桌面像素采样为 0 次空白，宽度改变与新换行在截图确认。样本为桌面坐标中源码区
  `(647,550)-(795,650)` 的段落内部，避开行号与第一行，使用同一 RGB8 边缘标准（scale=1）。
  原生键入 `Z` 后 Ctrl+S 将临时文件增加一字节；Ctrl+Z 后再保存，与原始字节逐字节相同。
- `GOWORK=off go test ./...`：**失败，已知依赖缺口**。继承上一轮 SharedPopover 适配，
  公开 GOUI v0.8.0 没有 `gui.SharedPopover` / `gui.NewSharedPopover` /
  `gui.ErrPopoverSuperseded`，首个错误位于 `sourceview/completion.go:67`。原因和版本条件
  已记录在 [SharedPopover 验收](PlanGOUISharedPopover.md)；本次未改变该依赖或写成已具备独立发布能力。

新增包内回归包括部分候选不能替换完整画面、连续新宽度的资源界限、分页旧页保留及释放、
文档/选区/预编辑/滚动/外观/缩放失效、释放回调重入、Snapshot 不使用旧宽度几何、
布局后读取最新宽度和两阶段共享预算。

证据目录：`/tmp/sourceview-resize-4hgo1p6w`，包括固定源码、负对照、中间失败、最终日志、
桌面采样、MarkDoc 截图和临时文件哈希。窗口运行不使用 DevServer 或语义动作捷径。

## 边界

本项保证范围为已有合法完整画面的纯尺寸变化；冷滚动、初次加载、超出呈现上限和
新文档修订仍沿用已有准备策略。单次 native shaping 仍不可中断，不承诺 2/4 ms 硬时限。
未进行 Windows/macOS 原生窗口、物理中文 IME 或性能对照；不将窗口启动或交叉编译写成这些结论。
