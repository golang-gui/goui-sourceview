# GOUI SourceView v0.6.1

**2026-11-28 正式发布**。需要 Go 1.24 或更新版本，依赖 GOUI v0.8.2。
交付内容为 MIT 许可的 Go 库和源码示例。见 [GitHub Release](https://github.com/golang-gui/goui-sourceview/releases/tag/v0.6.1)。

## 中文

- 修复开启自动换行的编辑器在连续拖动分栏或调整窗口宽度时正文闪烁。新宽度的可见排版
  准备好后再切换画面，点击、选区与输入法仍使用当前排版几何。
- 修复聚焦编辑器从只读恢复为可编辑后，原生键入可能仍不可用的问题。切换期间保留焦点。
- 修复滚动到尚未排版的位置后编辑文档时，视口可能跳回上一个位置的问题。
- 补全接入 GOUI 的共享浮层。补全被菜单或另一个客户端取代后，旧会话与输入目标及时失效。
  位于浮层中的编辑器可以使用所属宿主的共享浮层。

从 v0.6.0 升级时，SourceView 的导入路径与编辑 API 沿用现有代码。如果宿主也直接使用了
GOUI 的文件筛选或声明式命令范围，请将 `FileFilter.Patterns` 更新为 `Extensions`，
将 `ui.CommandGroup` 更新为 `ui.CommandScope`。扩展名填写 `txt`、`md` 等值。
见 [GOUI v0.8.2 迁移说明](https://github.com/golang-gui/goui/releases/tag/v0.8.2)。

运行以下命令升级。

```sh
go get github.com/golang-gui/goui-sourceview/sourceview@v0.6.1
```

本版本在 Linux amd64、Windows amd64 和 macOS arm64 上各通过 2,380 个测试及子测试，
原生窗口合计 64 组。Windows 微软拼音和 macOS 简体拼音均通过聚焦只读切换检查。
见[发布与验证记录](PlanReleaseV061.md)。

## English

Released on November 28, 2026. SourceView v0.6.1 requires Go 1.24 or later and GOUI v0.8.2.
It ships the MIT-licensed Go library and source examples.

- Fixed text flicker when resizing a window or dragging a divider with word wrap enabled.
  The previous text stays visible while layout for the new width is prepared. Editing and input
  use the current geometry.
- Fixed native typing after a focused editor switches from read-only to editable. Focus stays in the editor.
- Fixed a viewport jump when the document changes immediately after scrolling to an area still awaiting layout.
- Completion now uses GOUI shared popovers. Replaced completion sessions and their input targets
  expire, and editors inside a popover use their own host's shared presentation.

Existing SourceView imports and editing APIs work with this patch. Applications that use GOUI file
filters or declarative command scopes directly should migrate from `FileFilter.Patterns` to
`Extensions` and from `ui.CommandGroup` to `ui.CommandScope`. Use bare extensions such as
`txt` or `md`. See the [GOUI v0.8.2 migration notes](https://github.com/golang-gui/goui/releases/tag/v0.8.2).

This release passed 2,380 tests and subtests on each of Linux amd64, Windows amd64 and macOS arm64,
and 64 native-window configurations in total. Focused read-only transitions were also exercised with
Microsoft Pinyin and macOS Simplified Pinyin. See the [verification record](PlanReleaseV061.md).
