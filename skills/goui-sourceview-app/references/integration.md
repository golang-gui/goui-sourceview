# 应用接入

以下源码路径相对于应用实际选中的 SourceView 模块目录，不是相对于安装后的技能。
在线 main 和本技能的示例可能领先应用锁定的版本，使用前先查 go doc 和实际源码。

## 选择入口

| 需求 | 公开入口与同版本示例 |
| --- | --- |
| 命令式控件、属性和信号 | `sourceview` 核心包（`…/sourceview`）的 SourceView、Document；example/editor |
| 声明式接入 | ui.SourceView；example/declarative |
| 文档修改及选区事务 | Document、Document.ApplyEdits、SourceView.ApplyEdits；sourceview/commands.go |
| 查找、替换和浮层 | SourceView.SetSearch、FindNext、ReplaceCurrent、ReplaceAll；ShowFind、ShowReplace、ShowGoTo、HidePanel |
| 代码配色 | scheme、SourceView.SetScheme，以及 sourceview/styles.go 的公开样式部件 |
| 应用定义语言和补全 | language、CompletionProvider；example/markdown |

SourceView v0.6.0 的核心包导入 `github.com/golang-gui/goui-sourceview/sourceview`，
依赖 GOUI v0.8.0，无需工作区。安装可用
`go get github.com/golang-gui/goui-sourceview/sourceview@v0.6.0`；旧版按各自包布局使用。

当前开发检出使用可下载的 GOUI `v0.8.2-0.20261125020825-b2543994430b`，工作区可选；
已发布 SourceView v0.6.0 与 GOUI v0.8.0 的独立安装不包含该新接口迁移，
条件与验证见 [适配记录](../../../doc/PlanGOUIUpdate20261125.md)。

普通界面由 GOUI gui / ui 提供。SourceView 只为需要源码编辑能力的区域增加依赖。

当前 SourceViewView 按 GOUI 新声明契约只实现 WidgetView 的 Mount／Update／Unmount；
自定义组合组件使用 ComposeView.Build(ctx)，不要给 WidgetView 添加 return self 的
Build 占位方法。SourceView v0.4.0 依赖 GOUI v0.7.0，包含四边 Padding、
局部选区绑定、长段落排版及完整四角圆角接口；无需相邻 GOUI 检出或本地工作区。
SourceView v0.3.0 依赖 GOUI v0.6.0，v0.2.0 依赖 GOUI v0.4.0。旧版 SourceView 应参考
对应版本的接口和示例，不能直接套用 main 的声明契约。

命令式 SetPadding 接受 `geometry.Insets`，等边使用 `geometry.UniformInsets(n)`；
声明式 Padding(n) 仍是等边简写。选区状态在构建外持有，用 BindSelection 进行局部
双向同步；OnSelection 替换回写，Selection 取消绑定，避免为了光标变化重建整个应用。

## 声明式最小接入

这是一个完整 main.go。文档在 build 外创建，查找、替换和定位由 SourceView 内置管理。
若项目已经使用命令式结构，沿用原结构，参考下一节即可。

```go
package main

import (
    "log"

    "github.com/golang-gui/goui-sourceview/language"
    sourceui "github.com/golang-gui/goui-sourceview/ui"
    "github.com/golang-gui/goui/layout"
    "github.com/golang-gui/goui/theme/modern"
    base "github.com/golang-gui/goui/ui"
)

func main() {
    document := sourceui.NewDocument("{\n  \"name\": \"example\"\n}\n")
    if err := document.SetLanguage(language.JSON); err != nil {
        log.Fatal(err)
    }
    err := base.Run("com.example.SourceEditor", func(app base.App) base.RootView {
        return base.Root().StyleSheet(modern.FromSettings(app.Settings())).Windows(
            base.Window("main").Title("Source editor").
                Chrome(base.WindowChromeIntegrated).Size(900, 600).
                Content(base.VBox(
                    base.HeaderBar(base.Label("Source editor")).Padding(8),
                    base.ScrollView(sourceui.SourceView().ID("editor").
                        Document(document).AcceptsTab(true).
                        IndentOptions(sourceui.IndentOptions{TabWidth: 4, IndentWidth: 4, InsertSpaces: false})).Style("source-view"),
                ).CrossAlign(layout.CrossStretch)),
        )
    })
    if err != nil {
        log.Fatal(err)
    }
}
```

Integrated 采用 GOUI 的平台支持与降级规则。自定义窗口装饰不是接入编辑器的前置条件，
已有应用可以保留自己的窗口模式。接受 Tab 插入由 AcceptsTab 显式选择。
声明式配置、事件与补全类型使用 `sourceui.IndentOptions`、`TextSelection`、`TextChange`、
`SearchQuery`、`CompletionProvider`、`KeyBindings` 等；文档与默认快捷键通过
`sourceui.NewDocument`、`sourceui.DefaultKeyBindings` 创建。按键常量使用 GOUI ui。
这些入口与 SourceView 命令式类型是别名，与 GOUI 的文本类型不同；只在普通输入控件或
语义快照边界显式转换。语言和配色仍从对应资源包创建。先用 `go doc` 核对实际
SourceView 版本是否提供这些声明式入口，不把较新的 main API 用到旧版模块。


