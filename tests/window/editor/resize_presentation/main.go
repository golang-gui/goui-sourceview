// Continuous resize presentation regression. Requires a native desktop/WM and fonts.
// Run: XMODIFIERS=@im=none GOUI_PLAT_PAINTER=software GOUI_PLAT_SCALE=1 go run ./tests/window/editor/resize_presentation
// Repeat with opengl and scale 1.5. Initial state: wrapped source at the left of
// a draggable divider. A timer sends normal Window.DispatchEvent pointer drags,
// including reversals, for short lines, wrapped paragraphs and a paged long line.
// Every actual Paint during each drag must draw source text. After release,
// layout must settle; an ordinary pointer click must use current caret geometry,
// then normal Window.CommitText delivery, undo and redo must preserve the document. A second view of
// the document verifies view isolation. Window destruction must release layouts.
// -slow delays individual native layout creations to exercise multi-frame work;
// -negative records missing-text frames and requires at least one (old-code control).
// -basic/-dark select appearance; -selected retains multiple selections while
// resizing. -hold leaves the final window open for external X11 pixel sampling.
// PASS closes the window. Early close, timeout or assertion fails. No clipboard,
// user files, settings or existing debugger sessions are touched. Restart resets.
// Physical IME and Windows/macOS native behavior require their own runs.
package main

