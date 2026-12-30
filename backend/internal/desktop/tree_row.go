package desktop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"strings"
)

var treeIcons = map[string]*ui.SVG{
	"folder":     lineIcon("M3 5H9L12 8H21V20H3Z M3 10H21"),
	"collection": lineIcon("M3 4V20 M7 4V20 M11 6V20 M15 4L21 20"),
	"variant":    lineIcon("M6 3V15 M6 15C6 10 18 15 18 9 M9 18A3 3 0 1 1 3 18A3 3 0 1 1 9 18 M21 6A3 3 0 1 1 15 6A3 3 0 1 1 21 6"),
}
var methodBadges = map[string][2]string{
	"GET": {"GET", "#61affe"}, "POST": {"POST", "#49cc90"}, "PUT": {"PUT", "#fca130"}, "PATCH": {"PTCH", "#50e3c2"}, "DELETE": {"DEL", "#f93e3e"}, "HEAD": {"HEAD", "#9012fe"}, "OPTIONS": {"OPT", "#0d5aa7"},
}

func treeMark(r ui.TreeRow, kind, method string) {
	if icon := treeIcons[kind]; icon != nil {
		ui.Icon(icon).Style(s.Width(16), s.Height(16), s.NoShrink(true))
		return
	}
	full := defaultString(strings.ToUpper(strings.TrimSpace(method)), "HTTP")
	badge, ok := methodBadges[full]
	if !ok {
		badge[0] = string([]rune(full)[:min(4, len([]rune(full)))])
	}
	ui.Text(badge[0]).Tooltip(full).Style(s.Width(32), s.NoShrink(true), s.TextAlign(s.Center), s.SingleLine(true), s.FontSize(11), s.FontWeight(s.Bold), s.Dynamic(func() s.Attr {
		if !ok || r.Selected() {
			return s.Attr{}
		}
		return s.TextColor(s.Hex(badge[1]))
	}))
}

type dropHint int

const (
	noDrop dropHint = iota
	beforeNode
	afterNode
	intoNode
)

func besideNode(ratio float64) dropHint {
	if ratio > .5 {
		return afterNode
	}
	return beforeNode
}

func treeDrag[T any](row ui.Element, value T, resolve func(T, float64) dropHint, commit func(T, float64)) {
	var hint dropHint
	show := func(next dropHint) {
		if hint != next {
			hint = next
			row.Repaint()
		}
	}
	ratio := func(at ui.Point) float64 { b := row.Bounds(); return float64((at.Y - b.Y) / max(1, b.H)) }
	row.Drag(value).DragLook(s.Background(s.Palette.Surface), s.Radius(5), s.Shadow(s.BoxShadow{Y: 3, Blur: 9, Color: s.RGBA(0, 0, 0, .22)}))
	row.OnDragMove(func(src T, at ui.Point) { show(resolve(src, ratio(at))) })
	row.OnDragOver(func(_ T, over bool) {
		if !over {
			show(noDrop)
		}
	})
	row.OnDrop(func(src T, at ui.Point) {
		v := ratio(at)
		show(noDrop)
		if resolve(src, v) != noDrop {
			commit(src, v)
		}
	})
	row.DrawOver(func(p *ui.Painter, b ui.Rect) {
		switch hint {
		case intoNode:
			p.Fill(b, s.Palette.Accent.Alpha(.2), 5)
		case beforeNode, afterNode:
			y := b.Y + 1
			if hint == afterNode {
				y = b.Y + b.H - 1
			}
			p.Line(b.X, y, b.X+b.W, y, 2, s.Palette.Accent)
		}
	})
}

// Selection can also change from the row padding, a collapse or the keyboard.
func findTreeNode[T any](nodes []T, key string, parts func(T) (string, []T)) (T, bool) {
	for _, n := range nodes {
		id, children := parts(n)
		if id == key {
			return n, true
		}
		if child, ok := findTreeNode(children, key, parts); ok {
			return child, true
		}
	}
	var zero T
	return zero, false
}
