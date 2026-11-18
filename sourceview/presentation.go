package sourceview

import (
	"image/color"
	"slices"

	"github.com/golang-gui/goui-sourceview/internal/view"
	"github.com/golang-gui/goui-sourceview/scheme"
	"github.com/golang-gui/goui/core/geometry"
	"github.com/golang-gui/goui/core/signal"
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/platform/graphics"
	"github.com/golang-gui/goui/platform/typography"
)

const presentationCommandLimit = 65536
const presentationTextLimit = 8 * 1024 * 1024

// The view borrows the application's Context. Only layouts created through this
// facade are retained: no painter, widget, native surface or editing geometry is
// saved. The facade itself never owns/destroys the application's Context.
type presentationContext struct{ typography.Context }

func (c presentationContext) NewTextLayout(text string, f typography.TextFormat, w, h float32) (typography.TextLayout, error) {
	l, err := c.Context.NewTextLayout(text, f, w, h)
	if err != nil {
		return nil, err
	}
	return &presentedLayout{TextLayout: l}, nil
}

// Cache owners can retire a layout while a presentation still holds its native
// resource. Paint always unwraps this private facade before calling GOUI, which
// preserves native painter type assertions and change/destroy notifications.
type presentedLayout struct {
	typography.TextLayout
	retired bool
	refs    int
}

func (l *presentedLayout) Destroy() {
	if l.retired {
		return
	}
	l.retired = true
	if l.refs == 0 {
		l.TextLayout.Destroy()
	}
}

func (l *presentedLayout) release() {
	l.refs--
	if l.refs == 0 && l.retired {
		l.TextLayout.Destroy()
	}
}

type presentationState struct {
	operation                                     operationState
	scheme                                        *scheme.Scheme
	parts                                         [14]color.NRGBA
	focused, enabled                              bool
	query                                         SearchQuery
	match                                         *searchMatch
	whitespace                                    WhitespaceMode
	endings, guides, special, occurrences, search bool
	execution                                     *trackedLineMark
	inline                                        *inlineSuggestionState
}

func (v *SourceView) presentationState() presentationState {
	// Style notifications also occur for hover/geometry changes. Compare the
	// effective appearance, not the notification epoch: discarding a complete
	// view for an unchanged notification exposes partially prepared paragraphs.
	if v.presentationStyle != v.highlightStyleEpoch+1 {
		for i, part := range [...]string{"fold-toggle", "fold-placeholder", "inline-suggestion", "execution-line", "execution-arrow", "special-character", "ruler", "indent-guide", "occurrence", "whitespace", "selected-whitespace", "line-mark", "bookmark", "line-mark-muted"} {
			v.presentationParts[i] = v.partColor(part, color.NRGBA{})
		}
		v.presentationStyle = v.highlightStyleEpoch + 1
	}
	return presentationState{v.operationState(), v.appliedScheme, v.presentationParts,
		activeFocus(v), gui.IsEnabled(v), v.query, v.currentMatch, v.whitespace,
		v.showLineEndings, v.indentGuides, v.showSpecialCharacters, v.highlightOccurrences,
		v.highlightSearchMatches, v.execution, v.inlineSuggestion}
}

// One complete view-local draw list, independent of mutable paragraph/page
// objects and height indices. Native text changes invalidate it synchronously;
// destruction is deferred until both the cache and this list release ownership.
type presentationFrame struct {
	state         presentationState
	bounds        geometry.Rectangle
	gutter, scale float32
	rulers        []int
	commands      []func(gui.Painter)
	layouts       map[*presentedLayout]signal.Handle
	textBytes     int
	invalid       bool
}

func (f *presentationFrame) add(fn func(gui.Painter)) {
	if f == nil || f.invalid {
		return
	}
	if len(f.commands) >= presentationCommandLimit {
		f.invalid = true
		return
	}
	f.commands = append(f.commands, fn)
}

func (f *presentationFrame) release() {
	f.commands = nil
	layouts := f.layouts
	f.layouts = nil
	for _, h := range layouts {
		h.Disconnect()
	}
	for l := range layouts {
		l.release()
	}
}

func (v *SourceView) dropPresentation() {
	f := v.presentation
	v.presentation, v.presentationResizing = nil, false
	if f != nil {
		f.release()
	}
}

