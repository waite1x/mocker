package desktop

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func responseConditions(summary object) string {
	var fields []string
	for _, group := range []struct{ key, title string }{{"query", "查询"}, {"headers", "请求头"}, {"body", "请求体"}} {
		if count := len(list(summary[group.key])); count != 0 {
			fields = append(fields, fmt.Sprintf("%s %d", tr(group.title), count))
		}
	}
	if len(fields) == 0 {
		return tr("无条件（默认响应）")
	}
	return strings.Join(fields, " · ")
}

func (w *workspace) endpointResponses(endpoint object) []node {
	owner := str(endpoint, "id")
	tree, _ := w.data["data"].(object)
	// The tree refreshes after a reorder or toggle. Keep the edited endpoint
	// fields intact and use the detail response for the condition summaries.
	live := lookup(list(tree["endpoints"]), owner)
	variants := list(live["variants"])
	summaries := map[string]object{}
	for _, summary := range list(endpoint["variants"]) {
		summaries[str(summary, "id")] = summary
	}
	path := mockNode{kind: "endpoint", id: owner}.path(w.base()) + "/variants"
	add := ui.Button{TestID: "endpoint-add-response", Text: tr("添加响应"), Variant: ui.ButtonOutline, Icon: lucide.Plus, OnPress: func() { w.editVariant(path, object{}) }}
	rows := []node{row(grow(label(fmt.Sprintf("%s (%d)", tr("响应"), len(variants)))), add)}
	for i, variant := range variants {
		id, name := str(variant, "id"), str(variant, "name")
		target := mockNode{kind: "variant", id: id, owner: owner, parent: str(variant, "folderId"), data: variant}
		if target.parent == "" {
			target.parent = owner
		}
		itemPath := target.path(w.base())
		open := base.Button{TestID: "endpoint-response-" + id, Label: name, OnPress: func(core.PressEvent) {
			w.revealMockNode(tree, target)
			w.openMockNode(target)
			w.redraw()
		}, Children: []node{core.Text{Content: name, MaxLines: 1, Style: core.Style{Color: core.ColorAccent}}}}
		controls := row(grow(open),
			ui.IconButton{TestID: "response-up-" + id, Label: tr("上移") + " " + name, Size: 24, Icon: lucide.ArrowUp, Disabled: func() bool { return i == 0 }, OnPress: func() { w.reorder(path, variants, i, i-1) }},
			ui.IconButton{TestID: "response-down-" + id, Label: tr("下移") + " " + name, Size: 24, Icon: lucide.ArrowDown, Disabled: func() bool { return i == len(variants)-1 }, OnPress: func() { w.reorder(path, variants, i, i+1) }},
			ui.Switch{TestID: "response-toggle-" + id, Label: tr("启用") + " " + name, Checked: func() bool { return variant["enabled"] == true }, OnChange: func(enabled bool) { w.save("PATCH", itemPath+"/toggle", object{"enabled": enabled}) }},
			ui.IconButton{TestID: "response-delete-" + id, Label: tr("删除") + " " + name, Size: 24, Icon: lucide.Trash, OnPress: func() { w.remove(itemPath, name) }})
		body := []node{controls}
		if summary := summaries[id]; summary != nil {
			body = append(body, row(ui.Badge{Text: strings.ToUpper(str(summary, "responseType")) + " " + str(summary, "status")}, grow(core.Text{Content: responseConditions(summary), Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})})))
		}
		rows = append(rows, core.View{Style: core.Style{Direction: core.Column, Padding: core.All(8), Gap: 4, BorderWidth: 1, BorderColor: core.ColorBorder, CornerRadius: ui.RadiusControl}, Children: body})
	}
	return rows
}
