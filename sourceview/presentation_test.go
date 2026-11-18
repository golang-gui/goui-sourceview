package sourceview

import (
	"image/color"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/golang-gui/goui-sourceview/scheme"
	"github.com/golang-gui/goui/core/geometry"
	"github.com/golang-gui/goui/core/signal"
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/platform/typography"
	"github.com/golang-gui/goui/style"
)

type presentationTestContext struct{ *layoutWorkContext }

func (c presentationTestContext) NewTextLayout(s string, f typography.TextFormat, w, h float32) (typography.TextLayout, error) {
	l, err := c.layoutWorkContext.NewTextLayout(s, f, w, h)
	if err != nil {
		return nil, err
	}
	result := &presentationTestLayout{TextLayout: l}
	// Large fixtures use fixed 10-DIP advances and real line partitions, so
	// paged wrapping has independent, internally consistent seam metrics.
	if len(s) > 3000 && f.WrapMode != typography.WrapNone {
		line := typography.TextLine{Height: 20, Baseline: 15}
		x, y := float32(0), float32(0)
		for at, r := range s {
			if x+10 > w && x > 0 {
				line.Length, line.Width = at-line.Start, x
				result.lines = append(result.lines, line)
				x, y = 0, y+20
				line = typography.TextLine{Start: at, Y: y, Height: 20, Baseline: y + 15}
			}
			result.clusters = append(result.clusters, typography.TextCluster{Start: at, Length: utf8.RuneLen(r), X: x, Y: y, Width: 10, Height: 20, LineIndex: len(result.lines)})
			x += 10
			result.width = max(result.width, x)
		}
		line.Length, line.Width = len(s)-line.Start, x
		result.lines = append(result.lines, line)
		result.height = y + 20
	}
	return result, nil
}

type presentationTestLayout struct {
	typography.TextLayout
	changed       signal.Signal0
	lines         []typography.TextLine
	clusters      []typography.TextCluster
	width, height float32
	onDestroy     func()
}

func (l *presentationTestLayout) Destroy() {
	l.TextLayout.Destroy()
	if l.onDestroy != nil {
		l.onDestroy()
	}
}

func (l *presentationTestLayout) MeasureSize() (float32, float32) {
	if l.lines != nil {
		return l.width, l.height
	}
	return l.TextLayout.MeasureSize()
}
func (l *presentationTestLayout) MeasureMetrics() ([]typography.TextLine, []typography.TextCluster) {
	if l.lines != nil {
		return l.lines, l.clusters
	}
	return l.TextLayout.MeasureMetrics()
}

func (l *presentationTestLayout) ConnectChanged(fn func()) signal.Handle {
	return l.changed.Connect(fn)
}
func (l *presentationTestLayout) SetTextColor(start, length int, c color.Color) {
	l.TextLayout.SetTextColor(start, length, c)
	l.changed.Emit()
}

type presentationPaint struct {
	recordingPainter
	text  []typography.TextLayout
	clips []geometry.Rectangle
}

func (p *presentationPaint) DrawTextLayout(_ geometry.Point, l typography.TextLayout) {
	if l.(*presentationTestLayout).TextLayout.(*shapedLayout).dead {
		panic("paint used released native text")
	}
	p.text = append(p.text, l)
}
func (p *presentationPaint) SetClipRect(r geometry.Rectangle) { p.clips = append(p.clips, r) }

func presentationFixture(t *testing.T, rows int) (*SourceView, *layoutWorkContext) {
	v, c := layoutWorkFixture(t, rows)
	v.context = presentationContext{presentationTestContext{c}}
	v.Arrange(geometry.Rect(0, 0, 400, 200))
	for range 12 {
		v.layoutStep(time.Time{})
		v.LayoutVisible(v.viewport, v.offset)
	}
	v.Paint(&presentationPaint{})
	if v.presentation == nil {
		t.Fatal("fixture never committed a complete presentation")
	}
	return v, c
}

