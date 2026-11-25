// 本地 GOUI 接入验收，需要桌面、原生字体和窗口管理器。
// 启动：go run ./tests/window/editor/goui_integration [-basic|-dark]。
// Linux 可设 XMODIFIERS=@im=none GOUI_PLAT_PAINTER=software；GOUI_PLAT_SCALE=1/1.5。
// 初态：另一个输入框与带留白的 SourceView。自动通过正常 DispatchEvent 验证：
//  1. FocusOnPointer=false 与 CanContainFocus=false 不被正文拖选绕过，快照反映策略。
//  2. 恢复策略后点击聚焦，Widget.Surface 返回 owner；无 Window 管理能力也不作为正文契约。
//  3. F2 打开补全，另一共享客户端替换后 Enter 正常插入 LF，旧目标拒绝输入。
//  4. 撤销、重开补全、清理旧客户端、接受并撤销；三轮使用同一个普通 Popover Root。
//  5. Closed 回调打开第三个客户端时，补全正常取消且不报告错误，之后仍可正常重开。
//  6. F6 跳转与 F7 查找打开子输入，Escape 返回正文，检查子树与焦点。
//  7. 普通浮层中的第二个 SourceView 打开补全与菜单，不替换外层呈现；内层缓存
//     独立于窗口缓存，关闭后旧目标拒绝输入。不将此用例计作浮层原生 IME 验收。
//
// 不访问剪贴板、文件或全局设置；使用独立原创样本，重启复位。20 秒超时/提前退出为失败。
// 成功输出 PASS 后自动退出；关闭主窗口也退出。模拟输入不替代真实 Alt/Option 或 IME 验收。
package main

