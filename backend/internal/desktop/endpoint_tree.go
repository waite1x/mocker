package desktop

import (
	"net/http"
	"net/url"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
)

func (a *app) endpointTree() {
	tree := ui.Tree(func() []endpointTreeNode {
		return filterEndpointNodes(
			buildEndpointTree(a.folders.Get(), a.endpoints.Get()),
			strings.TrimSpace(a.endpointSearch.Get()), a.endpointFilterMethod.Get(), a.endpointFilterStatus.Get(),
		)
	}, func(node endpointTreeNode) string { return node.ID }, func(node endpointTreeNode) []endpointTreeNode {
		return node.Children
	}, func(node endpointTreeNode, _ ui.TreeRow) {
		ref := endpointDragRefForNode(node)
		surface := ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Padding(5, 8), s.Align(s.Center)))
		surface.OnDrop(func(source endpointDragRef, at ui.Point) {
			bounds := surface.Bounds()
			if bounds.H <= 0 {
				return
			}
			ratio := float64(at.Y-bounds.Y) / float64(bounds.H)
			a.dropEndpointTreeNode(source, ref, ratio)
		})
		surface.Children(func() {
			ui.Text("⠿").Style(s.TextColor(s.Palette.TextMuted)).Drag(ref)
			switch node.Kind {
			case "folder":
				ui.Text(a.tr("文件夹")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				ui.Text(node.Name).Style(s.FontWeight(s.Medium), s.Grow(1), s.MinWidth(0), s.MaxLines(1)).OnClick(func() { a.openEndpointTreeNode(node) })
			case "endpoint":
				ui.Text(node.Endpoint.Method).Style(s.FontWeight(s.Bold), s.MaxLines(1))
				ui.Text(node.Name).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(1)).Tooltip(node.Endpoint.Method + " " + node.Endpoint.Path).OnClick(func() { a.openEndpointTreeNode(node) })
				if !node.Endpoint.Enabled {
					ui.Text(a.tr("已停用")).Style(s.TextColor(s.Palette.TextMuted))
				}
			case "variant":
				ui.Text(a.tr("响应")).Style(s.TextColor(s.Palette.TextMuted), s.Width(68)).OnClick(func() { a.openEndpointTreeNode(node) })
				ui.Text(node.Name).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(1)).OnClick(func() { a.openEndpointTreeNode(node) })
				if !node.Variant.Enabled {
					ui.Text(a.tr("已停用")).Style(s.TextColor(s.Palette.TextMuted))
				}
			}
			ui.MenuButton(a.tr("操作"), func(menu *ui.Menu) { a.endpointNodeMenu(menu, node) })
		})
	})
	tree.Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Expanded(a.endpointTreeExpanded).Select(a.endpointTreeSelection).OnActivate(a.openEndpointTreeNode)
	tree.OnDrop(func(source endpointDragRef, _ ui.Point) { a.dropEndpointTreeRoot(source) })
}

func (a *app) openTreeMove(kind, id string) {
	a.treeMoveType.Set(kind)
	a.treeMoveID.Set(id)
	if kind == "variant" {
		a.variantEndpoint.Set(a.findVariantEndpoint(id))
		a.treeMoveTarget.Set("endpoint:" + a.variantEndpoint.Peek())
	} else {
		a.treeMoveTarget.Set(a.treeMoveTargets()[0])
	}
	a.endpointTreeSelection.Set(kind + ":" + id)
}

func (a *app) treeMoveTargetName(target string) string {
	if target == "root" {
		return "根目录"
	}
	kind, id, _ := strings.Cut(target, ":")
	if kind == "folder" {
		for _, folder := range a.folders.Get() {
			if folder.ID == id {
				return "目录：" + folder.Name
			}
		}
	}
	for _, endpoint := range a.endpoints.Get() {
		if endpoint.ID == id {
			return "接口：" + endpoint.Name
		}
	}
	return "选择目录"
}

func (a *app) moveTreeToTarget() {
	targetType, targetID := "root", ""
	if target := a.treeMoveTarget.Peek(); target != "root" {
		targetType, targetID, _ = strings.Cut(target, ":")
	}
	input := mockapi.TreeMoveInput{Type: a.treeMoveType.Peek(), ID: a.treeMoveID.Peek(), ParentType: targetType, ParentID: targetID}
	if input.Type == "variant" {
		input.EndpointID = a.variantEndpoint.Peek()
	}
	a.moveTreeNode(input)
	a.treeMoveType.Set("")
}