## 命令式组合

创建 `source.NewSourceView()` 并 SetDocument；将它放入 `gui.NewScrollView()`，
宿主显式 `SetStyleName("source-view")`，让正文与滚动条位于同一外框内。
SourceView 默认内置查找、替换和定位。菜单使用 ShowFind、ShowReplace、ShowGoTo，隐藏使用
HidePanel；同步调用处理返回错误，用户操作失败通过 ConnectError 报告。
取消或修改快捷键使用现有 KeyBindings，未绑定键继续传播，直接方法不受影响。

手工 ConnectChange / ConnectSelection / ConnectError 等长期连接由所属应用状态释放；
声明式 OnChange / OnSelection / OnError 的连接由协调器管理。

## 查询、跳转和折叠

- SearchQuery.Regex 启用 Go regexp；SearchError() 保留非法表达式的反馈。捕获组替换使用
  $1/${name}/$$，字面模式的替换保持字面值，不套用 JavaScript/PCRE 语义。
- SetSearchRange(&scope) 复制独立查询范围，nil 清除；不能每次根据 FindNext 的结果重新设置。
  换文档清除范围。FindBar 的查询/替换保留 LF，Alt+Enter 换行，Enter 仍执行查找/替换。
- Control+G 或 ShowGoTo 打开内置定位，输入 1 起始 line[:column]；列是 Unicode 码点，
  最终吸附到合法停靠点。定位与查找／替换自动互斥，无需外部栏对象或显示状态绑定。
- 折叠状态属于视图，不写入文档/历史。应用用 Fold/Unfold/FoldAll/UnfoldAll 或对应声明式
  开关/信号；语言的 FoldingFunc 提供 0 起始、保留头行的范围，处理取消和不可变快照。

## 文档、文件与编辑

- 一个打开的文件通常对应一份持久 Document。共享 Document 的视图共享文本、历史及语言，
  其选区和滚动独立。SetDocument 切换会重置当前视图的选择等状态；保留各文件的光标/滚动
  需要应用自己的标签状态，不能仅凭共享文档推断会自动恢复。
- NewDocument 在归一化 UTF-8/LF 前识别 LF/CRLF/CR 输出格式。需要按文档格式保存时用
  Document.WriteTo(writer)，处理其返回的写入量与错误；Document.Text 仍是规范化文本。
  DetectLineEnding 返回主格式和混用标志；混合换行导出会统一格式，不逐行保真。
  当前检出不再提供 Model()、NewDocumentWithModel 或 ui.TextModel；改用同一个 Document
  共享内容及历史。已知原格式时显式 SetLineEnding。该 setter 是输出配置，
  不进入文本撤销栈；变化通过 ConnectLineEndingChanged 通知。
  Document.SetText 是重载，会清历史、归一化文本并保留当前输出配置，不应在普通编辑回调中使用。
  文件编码、路径、脏标记、文件冲突和原子保存仍由应用处理。
- 内置语言通过 SetLanguage 设置；文件识别可使用 language.Guess(filename, sample)，
  再显式绑定结果。不要把文件扩展名或任意字符串直接当作已注册的语言。
- 应用格式化、模板和批量替换可用 `view.ApplyEdits(document, revision, edits, afterSelection)`。
  edits 使用同一原始文档坐标，afterSelection 使用应用结果的坐标；它们是字节位置。
  该入口校验文档身份和修订，并把修改及前后选区作为一个撤销事务。
  后台结果通过 GUI 投递时仍需核对身份/修订；过期结果应丢弃或重新计算。
- ReadOnly 限制视图的用户编辑；应用直接持有 Document 时仍能同步内容。不要把只读视图当作
  文档不可修改的访问控制。同步检查所调用 API 的错误、预算及生命周期约定。

## 主题与覆盖

应用通常设置 `modern.FromSettings(app.Settings())` 或明确的 Modern Sheet；直接导入
SourceView 已登记其 Basic / Modern 规则，不需要反复 Register。局部亮暗界面使用
GOUI 的显式 StyleScope。自定义 StyleName 时同时提供相应规则。

代码区域的 Scheme 可由应用显式设置，nil 恢复控件所在样式表；FindBar 界面不由 Scheme 控制。
Scheme.Definition.Tokens 是自定义 token 前景的另一入口。SelectionForeground 的 alpha=0
保留语法色，alpha=255 使用统一选中前景；其他 alpha 不合法。

需要定制某个部件时查看所选版本的公开规则，如 source-view 的 token-*、gutter、caret，
以及 sourceview.find.input 的 placeholder。不要把整份代码配色套给查找输入框或重新绘制选区。
