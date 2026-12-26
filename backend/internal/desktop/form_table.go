package desktop

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

type tableColumn struct {
	title string
	width core.Points // Zero shares the remaining space.
}

func dataTable(id, title string, columns []tableColumn, rows [][]node) base.Table {
	var heads, body []node
	styles := make([]core.Style, len(columns))
	for i, col := range columns {
		style := core.Style{MinWidth: core.Pt(0), JustifyContent: core.JustifyCenter, Padding: core.All(4)}
		if col.width > 0 {
			style.Width = core.Pt(col.width + 8)
			style.AlignItems = core.AlignCenter
		} else {
			style.FlexGrow = 1
			style.FlexBasis = core.Pt(0)
		}
		if i > 0 {
			style.Borders = core.Edges{Left: 1}
			style.BorderColors = core.EdgeColors{Left: core.ColorBorder}
		}
		styles[i] = style
		heads = append(heads, base.TableHead{Style: style, Children: []node{core.Text{Content: tr(col.title), MaxLines: 1, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})}}})
	}
	for _, values := range rows {
		cells := make([]node, len(values))
		for i, value := range values {
			cells[i] = base.TableCell{Style: styles[i], Children: []node{value}}
		}
		body = append(body, base.TableRow{Style: core.Style{Borders: core.Edges{Top: 1}, BorderColors: core.EdgeColors{Top: core.ColorBorder}}, Children: cells})
	}
	return base.Table{TestID: id, Label: tr(title), Style: core.Style{BorderWidth: 1, BorderColor: core.ColorBorder, CornerRadius: ui.RadiusControl, MinWidth: core.Pt(0)}, Children: []node{
		base.TableHeader{Style: core.Style{Background: core.ColorSurfaceHover}, Children: []node{base.TableRow{Children: heads}}},
		base.TableBody{Children: body},
	}}
}

func formTable(id, title string, columns []tableColumn, rows [][]node) node {
	table := dataTable(id, title, columns, rows)
	var minWidth core.Points = 2
	for _, col := range columns {
		if col.width > 0 {
			minWidth += col.width + 8
		} else {
			minWidth += 112
		}
	}
	table.Style.MinWidth = core.Pt(minWidth)
	table.Style.Width = core.Pct(100)
	return core.Scroll{Horizontal: true, Style: core.Style{MinWidth: core.Pt(0)}, Children: []node{table}}
}

func pairTable(id, title string, form, path bool, rows [][]node) node {
	columns := []tableColumn{{"", 24}, {"键", 0}}
	if form {
		columns = append(columns, tableColumn{"类型", pairTypeWidth})
	}
	columns = append(columns, tableColumn{"值", 0}, tableColumn{"说明", 0})
	if !path {
		columns = append(columns, tableColumn{"", 24})
	}
	return formTable(id, title, columns, rows)
}