func TestContinuousResizeKeepsCompletePresentation(t *testing.T) {
	v, c := presentationFixture(t, 100)
	original := v.presentation
	want := len(original.layouts)
	if want < 5 {
		t.Fatal("fixture did not cover multiple visible paragraphs")
	}
	for i := range 40 {
		v.Arrange(geometry.Rect(0, 0, float32(410+i*3), 200))
		// Even partially prepared candidates must keep the whole previous view.
		c.delay = 3 * time.Millisecond
		v.layoutStep(time.Now().Add(time.Millisecond))
		before := c.created
		p := &presentationPaint{}
		v.Paint(p)
		if len(p.text) != want || v.presentation != original || c.created != before {
			t.Fatalf("resize frame %d mixed incomplete text or shaped during Paint: %d/%d", i, len(p.text), want)
		}
		for _, r := range p.clips {
			if r.X < 0 || r.Y < 0 || r.X+r.Width > 400 || r.Y+r.Height > 200 {
				t.Fatal("fallback clip escaped the old allocation", r)
			}
		}
		// The retained view and normal cache remain bounded over new widths.
		if c.created-c.destroyed > 3*want+3 {
			t.Fatal("continuous resizing grew native resources", c.created, c.destroyed)
		}
	}
	c.delay = 0
	for range 12 {
		v.layoutStep(time.Time{})
		v.LayoutVisible(v.viewport, v.offset)
	}
	p := &presentationPaint{}
	v.Paint(p)
	if v.presentation == original || len(p.text) != want {
		t.Fatal("complete new width never replaced old presentation")
	}
	if len(original.layouts) != 0 || len(original.commands) != 0 {
		t.Fatal("replaced presentation retained resources")
	}
}

func TestPagedResizeRetainsNativePagesAfterHelperInvalidation(t *testing.T) {
	v, c := presentationFixture(t, 1)
	v.Document().SetText(strings.Repeat("SOURCE words ", 7000))
	for range 20 {
		v.LayoutVisible(v.viewport, v.offset)
		v.layoutStep(time.Time{})
	}
	v.Paint(&presentationPaint{})
	old := v.presentation
	if old == nil {
		t.Fatal("paged view did not become complete")
	}
	var pages []*presentedLayout
	for l := range old.layouts {
		pages = append(pages, l)
	}
	for i := range 20 {
		v.Arrange(geometry.Rect(0, 0, float32(420+i*7), 200))
		before := c.created
		p := &presentationPaint{}
		v.Paint(p)
		if len(p.text) == 0 || v.presentation != old || c.created != before {
			t.Fatal("paged resize lost its previous native drawing")
		}
	}
	retired := false
	for _, l := range pages {
		retired = retired || l.retired
	}
	if !retired {
		t.Fatal("fixture did not invalidate the old helper's native pages")
	}
	v.dropLayouts()
	for _, l := range pages {
		if l.refs != 0 || !l.TextLayout.(*presentationTestLayout).TextLayout.(*shapedLayout).dead {
			t.Fatal("retired page leaked")
		}
	}
}

func TestResizePresentationRejectsChangedState(t *testing.T) {
	for _, name := range []string{"document", "selection", "scheme", "font", "scroll", "preedit", "rulers", "search"} {
		t.Run(name, func(t *testing.T) {
			v, _ := presentationFixture(t, 100)
			if name == "preedit" {
				focusBracketFixture(t, v)
				v.im = &resetContext{reset: func() {}}
				v.Paint(&presentationPaint{})
			}
			v.Arrange(geometry.Rect(0, 0, 300, 200))
			switch name {
			case "document":
				v.Document().SetText("replacement")
			case "selection":
				v.SetSelection(TextSelection{Caret: 3})
			case "scheme":
				v.SetScheme(scheme.Dark())
			case "font":
				v.invalidateLayout()
			case "scroll":
				v.LayoutVisible(v.viewport, geometry.Point{Y: 300})
			case "preedit":
				v.applyPreedit("中", 3)
				if v.projection == nil {
					t.Fatal("fixture did not start preedit")
				}
			case "rulers":
				if err := v.SetRulers([]int{80}); err != nil {
					t.Fatal(err)
				}
			case "search":
				v.SetSearch(SearchQuery{Text: "row"})
			}
			if v.paintPresentation(&presentationPaint{}) {
				t.Fatal("old visual state survived an incompatible change")
			}
		})
	}
}

func TestPresentationReleaseToleratesResourceReentry(t *testing.T) {
	v, _ := presentationFixture(t, 100)
	old := v.presentation
	for i := range 4 {
		v.Arrange(geometry.Rect(0, 0, float32(420+i*10), 200))
		v.layoutStep(time.Time{})
	}
	var retired *presentationTestLayout
	for l := range old.layouts {
		if l.retired {
			retired = l.TextLayout.(*presentationTestLayout)
			break
		}
	}
	if retired == nil {
		t.Fatal("fixture did not retire a presentation-only layout")
	}
	called := false
	retired.onDestroy = func() { called = true; v.dropLayouts() }
	for range 12 {
		v.layoutStep(time.Time{})
		v.LayoutVisible(v.viewport, v.offset)
	}
	v.Paint(&presentationPaint{})
	if !called || v.presentation != nil || len(old.layouts) != 0 || len(v.layouts) != 0 {
		t.Fatal("release callback left a stale presentation or layout")
	}
}