func (a *app) reorderVariant(endpointID, variantID string, direction int) {
	for _, endpoint := range a.endpoints.Peek() {
		if endpoint.ID != endpointID {
			continue
		}
		ids := make([]string, 0, len(endpoint.Variants))
		for _, variant := range endpoint.Variants {
			ids = append(ids, variant.ID)
		}
		for i, id := range ids {
			if id != variantID {
				continue
			}
			target := i + direction
			if target < 0 || target >= len(ids) {
				return
			}
			ids[i], ids[target] = ids[target], ids[i]
			a.async(http.MethodPost, a.base()+"/endpoints/"+url.PathEscape(endpointID)+"/variants/reorder", map[string][]string{"ids": ids}, func(_ map[string]any, err error) {
				a.message.Set(errText(err, a.tr("响应顺序已更新")))
				a.refreshEndpoints()
			})
			return
		}
	}
}

func (a *app) reorderEndpoint(endpoint mockapi.TreeEndpoint, direction int) {
	siblings := make([]mockapi.TreeEndpoint, 0)
	for _, candidate := range a.endpoints.Peek() {
		if sameOptionalID(candidate.FolderID, endpoint.FolderID) {
			siblings = append(siblings, candidate)
		}
	}
	for i, candidate := range siblings {
		if candidate.ID != endpoint.ID {
			continue
		}
		target := i + direction
		if target < 0 || target >= len(siblings) {
			return
		}
		position := "before"
		if direction > 0 {
			position = "after"
		}
		a.moveTreeNode(mockapi.TreeMoveInput{Type: "endpoint", ID: endpoint.ID, TargetID: siblings[target].ID, Position: position})
		return
	}
}

func (a *app) reorderFolder(folderID string, direction int) {
	folders := a.folders.Peek()
	var current *mockapi.Folder
	for i := range folders {
		if folders[i].ID == folderID {
			current = &folders[i]
			break
		}
	}
	if current == nil {
		return
	}
	siblings := make([]mockapi.Folder, 0)
	for _, candidate := range folders {
		if sameOptionalID(candidate.ParentID, current.ParentID) && sameOptionalID(candidate.ParentEndpointID, current.ParentEndpointID) {
			siblings = append(siblings, candidate)
		}
	}
	for i, candidate := range siblings {
		if candidate.ID != folderID {
			continue
		}
		target := i + direction
		if target < 0 || target >= len(siblings) {
			return
		}
		position := "before"
		if direction > 0 {
			position = "after"
		}
		a.moveTreeNode(mockapi.TreeMoveInput{Type: "folder", ID: folderID, TargetID: siblings[target].ID, Position: position})
		return
	}
}

func (a *app) moveTreeNode(input mockapi.TreeMoveInput) {
	success := "目录顺序已更新"
	if input.Position == "" {
		success = "接口目录已移动"
	}
	a.async(http.MethodPost, a.base()+"/tree/move", input, func(_ map[string]any, err error) {
		a.message.Set(errText(err, success))
		if err == nil && input.Position == "" {
			a.endpointTreeSelection.Set(input.Type + ":" + input.ID)
			switch input.Type {
			case "variant":
				a.selectVariantNode(input.EndpointID, input.ID)
				if input.ParentType == "folder" {
					a.expandFolderAncestors(input.ParentID)
				} else {
					a.endpointTreeExpanded.Add("endpoint:" + input.ParentID)
				}
			case "folder":
				if input.ParentType == "folder" {
					a.expandFolderAncestors(input.ParentID)
				} else if input.ParentType == "endpoint" {
					a.endpointTreeExpanded.Add("endpoint:" + input.ParentID)
					a.revealEndpointTreeNode("endpoint", input.ParentID, "")
				}
			case "endpoint":
				if input.ParentType == "folder" {
					a.expandFolderAncestors(input.ParentID)
				}
			}
		}
		a.refreshEndpoints()
	})
}

func sameOptionalID(left, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}