func (v *SourceView) presentationReady() bool {
	if v.context == nil || v.projection != nil || v.pendingAnchor || v.reveal != nil {
		return false
	}
	first, last := v.visibleRows()
	for row := first; row <= last; row = v.nextDisplayRow(row) {
		p := v.cachedParagraph(row)
		if p == nil || p.Paged != nil && !p.pagesReady {
			return false
		}
	}
	return true
}

func (v *SourceView) paintPresentation(p gui.Painter) bool {
	f := v.presentation
	if f == nil {
		return false
	}
	if f.invalid || f.state != v.presentationState() || v.projection != nil || f.gutter != v.gutter || f.scale != p.PixelScale() || !slices.Equal(f.rulers, v.rulers) {
		v.dropPresentation()
		return false
	}
	if !v.presentationResizing || v.presentationReady() {
		return false
	}
	// SetClipRect replaces an explicit clip. Constrain every recorded clip,
	// including long-page clips, to the intersection with the old allocation.
	p.Save()
	clip := f.bounds.Intersect(geometry.Rect(0, 0, v.Rect().Width, v.Rect().Height))
	draw := &view.PreviewPainter{Painter: p, Bounds: clip}
	draw.SetClipRect(clip)
	for _, command := range f.commands {
		command(draw)
	}
	p.Restore()
	v.requestLayoutWork()
	return true
}

func (v *SourceView) beginPresentation(p gui.Painter) *presentationFrame {
	if _, ok := v.context.(presentationContext); !ok || v.wrap == WrapNone || v.Rect().Width <= 0 || v.Rect().Height <= 0 || !v.presentationReady() {
		return nil
	}
	return &presentationFrame{state: v.presentationState(), bounds: geometry.Rect(0, 0, v.Rect().Width, v.Rect().Height),
		gutter: v.gutter, scale: p.PixelScale(), rulers: slices.Clone(v.rulers), layouts: make(map[*presentedLayout]signal.Handle)}
}

func (v *SourceView) endPresentation(f *presentationFrame) {
	if f == nil {
		return
	}
	if f.invalid || f.state != v.presentationState() || !v.presentationReady() {
		f.release()
		return
	}
	old := v.presentation
	v.presentation, v.presentationResizing = f, false
	if old != nil {
		old.release()
	}
}

// This painter is borrowed only for the current Paint. Commands capture values
// and native layout references, never the borrowed Painter or SourceView.
type presentationPainter struct {
	gui.Painter
	frame *presentationFrame
}

func (p *presentationPainter) DrawTextLayout(at geometry.Point, layout typography.TextLayout) {
	l, owned := layout.(*presentedLayout)
	if owned {
		layout = l.TextLayout
	}
	f := p.frame
	if f != nil && !f.invalid {
		if !owned || l.retired {
			f.invalid = true
		} else if _, held := f.layouts[l]; !held {
			f.textBytes += len(layout.Text())
			if f.textBytes > presentationTextLimit {
				f.invalid = true
			} else {
				l.refs++
				f.layouts[l] = layout.ConnectChanged(func() { f.invalid = true })
			}
		}
		f.add(func(draw gui.Painter) { draw.DrawTextLayout(at, layout) })
	}
	p.Painter.DrawTextLayout(at, layout)
}

// SourceView's body uses vector primitives and native text. Images (the minimap)
// are painted separately and never retained beyond their owning paint callback.
func (p *presentationPainter) DrawImage(r geometry.Rectangle, img graphics.Image) {
	if p.frame != nil {
		p.frame.invalid = true
	}
	p.Painter.DrawImage(r, img)
}

func clonePresentationPath(path graphics.Path) graphics.Path {
	var out graphics.Path
	path.Range(func(op graphics.PathOperation, a []float32) bool {
		switch op {
		case graphics.PathMoveTo:
			out = out.MoveTo(a[0], a[1])
		case graphics.PathLineTo:
			out = out.LineTo(a[0], a[1])
		case graphics.PathArcTo:
			out = out.ArcTo(a[0], a[1], a[2], a[3], a[4], a[5], a[6])
		case graphics.PathBezierTo:
			out = out.BezierTo(a[0], a[1], a[2], a[3], a[4], a[5])
		case graphics.PathClose:
			out = out.Close()
		case graphics.PathHole:
			out = out.Hole()
		}
		return false
	})
	return out
}