func TestPresentationScaleAndColdSnapshotUseCurrentGeometry(t *testing.T) {
	v, c := presentationFixture(t, 100)
	v.Arrange(geometry.Rect(0, 0, 300, 200))
	before := c.created
	if v.cachedParagraph(0) != nil {
		t.Fatal("old-width paragraph entered the current cache lookup")
	}
	v.Snapshot()
	if c.created != before {
		t.Fatal("snapshot shaped a missing current-width layout")
	}
	f := v.presentation
	f.scale = 2
	if v.paintPresentation(&presentationPaint{}) || len(f.layouts) != 0 {
		t.Fatal("scale change replayed or retained an old presentation")
	}
}

func TestPresentationNativeMutationAndBudgetRelease(t *testing.T) {
	v, _ := presentationFixture(t, 10)
	f := v.presentation
	for l := range f.layouts {
		l.SetTextColor(0, 1, color.Black)
		break
	}
	if !f.invalid {
		t.Fatal("mutating retained text did not invalidate the draw list")
	}
	v.Arrange(geometry.Rect(0, 0, 300, 200))
	if v.paintPresentation(&presentationPaint{}) || v.presentation != nil || len(f.layouts) != 0 {
		t.Fatal("invalid draw list was replayed or retained")
	}
	f = &presentationFrame{}
	for range presentationCommandLimit + 1 {
		f.add(func(gui.Painter) {})
	}
	if !f.invalid || len(f.commands) != presentationCommandLimit {
		t.Fatal("draw-list budget is not bounded")
	}
	f.release()
	f.release()
}

func TestUnchangedStyleNotificationPreservesCompleteResizePresentation(t *testing.T) {
	v, c := presentationFixture(t, 100)
	old := v.presentation
	v.Arrange(geometry.Rect(0, 0, 300, 200))
	v.highlightStyleEpoch++ // Same effective scheme/font/part colors, as on hover.
	c.delay = 3 * time.Millisecond
	v.layoutStep(time.Now().Add(time.Millisecond))
	p := &presentationPaint{}
	v.Paint(p)
	if v.presentation != old || len(p.text) != len(old.layouts) {
		t.Fatal("unchanged appearance discarded the complete view for a partial candidate")
	}
}

func TestChangedPartColorInvalidatesResizePresentation(t *testing.T) {
	v, _ := presentationFixture(t, 100)
	sheet := func(c color.NRGBA) style.StyleSheet {
		return style.Sheet(style.Name("source-view").Part("fold-toggle").ForegroundColor(c))
	}
	scope := themedScope(v, sheet(color.NRGBA{R: 255, A: 255}))
	v.StyleChanged()
	v.Paint(&presentationPaint{})
	f := v.presentation
	if f == nil {
		t.Fatal("initial appearance did not commit")
	}
	v.Arrange(geometry.Rect(0, 0, 300, 200))
	scope.SetStyleSheet(sheet(color.NRGBA{B: 255, A: 255}))
	v.StyleChanged()
	if f.invalid || f.state.scheme != v.appliedScheme {
		t.Fatal("fixture changed more than the independent part color")
	}
	if v.paintPresentation(&presentationPaint{}) {
		t.Fatal("changed part color replayed stale appearance")
	}
}

func TestLayoutPreparationUsesPostLayoutWidthAndSharedBudget(t *testing.T) {
	v, c := layoutWorkFixture(t, 100)
	v.Arrange(geometry.Rect(0, 0, 400, 200))
	q := &frameQueue{views: []*SourceView{v}}
	q.frame(time.Now())
	if len(c.requests) != 0 {
		t.Fatal("frame prepared the old viewport before allocation")
	}
	v.Arrange(geometry.Rect(0, 0, 270, 200))
	q.preparePaint()
	if len(c.requests) == 0 {
		t.Fatal("post-layout phase did not prepare the latest width")
	}
	for _, r := range c.requests {
		if r.width != v.paragraphWidth() {
			t.Fatal("post-layout phase shaped a stale width", r)
		}
	}
	v.Arrange(geometry.Rect(0, 0, 280, 200))
	before := c.created
	q.remaining = 0
	q.preparePaint()
	if c.created != before {
		t.Fatal("post-layout phase added a second root budget")
	}
}
