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
	var roots []endpointTreeNode
	tree := ui.Tree(func() []endpointTreeNode {
		roots = filterEndpointNodes(
			buildEndpointTree(a.folders.Get(), a.endpoints.Get()),
			strings.TrimSpace(a.endpointSearch.Get()), a.endpointFilterMethod.Get(), a.endpointFilterStatus.Get(),
		)
		return roots
	}, func(node endpointTreeNode) string { return node.ID }, func(node endpointTreeNode) []endpointTreeNode {
		return node.Children
	}, func(node endpointTreeNode, r ui.TreeRow) {
		ref := endpointDragRefForNode(node)
		surface := ui.Row().Style(actionRow, s.Gap(4))
		if node.Kind == "endpoint" {
			surface.Style(s.Gap(2))
		}
		surface.OnClick(func() { a.openEndpointTreeNode(node) })
		treeDrag(r.Element(), ref, func(src endpointDragRef, v float64) dropHint { return a.endpointDropHint(src, ref, v) }, func(src endpointDragRef, v float64) { a.dropEndpointTreeNode(src, ref, v) })
		surface.ContextMenu(func(m *ui.Menu) {
			a.endpointNodeMenu(m, node)
			m.Separator()
			m.Item(a.tr("移动")).OnClick(func() { a.openTreeMove(ref.Kind, ref.ID) })
		}).Children(func() {

			switch node.Kind {
			case "folder":
				treeMark(r, node.Kind, "")
				ui.Text(node.Name).Style(s.FontWeight(s.Medium), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).TooltipTruncated()
			case "endpoint":
				treeMark(r, node.Kind, node.Endpoint.Method)
				ui.Text(node.Name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true)).Tooltip(node.Endpoint.Method + " " + node.Endpoint.Path)
				if !node.Endpoint.Enabled {
					ui.Text(a.tr("已停用")).Style(s.TextColor(s.Palette.TextMuted))
				}
			case "variant":
				treeMark(r, node.Kind, "")
				ui.Text(node.Name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true)).TooltipTruncated()
				if !node.Variant.Enabled {
					ui.Text(a.tr("已停用")).Style(s.TextColor(s.Palette.TextMuted))
				}
			}
		})
	})
	tree.Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).RowStyle(s.Hover(s.Background(s.Palette.SurfaceHover))).Expanded(a.endpointTreeExpanded).Select(a.endpointCursor).OnActivate(a.openEndpointTreeNode).SelectionColor(s.Palette.SurfacePressed)
	tree.OnChange(func() {
		if a.treeMoveType.Peek() != "" {
			return
		}
		key := a.endpointCursor.Peek()
		node, ok := findTreeNode(roots, key, func(n endpointTreeNode) (string, []endpointTreeNode) { return n.ID, n.Children })
		if ok {
			a.openEndpointTreeNode(node)
		}
	})
	tree.OnDrop(func(source endpointDragRef, _ ui.Point) { a.dropEndpointTreeRoot(source) })
}

func (a *app) openTreeMove(kind, id string) {
	a.treeMoveType.Set(kind)
	a.treeMoveID.Set(id)
	if kind == "variant" {
		a.treeMoveTarget.Set("endpoint:" + a.findVariantEndpoint(id))
	} else {
		a.treeMoveTarget.Set(a.treeMoveTargets()[0])
	}
	a.detailSequence++
	a.pendingDetail = ""
	a.endpointCursor.Set(kind + ":" + id)
}

func (a *app) cancelTreeMove() {
	a.treeMoveType.Set("")
	key := a.endpointCursor.Peek()
	nodes := buildEndpointTree(a.folders.Peek(), a.endpoints.Peek())
	if node, ok := findTreeNode(nodes, key, func(n endpointTreeNode) (string, []endpointTreeNode) { return n.ID, n.Children }); ok {
		a.openEndpointTreeNode(node)
		return
	}
	a.setMockSelection(a.endpointTreeSelection.Peek())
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
		input.EndpointID = a.findVariantEndpoint(input.ID)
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

func (a *app) moveTreeNode(input mockapi.TreeMoveInput) {
	success := "目录顺序已更新"
	if input.Position == "" {
		success = "接口目录已移动"
	}
	a.async(http.MethodPost, a.base()+"/tree/move", input, func(_ map[string]any, err error) {
		a.message.Set(errText(err, success))
		if err != nil {
			a.endpointCursor.Set(a.endpointTreeSelection.Peek())
			return
		}
		if input.Position == "" {

			switch input.Type {
			case "variant":
				a.selectVariantNode(input.EndpointID, input.ID)
				if input.ParentType == "folder" {
					a.expandFolderAncestors(input.ParentID)
				} else {
					a.endpointTreeExpanded.Add("endpoint:" + input.ParentID)
				}
			case "folder":
				a.setMockSelection("folder:" + input.ID)
				a.folderParent.Set("folder:" + input.ID)
				a.editor = nil
				a.variantEndpoint.Set("")
				a.endpointEditingID.Set("")
				if input.ParentType == "folder" {
					a.expandFolderAncestors(input.ParentID)
				} else if input.ParentType == "endpoint" {
					a.endpointTreeExpanded.Add("endpoint:" + input.ParentID)
					a.revealEndpointTreeNode("endpoint", input.ParentID, "")
				}
			case "endpoint":
				a.editEndpoint(mockapi.TreeEndpoint{ID: input.ID})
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
