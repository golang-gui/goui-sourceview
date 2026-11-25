// 编辑器外框与滚动条组合验证。需要桌面、原生字体和事件循环。
// 启动：XMODIFIERS=@im=none GOUI_PLAT_PAINTER=software GOUI_PLAT_SCALE=1
// go run ./tests/window/editor/frame；分别以 1、1.5、2 倍运行。
// -theme basic/light/dark 选择样式；-inspect 在自动断言通过后保留窗口。
// 初始为 Integrated 窗口中的 TextView、SourceView，各有双向滚动条。
// 等待异步正文测量和双向滚动条分配完成后，才记录聚焦前的视口基线。
// 正常 DispatchEvent 输入依次验证点击聚焦、滚轮、两轴拖动、焦点转移；
// 再验证禁用、自动换行隐藏横条、短文本隐藏双条及主题切换后重新布局。
// TextView／SourceView 另验证宽首行／短次行：短行向窗口外拖选不横滚，长行仍横滚。
// 每步断言视口、两条滚动条都在同一外框内，聚焦/禁用不改变正文宽高，
// 语义树仅暴露真实正文，滚动范围和拖动后偏移符合预期。
// 另以正常指针事件进入/离开 SourceView、切换焦点，断言状态和视口不变；
// RenderWidget 以 2× 采样外框顶部直边中心，比较官方主题不透明边框的 NRGBA，零误差。
// 采样避开圆角和抗锯齿边缘，不依赖字体金图；不代替桌面合成器的外观检查。
// 自动验证通过后关闭；超时、提前关闭或断言失败返回非零。手动检查时滚动、
// 缩放窗口并在两编辑器间切换焦点，边框及圆角不得被正文或滚动条覆盖。
// 各平台/绘制后端需各自原生运行；本程序不代表真实 IME 或混合 DPI 验收。
// 不访问剪贴板、文件或系统设置；重启复位，关闭窗口退出。
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"os"
	"runtime"
	"strings"
	"time"

	source "github.com/golang-gui/goui-sourceview/sourceview"
	"github.com/golang-gui/goui/core/geometry"
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/layout"
	"github.com/golang-gui/goui/platform/events"
	"github.com/golang-gui/goui/style"
	"github.com/golang-gui/goui/theme/basic"
	"github.com/golang-gui/goui/theme/modern"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func check(ok bool, message string) {
	if !ok {
		panic(message)
	}
}
func near(a, b float32) bool { return math.Abs(float64(a-b)) < .001 }