func (p *presentationPainter) Save() {
	if p.frame != nil {
		p.frame.add(func(draw gui.Painter) { draw.Save() })
	}
	p.Painter.Save()
}

func (p *presentationPainter) Restore() {
	if p.frame != nil {
		p.frame.add(func(draw gui.Painter) { draw.Restore() })
	}
	p.Painter.Restore()
}

func (p *presentationPainter) SetClipRect(r geometry.Rectangle) {
	if p.frame != nil {
		p.frame.add(func(draw gui.Painter) { draw.SetClipRect(r) })
	}
	p.Painter.SetClipRect(r)
}

func (p *presentationPainter) SetTransform(m geometry.Transform) {
	if p.frame != nil {
		p.frame.add(func(draw gui.Painter) { draw.SetTransform(m) })
	}
	p.Painter.SetTransform(m)
}

func (p *presentationPainter) FillRect(r geometry.Rectangle, b graphics.Brush) {
	if p.frame != nil {
		p.frame.add(func(draw gui.Painter) { draw.FillRect(r, b) })
	}
	p.Painter.FillRect(r, b)
}

func (p *presentationPainter) FillRoundRect(r geometry.Rectangle, radius float32, b graphics.Brush) {
	if p.frame != nil {
		p.frame.add(func(draw gui.Painter) { draw.FillRoundRect(r, radius, b) })
	}
	p.Painter.FillRoundRect(r, radius, b)
}

func (p *presentationPainter) FillEllipse(at geometry.Point, rx, ry float32, b graphics.Brush) {
	if p.frame != nil {
		p.frame.add(func(draw gui.Painter) { draw.FillEllipse(at, rx, ry, b) })
	}
	p.Painter.FillEllipse(at, rx, ry, b)
}

func (p *presentationPainter) DrawLine(a, b geometry.Point, width float32, brush graphics.Brush) {
	if p.frame != nil {
		p.frame.add(func(draw gui.Painter) { draw.DrawLine(a, b, width, brush) })
	}
	p.Painter.DrawLine(a, b, width, brush)
}

func (p *presentationPainter) DrawRect(r geometry.Rectangle, width float32, b graphics.Brush) {
	if p.frame != nil {
		p.frame.add(func(draw gui.Painter) { draw.DrawRect(r, width, b) })
	}
	p.Painter.DrawRect(r, width, b)
}

func (p *presentationPainter) DrawRoundRect(r geometry.Rectangle, radius, width float32, b graphics.Brush) {
	if p.frame != nil {
		p.frame.add(func(draw gui.Painter) { draw.DrawRoundRect(r, radius, width, b) })
	}
	p.Painter.DrawRoundRect(r, radius, width, b)
}

func (p *presentationPainter) DrawEllipse(at geometry.Point, rx, ry, width float32, b graphics.Brush) {
	if p.frame != nil {
		p.frame.add(func(draw gui.Painter) { draw.DrawEllipse(at, rx, ry, width, b) })
	}
	p.Painter.DrawEllipse(at, rx, ry, width, b)
}

func (p *presentationPainter) FillPath(path graphics.Path, b graphics.Brush) {
	if p.frame != nil {
		path = clonePresentationPath(path)
	}
	if p.frame != nil {
		p.frame.add(func(draw gui.Painter) { draw.FillPath(path, b) })
	}
	p.Painter.FillPath(path, b)
}

func (p *presentationPainter) DrawPath(path graphics.Path, width float32, b graphics.Brush) {
	if p.frame != nil {
		path = clonePresentationPath(path)
	}
	if p.frame != nil {
		p.frame.add(func(draw gui.Painter) { draw.DrawPath(path, width, b) })
	}
	p.Painter.DrawPath(path, width, b)
}

func (p *presentationPainter) ClearPath(path graphics.Path) {
	if p.frame != nil {
		path = clonePresentationPath(path)
	}
	if p.frame != nil {
		p.frame.add(func(draw gui.Painter) { draw.ClearPath(path) })
	}
	p.Painter.ClearPath(path)
}

func (p *presentationPainter) DrawBoxShadow(r geometry.Rectangle, radius geometry.CornerRadius, shadow graphics.BoxShadow) {
	if p.frame != nil {
		p.frame.add(func(draw gui.Painter) { draw.DrawBoxShadow(r, radius, shadow) })
	}
	p.Painter.DrawBoxShadow(r, radius, shadow)
}