import (
	"flag"
	"fmt"
	"log"
	"runtime"
	"strings"
	"time"

	source "github.com/golang-gui/goui-sourceview/sourceview"
	"github.com/golang-gui/goui/core/geometry"
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/layout"
	"github.com/golang-gui/goui/platform/events"
	"github.com/golang-gui/goui/platform/typography"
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

type observedApp struct {
	gui.Application
	context *observedContext
}

func (a observedApp) Typography() typography.Context { return a.context }

type observedContext struct {
	typography.Context
	created, destroyed int
	slow               bool
}

func (c *observedContext) NewTextLayout(t string, f typography.TextFormat, w, h float32) (typography.TextLayout, error) {
	if c.slow && strings.Contains(t, "SOURCE") {
		time.Sleep(3 * time.Millisecond)
	}
	l, err := c.Context.NewTextLayout(t, f, w, h)
	if err != nil {
		return nil, err
	}
	c.created++
	return &observedLayout{TextLayout: l, context: c}, nil
}

type observedLayout struct {
	typography.TextLayout
	context *observedContext
	dead    bool
}

func (l *observedLayout) Destroy() {
	check(!l.dead, "native layout destroyed twice")
	l.dead = true
	l.context.destroyed++
	l.TextLayout.Destroy()
}

type paintedView struct {
	*source.SourceView
	checking, negative bool
	frames, missing    int
	short              bool
}
type paintedText struct {
	gui.Painter
	text bool
	maxY float32
}

func (p *paintedText) DrawTextLayout(at geometry.Point, l typography.TextLayout) {
	if strings.Contains(l.Text(), "SOURCE") {
		p.text = true
		p.maxY = max(p.maxY, at.Y)
	}
	p.Painter.DrawTextLayout(at, l)
}
func (v *paintedView) Paint(p gui.Painter) {
	o := &paintedText{Painter: p}
	v.SourceView.Paint(o)
	if v.checking {
		v.frames++
		if !o.text {
			v.missing++
			check(v.negative, "resize presented a background-only source frame")
		}
		if v.short {
			check(v.negative || o.maxY > v.Rect().Height*.6, "resize presented only a partial set of visible source lines")
		}
	}
}
func pending(v *source.SourceView) bool {
	a := v.Snapshot().Attributes["goui.sourceview"].(map[string]any)
	return a["layoutPending"].(bool)
}
func main() {
	runtime.LockOSThread()
	slow := flag.Bool("slow", false, "delay native layout")
	basicTheme := flag.Bool("basic", false, "Basic theme")
	dark := flag.Bool("dark", false, "Modern dark theme")
	selected := flag.Bool("selected", false, "retain multiple selections while resizing")
	negative := flag.Bool("negative", false, "expect old-code blank frames")
	hold := flag.Duration("hold", 0, "hold final frame")
	flag.Parse()
	app, err := gui.NewApplication("org.golanggui.SourceViewResizePresentation")
	must(err)
	ctx := &observedContext{Context: app.Typography(), slow: *slow}
	gui.App = observedApp{app, ctx}
	app.SetStyleSheet(modern.Sheet(modern.Options{Dark: *dark}))
	if *basicTheme {
		app.SetStyleSheet(basic.Sheet())
	}
	win, err := app.NewWindow(&gui.WindowOptions{Size: geometry.Size{Width: 1100, Height: 520}})
	must(err)
	defer win.Destroy()
	must(win.SetTitle("SourceView continuous resize presentation"))
	v := source.NewSourceView()
	v.SetWrapMode(source.WrapWordChar)
	v.SetShowLineNumbers(false)
	v.SetFoldingEnabled(false)
	v.SetAutomaticCompletion(false)
	v.ConnectError(func(err error) { panic(err) })
	observed := &paintedView{SourceView: v, negative: *negative, short: true}
	left := gui.NewScrollView()
	left.SetStyleName("source-view")
	left.SetChild(observed)
	setWidth := func(w float32) { left.SetMinSize(geometry.Size{Width: w}); left.SetMaxSize(geometry.Size{Width: w}) }
	setWidth(620)
	handle := gui.NewBorderBox()
	handle.SetMinSize(geometry.Size{Width: 12})
	handle.SetMaxSize(geometry.Size{Width: 12})
	drag := gui.NewDragEventController()
	drag.SetThreshold(0)
	drag.ConnectUpdate(func(_ gui.EventContext, i gui.DragInfo) {
		setWidth(max(260, min(790, handle.Snapshot().Bounds.X+i.Position.X-6)))
	})
	handle.AddEventController(drag)
	other := source.NewSourceView()
	other.SetDocument(v.Document())
	other.SetShowLineNumbers(false)
	other.SetAutomaticCompletion(false)
	right := gui.NewScrollView()
	right.SetStyleName("source-view")
	right.SetChild(other)
	right.SetMainWeight(1)
	box := gui.NewLinearBox(layout.DirectionHorizontal)
	box.SetCrossAlign(layout.CrossStretch)
	box.AddChild(left)
	box.AddChild(handle)
	box.AddChild(right)
	win.SetWidget(box)
	texts := []string{strings.Repeat("SOURCE short unchanged line\n", 80), strings.Repeat("SOURCE wrapped words 中文 é ", 200) + "\nSOURCE tail", strings.Repeat("SOURCE paged long words 中文 ", 5000)}
	v.Document().SetText(texts[0])
	must(win.Show())
	point := func() geometry.Point { r := handle.Snapshot().Bounds; return geometry.Point{X: r.X + 6, Y: r.Y + 90} }
	send := func(kind events.EventType, p geometry.Point, buttons events.PointerButtons) {
		must(win.DispatchEvent(events.PointerEvent{EventType: kind, Position: p, Button: events.PointerButtonLeft, Buttons: buttons}))
	}
	click := func(p geometry.Point) { send(events.PointerDown, p, 0); send(events.PointerUp, p, 0) }
	timer := app.NewTimer()
	defer timer.Stop()
	stage, fixture, step, stable := 0, 0, 0, 0
	var origin geometry.Point
	var held time.Time
	complete := false
	deadline := time.Now().Add(90 * time.Second)
	timer.ConnectTimeout(func() {
		check(time.Now().Before(deadline), fmt.Sprintf("timeout stage=%d fixture=%d", stage, fixture))
		must(win.RequestPaint())
		switch stage {
		case 0:
			win.SetFocusedWidget(v)
			if *selected && len(v.Selections()) < 2 {
				must(v.SetSelections([]source.TextSelection{{Anchor: 0, Caret: 6}, {Anchor: 7, Caret: 12}}))
			}
			if pending(v) {
				stable = 0
				return
			}
			stable++
			if stable < 5 {
				return
			}
			stable = 0
			observed.checking = true
			log.Printf("DRAG fixture=%d bounds=%+v", fixture, v.Snapshot().Bounds)
			origin = point()
			send(events.PointerDown, origin, 0)
			stage = 1
			step = 0
		case 1:
			delta := float32(step * 7)
			if step > 44 {
				delta = float32((88 - step) * 7)
			}
			send(events.PointerMove, geometry.Point{X: origin.X - delta, Y: origin.Y}, events.PointerButtonLeftDown)
			step++
			if step == 89 {
				send(events.PointerUp, point(), 0)
				stage = 2
			}
		case 2:
			if pending(v) {
				stable = 0
				return
			}
			stable++
			if stable < 5 {
				return
			}
			stable = 0
			observed.checking = false
			log.Printf("SETTLED fixture=%d frames=%d missing=%d", fixture, observed.frames, observed.missing)
			check(observed.frames > 40, "drag did not produce enough real paint frames")
			// Measure the independent ASCII prefix, then hit byte 3 in the new width.
			f := typography.TextFormat{Font: typography.FontInfo{Family: "monospace", Size: 12}}
			l, err := ctx.Context.NewTextLayout("SOU", f, 1000, 1000)
			must(err)
			w, h := l.MeasureSize()
			l.Destroy()
			r := v.Snapshot().Bounds
			click(geometry.Point{X: r.X + 6 + w, Y: r.Y + 6 + h/2})
			check(v.Selection().Caret == 3, fmt.Sprintf("current-width click caret=%d, want 3", v.Selection().Caret))
			must(win.CommitText("Z"))
			check(strings.HasPrefix(v.Document().Text(), "SOUZRCE"), "text input lost current source")
			check(v.Undo(), "undo unavailable")
			check(v.Document().Text() == texts[fixture], "undo after resize changed source")
			check(v.Redo(), "redo unavailable")
			check(other.Document().Text() == v.Document().Text(), "shared document views diverged")
			fixture++
			observed.short = fixture == 0
			if fixture == len(texts) {
				stage = 3
				held = time.Now()
				return
			}
			v.Document().SetText(texts[fixture])
			stage = 0
		case 3:
			if time.Since(held) < *hold {
				return
			}
			if *negative {
				check(observed.missing > 0, "negative control did not reproduce blank frames")
			} else {
				check(observed.missing == 0, "missing source frames")
			}
			complete = true
			win.Destroy()
			check(ctx.created == ctx.destroyed, fmt.Sprintf("native resource leak: %d created / %d destroyed", ctx.created, ctx.destroyed))
			log.Printf("PASS resize presentation: frames=%d missing=%d typography=%s slow=%t negative=%t", observed.frames, observed.missing, ctx.Name(), *slow, *negative)
		}
	})
	must(timer.Start(16 * time.Millisecond))
	app.Run()
	check(complete, "resize presentation verification aborted")
}