import (
	"flag"
	"fmt"
	"log"
	"runtime"
	"time"

	"github.com/golang-gui/goui-sourceview/language"
	source "github.com/golang-gui/goui-sourceview/sourceview"
	"github.com/golang-gui/goui/core/geometry"
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/layout"
	"github.com/golang-gui/goui/platform/events"
	"github.com/golang-gui/goui/theme/basic"
	"github.com/golang-gui/goui/theme/modern"
)

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func check(ok bool, message string) {
	if !ok {
		log.Fatal(message)
	}
}
func hasRole(info gui.WidgetInfo, role gui.Role) bool {
	if info.Role == role {
		return true
	}
	for _, child := range info.Children {
		if hasRole(child, role) {
			return true
		}
	}
	return false
}
func completion(win gui.Window) gui.PopoverTarget {
	for _, popup := range win.Popovers() {
		if hasRole(popup.Widget().Snapshot(), "completion-list") {
			return popup
		}
	}
	return nil
}
func main() {
	runtime.LockOSThread()
	basicTheme := flag.Bool("basic", false, "Basic theme")
	dark := flag.Bool("dark", false, "Modern dark theme")
	flag.Parse()
	app, err := gui.NewApplication("org.golanggui.SourceViewGOUIIntegration")
	must(err)
	app.SetStyleSheet(modern.Sheet(modern.Options{Dark: *dark}))
	if *basicTheme {
		app.SetStyleSheet(basic.Sheet())
	}
	win, err := app.NewWindow(&gui.WindowOptions{Size: geometry.Size{Width: 720, Height: 460}})
	must(err)
	defer win.Destroy()
	must(win.SetTitle("SourceView GOUI integration"))
	other := gui.NewTextInput()
	other.SetText("Focus stays here when pointer focus is blocked")
	v := source.NewSourceView()
	v.SetShowLineNumbers(false)
	v.SetFoldingEnabled(false)
	v.SetAutomaticCompletion(false)
	doc := source.NewDocument("tr")
	must(doc.SetLanguage(language.JSON))
	v.SetDocument(doc)
	bindings := v.KeyBindings()
	bindings[source.CommandComplete] = []gui.KeyGesture{{Key: gui.KeyF2}}
	bindings[source.CommandGoTo] = []gui.KeyGesture{{Key: gui.KeyF6}}
	bindings[source.CommandFind] = []gui.KeyGesture{{Key: gui.KeyF7}}
	must(v.SetKeyBindings(bindings))
	v.ConnectError(func(err error) { log.Fatal(err) })
	scroll := gui.NewScrollView()
	scroll.SetChild(v)
	box := gui.NewLinearBox(layout.DirectionVertical)
	box.SetPadding(geometry.UniformInsets(24))
	box.SetSpacing(12)
	box.SetCrossAlign(layout.CrossStretch)
	box.AddChild(other)
	box.AddChild(scroll)
	win.SetWidget(box)
	must(win.Show())
	primary, ok := gui.ModPrimary.Resolve()
	check(ok, "missing primary modifier")
	key := func(k events.Key, mods events.Modifiers) {
		for _, kind := range []events.EventType{events.KeyDown, events.KeyUp} {
			must(win.DispatchEvent(events.KeyEvent{EventType: kind, Key: k, Modifiers: mods}))
		}
	}
	click := func() {
		r := v.Snapshot().Bounds
		point := geometry.Point{X: r.X + 100, Y: r.Y + 18}
		must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerDown, Position: point, Button: events.PointerButtonLeft, Buttons: events.PointerButtonLeftDown}))
		must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerUp, Position: point, Button: events.PointerButtonLeft}))
	}
	stage, rounds, done := 0, 0, false
	var old gui.PopoverTarget
	var foreign gui.SharedPopover
	var sharedRoot gui.Root
	var parent gui.Popover
	var nested *source.SourceView
	var nestedTarget gui.PopoverTarget
	var nestedRoot gui.Root
	timer := app.NewTimer()
	defer timer.Stop()
	deadline := time.Now().Add(20 * time.Second)
	timer.ConnectTimeout(func() {
		check(time.Now().Before(deadline), fmt.Sprintf("timeout stage=%d round=%d", stage, rounds))
		switch stage {
		case 0:
			if !win.Focused() || v.Rect().Height == 0 {
				return
			}
			check(v.Surface() == win && other.Surface() == win, "wrong Surface owner")
			check(win.SetFocusedWidget(other), "cannot prepare other focus")
			v.SetFocusOnPointer(false)
			click()
			check(win.FocusedWidget() == other && !v.Focused(), "selection bypassed FocusOnPointer=false")
			check(!v.Snapshot().FocusOnPointer, "snapshot lost pointer policy")
			v.SetFocusOnPointer(true)
			v.SetCanContainFocus(false)
			click()
			check(win.FocusedWidget() == other && !v.Snapshot().CanContainFocus, "selection bypassed focus containment")
			v.SetCanContainFocus(true)
			click()
			check(win.FocusedWidget() == v && v.Focused(), "normal pointer focus failed")
			stage++
		case 1:
			v.SetSelection(source.TextSelection{Anchor: 2, Caret: 2})
			key(events.KeyF2, 0)
			stage++
		case 2:
			old = completion(win)
			if old == nil {
				return
			}
			root := old.Widget().Root()
			_, ordinary := root.(gui.Popover)
			check(ordinary, "shared content Root is not the cached ordinary Popover")
			if sharedRoot == nil {
				sharedRoot = root
			}
			check(root == sharedRoot, "reopening completion replaced the Surface cached Root")
			foreign = gui.NewSharedPopover(other)
			foreign.SetWidget(gui.NewLabel("Another component owns the shared slot"))
			closed := 0
			connection := old.ConnectClosed(func() { closed++ })
			must(foreign.Show())
			connection.Disconnect()
			check(!old.Visible() && old.Widget() == nil && closed == 1 && completion(win) == nil, "completion target did not expire exactly once")
			check(foreign.Widget().Root() == sharedRoot, "foreign client did not reuse the ordinary Popover Root")
			foreign.Hide()
			key(events.KeyEnter, 0)
			check(doc.Text() == "tr\n", "hidden completion consumed Enter after shared replacement")
			key(events.KeyZ, primary)
			check(doc.Text() == "tr", "normal newline undo failed")
			key(events.KeyF2, 0)
			stage++
		case 3:
			current := completion(win)
			if current == nil {
				return
			}
			check(old.DispatchEvent(events.KeyEvent{EventType: events.KeyDown, Key: events.KeyEnter}) != nil, "expired target accepted input")
			foreign.SetStyleName("expired-client-style")
			foreign.Hide()
			foreign.Destroy()
			check(current.Visible() && len(win.Popovers()) == 1 && completion(win) == current && current.Widget().Root() == sharedRoot && current.StyleName() == "sourceview.completion" && doc.Text() == "tr", "old client or target changed the newer completion")
			key(events.KeyEnter, 0)
			check(doc.Text() == "true", "fresh completion did not accept expected JSON candidate")
			key(events.KeyZ, primary)
			check(doc.Text() == "tr" && len(win.Popovers()) == 0, "completion acceptance undo or close failed")
			rounds++
			if rounds < 3 {
				stage = 1
			} else {
				stage++
			}
		case 4:
			first, replacement := gui.NewSharedPopover(other), gui.NewSharedPopover(other)
			first.SetWidget(gui.NewLabel("Reentrant close origin"))
			replacement.SetWidget(gui.NewLabel("Reentrant close winner"))
			connection := first.ConnectClosed(func() { must(replacement.Show()) })
			must(first.Show())
			key(events.KeyF2, 0)
			connection.Disconnect()
			check(replacement.Visible() && replacement.Widget().Root() == sharedRoot && completion(win) == nil && doc.Text() == "tr", "superseded completion displaced the reentrant winner")
			first.Destroy()
			check(replacement.Visible(), "old client cleanup closed the reentrant winner")
			replacement.Destroy()
			key(events.KeyEnter, 0)
			check(doc.Text() == "tr\n", "canceled completion intercepted normal Enter")
			key(events.KeyZ, primary)
			key(events.KeyF2, 0)
			stage++
		case 5:
			current := completion(win)
			if current == nil {
				return
			}
			check(current.Widget().Root() == sharedRoot, "cancellation discarded the cached Root")
			key(events.KeyEnter, 0)
			check(doc.Text() == "true", "completion could not recover after cancellation")
			key(events.KeyZ, primary)
			stage++
		case 6:
			key(events.KeyF6, 0)
			check(!v.Focused() && v.ContainsFocus() && win.FocusedWidget().Surface() == win, "go-to panel host/focus failed")
			stage++
		case 7:
			check(win.FocusedWidget().Rect().Width > 0, "go-to panel was not allocated")
			key(events.KeyEscape, 0)
			check(v.Focused(), "go-to Escape did not restore editor focus")
			key(events.KeyF7, 0)
			check(!v.Focused() && v.ContainsFocus(), "find did not focus its input")
			stage++
		case 8:
			key(events.KeyEscape, 0)
			check(v.Focused() && len(win.Popovers()) == 0 && doc.Text() == "tr", "final editor state changed")
			nested = source.NewSourceView()
			nested.SetAutomaticCompletion(false)
			nested.SetShowLineNumbers(false)
			nested.SetFoldingEnabled(false)
			nested.Document().SetText("tr")
			must(nested.Document().SetLanguage(language.JSON))
			nested.SetSelection(source.TextSelection{Anchor: 2, Caret: 2})
			bindings := nested.KeyBindings()
			bindings[source.CommandComplete] = []gui.KeyGesture{{Key: gui.KeyF2}}
			must(nested.SetKeyBindings(bindings))
			nested.ConnectError(func(err error) { log.Fatal(err) })
			parent = gui.NewPopover(other, nil)
			parent.SetWidget(nested)
			must(parent.Show())
			stage++
		case 9:
			if nested.Rect().Width == 0 {
				return
			}
			r := nested.Snapshot().Bounds
			point := geometry.Point{X: r.X + 100, Y: r.Y + 18}
			must(parent.DispatchEvent(events.PointerEvent{EventType: events.PointerDown, Position: point, Button: events.PointerButtonLeft, Buttons: events.PointerButtonLeftDown}))
			must(parent.DispatchEvent(events.PointerEvent{EventType: events.PointerUp, Position: point, Button: events.PointerButtonLeft}))
			check(nested.Focused(), "normal popup pointer input did not focus nested editor")
			must(parent.DispatchEvent(events.KeyEvent{EventType: events.KeyDown, Key: events.KeyF2}))
			stage++
		case 10:
			nestedTarget = completion(win)
			if nestedTarget == nil {
				return
			}
			nestedRoot = nestedTarget.Widget().Root()
			check(parent.Visible() && nested.Root() == parent && nestedRoot != parent && nestedRoot != sharedRoot && len(win.Popovers()) == 2, "nested completion replaced its parent or reused another host cache")
			must(parent.DispatchEvent(events.KeyEvent{EventType: events.KeyDown, Key: events.KeyEnter}))
			check(parent.Visible() && nested.Document().Text() == "true" && doc.Text() == "tr" && len(win.Popovers()) == 1, "nested completion acceptance changed its parent or the window editor")
			check(nestedTarget.DispatchEvent(events.KeyEvent{EventType: events.KeyDown, Key: events.KeyEnter}) != nil, "expired nested completion accepted input")
			must(parent.DispatchEvent(events.KeyEvent{EventType: events.KeyDown, Key: events.KeyMenu}))
			stage++
		case 11:
			var menu gui.PopoverTarget
			for _, target := range win.Popovers() {
				if target.Widget().Root() == nestedRoot {
					menu = target
				}
			}
			if menu == nil {
				return
			}
			check(parent.Visible() && len(win.Popovers()) == 2, "nested menu replaced its parent")
			must(menu.DispatchEvent(events.KeyEvent{EventType: events.KeyDown, Key: events.KeyEscape}))
			check(parent.Visible() && len(win.Popovers()) == 1, "closing nested menu closed its parent")
			parent.Destroy()
			check(len(win.Popovers()) == 0 && nested.Root() == nil && doc.Text() == "tr", "parent destruction retained a nested presentation or changed another view")
			// Popover 卸载后内容可复用；窗口负责最终销毁其控件树。
			box.AddChild(nested)
			check(nested.Root() == win && !nested.Destroyed(), "detached editor could not be reused by its window")
			check(win.SetFocusedWidget(v), "cannot restore window editor focus")
			win.Destroy()
			check(nested.Destroyed() && v.Destroyed(), "window did not destroy its editor content")
			done = true
			timer.Stop()
			fmt.Printf("PASS goui-integration OS=%s basic=%t dark=%t rounds=%d\n", runtime.GOOS, *basicTheme, *dark, rounds)
			app.Quit()
		}
	})
	must(timer.Start(80 * time.Millisecond))
	must(app.Run())
	check(done, "window closed before verification completed")
}