func main() {
	runtime.LockOSThread()
	mode := flag.String("theme", "light", "basic, light or dark")
	inspect := flag.Bool("inspect", false, "keep the verified window open")
	flag.Parse()
	app, err := gui.NewApplication("org.golang-gui.SourceViewFrame")
	must(err)
	sheet := func() style.StyleSheet {
		if *mode == "basic" {
			return basic.Sheet()
		}
		return modern.Sheet(modern.Options{Dark: *mode == "dark"})
	}
	app.SetStyleSheet(sheet())
	win, err := app.NewWindow(&gui.WindowOptions{Size: geometry.Size{Width: 1000, Height: 460}, Chrome: gui.WindowChromeIntegrated})
	must(err)
	defer win.Destroy()
	win.SetMinSize(geometry.Size{Width: 600, Height: 240})
	must(win.SetTitle("Editor frames — TextView / SourceView"))
	plain, code := gui.NewTextView(), source.NewSourceView()
	plain.SetWrapMode(gui.WrapNone)
	code.SetWrapMode(source.WrapNone)
	code.SetAutomaticCompletion(false)
	text := strings.Repeat("A line with enough text to overflow: "+strings.Repeat("word ", 240)+"\n", 80)
	plain.Model().SetText(text)
	code.Document().SetText(text)
	editors := []gui.Widget{plain, code}
	hosts := []*gui.ScrollView{gui.NewScrollView(), gui.NewScrollView()}
	row := gui.NewLinearBox(layout.DirectionHorizontal)
	row.SetCrossAlign(layout.CrossStretch)
	row.SetSpacing(16)
	row.SetPadding(geometry.UniformInsets(12))
	row.SetMainWeight(1)
	for i, host := range hosts {
		host.SetStyleName([]string{"text-view", "source-view"}[i])
		host.SetChild(editors[i])
		row.AddChild(host)
	}
	box := gui.NewLinearBox(layout.DirectionVertical)
	box.SetCrossAlign(layout.CrossStretch)
	bar := gui.NewHeaderBar()
	bar.SetChild(gui.NewLabel("TextView / SourceView — shared editor frames"))
	box.AddChild(bar)
	box.AddChild(row)
	probeRoot := gui.NewOverlay()
	probeRoot.SetChild(box)
	probeRoot.AddOverlay(&painterProbe{})
	win.SetWidget(probeRoot)
	must(win.Show())
	click := func(point geometry.Point) {
		for _, kind := range []events.EventType{events.PointerDown, events.PointerUp} {
			must(win.DispatchEvent(events.PointerEvent{EventType: kind, Button: events.PointerButtonLeft, Position: point}))
		}
	}
	viewport := func(i int) geometry.Rectangle { return hosts[i].Children()[0].Rect() }
	barOf := func(i int, direction layout.Direction) *gui.ScrollBar {
		for _, w := range hosts[i].Children() {
			if b, ok := w.(*gui.ScrollBar); ok && b.Orientation() == direction {
				return b
			}
		}
		panic("missing structural scrollbar")
	}
	verifyFocusFrame := func(focused, hovered bool) {
		host := hosts[1]
		check(code.Focused() == focused && host.ContainsFocus() == focused, "pointer movement changed editor focus")
		check(host.State().Has(style.Hovered) == hovered, "frame hover state did not follow pointer")
		state := host.State()
		if focused {
			state |= style.Focused
		}
		want := sheet().Resolve(style.Sel{Name: "text-view", Part: "frame", State: state})
		edge, _ := want.BorderColor()
		width, _ := want.BorderWidth()
		wantColor := color.NRGBAModel.Convert(edge).(color.NRGBA)
		check(width > 0 && wantColor.A == 255, "frame probe requires an opaque official border")
		img, err := gui.RenderWidget(host, 2)
		must(err)
		bounds := img.Bounds()
		// 2× 下直边中部像素完整落在边框内，颜色不受圆角或文字抗锯齿影响。
		got := color.NRGBAModel.Convert(img.At(bounds.Min.X+bounds.Dx()/2, bounds.Min.Y+int(width))).(color.NRGBA)
		check(got == wantColor, fmt.Sprintf("frame color: focused=%t hovered=%t got=%v want=%v", focused, hovered, got, wantColor))
	}
	verify := func() {
		for i, host := range hosts {
			inset := float32(1)
			if *mode != "basic" {
				inset = 3 + 4*(1-1/math.Sqrt2)
			}
			v := viewport(i)
			check(near(v.X, inset) && near(v.Y, inset), fmt.Sprintf("wrong viewport origin: %v, inset %g", v, inset))
			h, b := host.Rect(), host.Snapshot()
			check(len(b.Children) == 1, "frame changed semantic children")
			for _, w := range host.Children() {
				if !w.Visible() {
					continue
				}
				r := w.Rect()
				check(r.X >= inset-.001 && r.Y >= inset-.001 && r.X+r.Width <= h.Width-inset+.001 && r.Y+r.Height <= h.Height-inset+.001, "viewport/bar outside editor frame")
			}
		}
	}
	drag := func(i int, direction layout.Direction) {
		b := barOf(i, direction).Snapshot().Bounds
		p := geometry.Point{X: b.X + b.Width/2, Y: b.Y + 8}
		if direction == layout.DirectionHorizontal {
			p = geometry.Point{X: b.X + 8, Y: b.Y + b.Height/2}
		}
		must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerDown, Button: events.PointerButtonLeft, Position: p}))
		if direction == layout.DirectionVertical {
			p.Y += 80
		} else {
			p.X += 80
		}
		must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerMove, Buttons: events.PointerButtonLeftDown, Position: p}))
		must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerUp, Button: events.PointerButtonLeft, Position: p}))
	}
	timer := app.NewTimer()
	defer timer.Stop()
	stage, frames, previous := 0, 0, 0
	focusStage := 0
	dragChecks := 0
	var outside geometry.Point
	done := false
	var stable [2]geometry.Rectangle
	win.ConnectFrame(func(time.Time) { frames++ })
	deadline := time.Now().Add(30 * time.Second)
	timer.ConnectTimeout(func() {
		if !time.Now().Before(deadline) {
			check(false, fmt.Sprintf("timeout at stage %d focus=%d frames=%d overflow=%g/%g,%g/%g", stage, focusStage, frames,
				hosts[0].Snapshot().MaxScrollX, hosts[0].Snapshot().MaxScrollY, hosts[1].Snapshot().MaxScrollX, hosts[1].Snapshot().MaxScrollY))
		}
		must(win.RequestPaint())
		if frames == previous {
			return
		}
		previous = frames
		if focusStage == 0 {
			for i, host := range hosts {
				info := host.Snapshot()
				if info.MaxScrollX <= 0 || info.MaxScrollY <= 0 {
					return // Deferred measurement can still introduce a scrollbar.
				}
				for _, direction := range []layout.Direction{layout.DirectionHorizontal, layout.DirectionVertical} {
					bar := barOf(i, direction)
					if !bar.Visible() || bar.Rect().Width <= 0 || bar.Rect().Height <= 0 {
						return
					}
				}
			}
		}
		// A frame callback can precede the first usable native allocation.
		// Validate the frame only after both editors and bars are ready.
		verify()
		if focusStage < 5 {
			pointer := func(i int) geometry.Point {
				r := editors[i].Snapshot().Bounds
				return geometry.Point{X: r.X + 100, Y: r.Y + 14}
			}
			move := func(p geometry.Point) {
				must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerMove, Position: p}))
			}
			switch focusStage {
			case 0:
				stable[1] = viewport(1)
				click(pointer(1))
				move(pointer(0))
			case 1:
				verifyFocusFrame(true, false)
				move(pointer(1))
			case 2:
				verifyFocusFrame(true, true)
				move(pointer(0))
			case 3:
				verifyFocusFrame(true, false)
				click(pointer(0))
				move(pointer(1))
			case 4:
				verifyFocusFrame(false, true)
				r := hosts[1].Snapshot().Bounds
				move(geometry.Point{X: r.X - 8, Y: r.Y + 14})
				verifyFocusFrame(false, false)
				log.Print("PASS focused hover/leave and unfocused frame colors")
			}
			check(viewport(1) == stable[1], fmt.Sprintf("pointer/focus changed content bounds at focus step %d: before=%+v after=%+v", focusStage, stable[1], viewport(1)))
			focusStage++
			return
		}
		switch stage {
		case 0:
			for _, host := range hosts {
				if info := host.Snapshot(); info.MaxScrollX == 0 || info.MaxScrollY == 0 {
					return // 等待正文的事件循环分步测量完成，仍受总超时约束。
				}
			}
			for i, host := range hosts {
				check(host.Snapshot().MaxScrollX > 0 && host.Snapshot().MaxScrollY > 0, "initial text lacks two-axis overflow")
				stable[i] = viewport(i)
			}
			r := plain.Snapshot().Bounds
			click(geometry.Point{X: r.X + 100, Y: r.Y + 14})
		case 1:
			check(plain.Focused() && hosts[0].ContainsFocus(), "click did not focus editor/frame")
			check(viewport(0) == stable[0], "focus reflowed content")
			r := plain.Snapshot().Bounds
			must(win.DispatchEvent(events.WheelEvent{Position: geometry.Point{X: r.X + 100, Y: r.Y + 100}, DeltaY: 50}))
		case 2:
			check(hosts[0].ScrollY() > 0, "framed viewport did not receive wheel")
			for i, host := range hosts {
				host.SetScrollY(0)
				drag(i, layout.DirectionVertical)
			}
		case 3:
			for i, host := range hosts {
				check(host.ScrollY() > 0, "framed vertical thumb did not drag")
				host.SetScrollX(0)
				drag(i, layout.DirectionHorizontal)
			}
		case 4:
			for _, host := range hosts {
				check(host.ScrollX() > 0, "framed horizontal thumb did not drag")
			}
			r := code.Snapshot().Bounds
			click(geometry.Point{X: r.X + 100, Y: r.Y + 14})
		case 5:
			check(code.Focused() && !hosts[0].ContainsFocus() && hosts[1].ContainsFocus(), "frame retained stale focus")
			check(viewport(0) == stable[0] && viewport(1) == stable[1], "focus transfer changed viewport")
			hosts[0].SetEnabled(false)
		case 6:
			check(viewport(0) == stable[0], "disabled frame changed content size")
			hosts[0].SetEnabled(true)
			plain.SetWrapMode(gui.WrapWordChar)
			code.SetWrapMode(source.WrapWordChar)
		case 7:
			for i := range hosts {
				check(!barOf(i, layout.DirectionHorizontal).Visible() && barOf(i, layout.DirectionVertical).Visible(), "wrapping did not hide only the horizontal bar")
			}
			plain.Model().SetText("short")
			code.Document().SetText("short")
		case 8:
			for i, host := range hosts {
				check(!barOf(i, layout.DirectionHorizontal).Visible() && !barOf(i, layout.DirectionVertical).Visible(), "short text retained a scrollbar")
				check(host.ScrollX() == 0 && host.ScrollY() == 0, "short text retained an offset")
			}
			if *mode == "basic" {
				*mode = "light"
			} else {
				*mode = "basic"
			}
			app.SetStyleSheet(sheet())
		case 9:
			code.SetWrapMode(source.WrapNone)
			code.SetShowLineNumbers(false)
			code.SetFoldingEnabled(false)
			code.Document().SetText(strings.Repeat("W", 20_000) + "\nshort")
			hosts[1].SetScrollX(0)
			hosts[1].SetScrollY(0)
		case 10:
			r := code.Snapshot().Bounds
			p := geometry.Point{X: r.X + 15, Y: r.Y + 30}
			outside = geometry.Point{X: r.X + r.Width + 80, Y: p.Y}
			must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerDown, Button: events.PointerButtonLeft, Position: p}))
			check(code.Selection().Caret >= 20_001 && code.Selection().Caret < 20_006, "pointer did not start in the short second line")
			must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerMove, Buttons: events.PointerButtonLeftDown, Position: outside}))
		case 11:
			check(hosts[1].ScrollX() == 0, "short second-line drag scrolled horizontally")
			check(code.Selection().Range().End == 20_006, "short second-line drag missed its end")
			dragChecks++
			if dragChecks < 3 {
				return
			}
			must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerUp, Button: events.PointerButtonLeft, Position: outside}))
			r := code.Snapshot().Bounds
			p := geometry.Point{X: r.X + 15, Y: r.Y + 14}
			outside = geometry.Point{X: r.X + r.Width + 80, Y: p.Y}
			must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerDown, Button: events.PointerButtonLeft, Position: p}))
			must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerMove, Buttons: events.PointerButtonLeftDown, Position: outside}))
		case 12:
			if hosts[1].ScrollX() == 0 {
				return
			}
			check(code.Selection().Caret < 20_001 && code.Selection().Caret > 30, "long-line drag lost its selection")
			must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerUp, Button: events.PointerButtonLeft, Position: outside}))
			log.Print("PASS short-line drag stops horizontal scrolling; long-line drag continues")
		case 13:
			plain.SetWrapMode(gui.WrapNone)
			plain.Model().SetText(strings.Repeat("W", 20_000) + "\nshort")
			hosts[0].SetScrollX(0)
			hosts[0].SetScrollY(0)
			dragChecks = 0
		case 14:
			r := plain.Snapshot().Bounds
			// 两行均为同一 ASCII 字体，按实际内容高度取第二行中心，不能假定 20-DIP 行高。
			lineHeight := (plain.ContentSize().Height - plain.Padding().Vertical()) / 2
			p := geometry.Point{X: r.X + 15, Y: r.Y + plain.Padding().Top + 1.5*lineHeight}
			outside = geometry.Point{X: r.X + r.Width + 80, Y: p.Y}
			must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerDown, Button: events.PointerButtonLeft, Position: p}))
			check(plain.Selection().Caret >= 20_001 && plain.Selection().Caret < 20_006, "TextView pointer missed the short second line")
			must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerMove, Buttons: events.PointerButtonLeftDown, Position: outside}))
		case 15:
			check(hosts[0].ScrollX() == 0, "TextView short second-line drag scrolled horizontally")
			check(plain.Selection().Range().End == 20_006, "TextView short-line drag missed EOF")
			dragChecks++
			if dragChecks < 3 {
				return
			}
			must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerUp, Button: events.PointerButtonLeft, Position: outside}))
			r := plain.Snapshot().Bounds
			lineHeight := (plain.ContentSize().Height - plain.Padding().Vertical()) / 2
			p := geometry.Point{X: r.X + 15, Y: r.Y + plain.Padding().Top + lineHeight/2}
			outside = geometry.Point{X: r.X + r.Width + 80, Y: p.Y}
			must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerDown, Button: events.PointerButtonLeft, Position: p}))
			must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerMove, Buttons: events.PointerButtonLeftDown, Position: outside}))
		case 16:
			if hosts[0].ScrollX() == 0 {
				return
			}
			check(plain.Selection().Caret < 20_001 && plain.Selection().Caret > 30, "TextView long-line drag lost its selection")
			must(win.DispatchEvent(events.PointerEvent{EventType: events.PointerUp, Button: events.PointerButtonLeft, Position: outside}))
			log.Print("PASS TextView short-line drag stops; long-line drag continues")
		case 17:
			done = true
			log.Print("PASS editor frame geometry, focus stability, wheel, both thumb drags, disabled, wrapping, content shrink and theme invalidation")
			if *inspect {
				plain.SetWrapMode(gui.WrapNone)
				code.SetWrapMode(source.WrapNone)
				plain.Model().SetText(text)
				code.Document().SetText(text)
				*mode = "light"
				app.SetStyleSheet(sheet())
				timer.Stop()
				return
			}
			win.Destroy()
		}
		stage++
	})
	must(timer.Start(200 * time.Millisecond))
	app.Run()
	check(done, "frame verification aborted")
}

// 非布局装饰，仅观察窗口实际使用的绘图后端与缩放。
type painterProbe struct {
	gui.WidgetBase
	reported bool
}

func (p *painterProbe) Measure(c layout.Constraint) layout.Measurement {
	return layout.Measured(c.Clamp(geometry.Size{Width: 1, Height: 1}))
}
func (p *painterProbe) Paint(draw gui.Painter) {
	if p.reported {
		return
	}
	p.reported = true
	img, err := draw.NewImage(image.NewRGBA(image.Rect(0, 0, 1, 1)))
	must(err)
	name := fmt.Sprintf("%T", img)
	img.Destroy()
	prefer := os.Getenv("GOUI_PLAT_PAINTER")
	if prefer == "software" || prefer == "opengl" {
		check(strings.Contains(name, prefer+"."), "requested painter unavailable: "+name)
	}
	log.Printf("actual painter image=%s scale=%g", name, draw.PixelScale())
}
