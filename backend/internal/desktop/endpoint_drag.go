package desktop

import (
	"net/http"
	"net/url"
	"slices"

	"github.com/waite1x/mocker/internal/mockapi"
)

type endpointDragRef struct {
	Kind  string
	ID    string
	Owner string
}

func endpointDragRefForNode(node endpointTreeNode) endpointDragRef {
	switch node.Kind {
	case "folder":
		owner := ""
		if node.Folder.ResponseEndpointID != nil {
			owner = *node.Folder.ResponseEndpointID
		} else if node.Folder.ParentEndpointID != nil {
			owner = *node.Folder.ParentEndpointID
		}
		return endpointDragRef{Kind: "folder", ID: node.Folder.ID, Owner: owner}
	case "endpoint":
		return endpointDragRef{Kind: "endpoint", ID: node.Endpoint.ID}
	case "variant":
		return endpointDragRef{Kind: "variant", ID: node.Variant.ID, Owner: node.VariantEndpointID()}
	default:
		return endpointDragRef{}
	}
}

func (a *app) endpointDragParent(ref endpointDragRef) string {
	switch ref.Kind {
	case "folder":
		for _, folder := range a.folders.Peek() {
			if folder.ID != ref.ID {
				continue
			}
			if folder.ParentEndpointID != nil {
				return "endpoint:" + *folder.ParentEndpointID
			}
			if folder.ParentID != nil {
				return "folder:" + *folder.ParentID
			}
			return "root"
		}
	case "endpoint":
		for _, endpoint := range a.endpoints.Peek() {
			if endpoint.ID == ref.ID && endpoint.FolderID != nil {
				return "folder:" + *endpoint.FolderID
			}
		}
		return "root"
	case "variant":
		for _, endpoint := range a.endpoints.Peek() {
			if endpoint.ID != ref.Owner {
				continue
			}
			for _, variant := range endpoint.Variants {
				if variant.ID == ref.ID && variant.FolderID != nil {
					return "folder:" + *variant.FolderID
				}
			}
			return "endpoint:" + ref.Owner
		}
	}
	return ""
}

func (a *app) endpointDropHint(source, target endpointDragRef, ratio float64) dropHint {
	if source.ID == "" || target.ID == "" || source == target {
		return noDrop
	}
	parent := a.endpointDragParent(source)
	if source.Kind == target.Kind && (source.Kind != "folder" || ratio < .25 || ratio > .75) && parent == a.endpointDragParent(target) {
		return besideNode(ratio)
	}
	if parent != target.Kind+":"+target.ID && a.endpointDragCanEnter(source, target) {
		return intoNode
	}
	return noDrop
}
func (a *app) dropEndpointTreeNode(source, target endpointDragRef, ratio float64) {
	switch a.endpointDropHint(source, target, ratio) {
	case noDrop:
		return
	case beforeNode, afterNode:
		a.reorderEndpointTreeBeside(source, target, ratio > .5)
		return
	}
	a.moveTreeNode(mockapi.TreeMoveInput{
		Type: source.Kind, ID: source.ID, EndpointID: source.Owner,
		ParentType: target.Kind, ParentID: target.ID,
	})
}

func (a *app) endpointDragCanEnter(source, target endpointDragRef) bool {
	switch source.Kind {
	case "endpoint":
		return target.Kind == "folder" && target.Owner == ""
	case "variant":
		return target.Kind == "endpoint" && target.ID == source.Owner || target.Kind == "folder" && target.Owner == source.Owner
	case "folder":
		if target.Kind == "folder" && target.Owner == source.Owner {
			return source.ID != target.ID && !a.folderIsDescendant(target.ID, source.ID)
		}
		return target.Kind == "endpoint" && target.ID == source.Owner
	default:
		return false
	}
}

func (a *app) folderIsDescendant(folderID, ancestorID string) bool {
	seen := map[string]bool{}
	for folderID != "" && !seen[folderID] {
		if folderID == ancestorID {
			return true
		}
		seen[folderID] = true
		var parent *string
		for _, folder := range a.folders.Peek() {
			if folder.ID == folderID {
				parent = folder.ParentID
				break
			}
		}
		if parent == nil {
			return false
		}
		folderID = *parent
	}
	return false
}

func (a *app) reorderEndpointTreeBeside(source, target endpointDragRef, after bool) {
	if source.Kind == "variant" {
		a.reorderVariantBeside(source, target, after)
		return
	}
	position := "before"
	if after {
		position = "after"
	}
	a.moveTreeNode(mockapi.TreeMoveInput{Type: source.Kind, ID: source.ID, TargetID: target.ID, Position: position})
}

func (a *app) reorderVariantBeside(source, target endpointDragRef, after bool) {
	for _, endpoint := range a.endpoints.Peek() {
		if endpoint.ID != source.Owner || endpoint.ID != target.Owner {
			continue
		}
		var siblings []mockapi.TreeVariant
		var slots []int
		ids := make([]string, len(endpoint.Variants))
		sourceFolder := findVariantFolder(endpoint.Variants, source.ID)
		for i, variant := range endpoint.Variants {
			ids[i] = variant.ID
			if sameOptionalID(variant.FolderID, sourceFolder) {
				siblings = append(siblings, variant)
				slots = append(slots, i)
			}
		}
		from := slices.IndexFunc(siblings, func(variant mockapi.TreeVariant) bool { return variant.ID == source.ID })
		to := slices.IndexFunc(siblings, func(variant mockapi.TreeVariant) bool { return variant.ID == target.ID })
		if from < 0 || to < 0 || from == to {
			return
		}
		if from < to {
			to--
		}
		if after {
			to++
		}
		if from == to {
			return
		}
		moving := siblings[from]
		siblings = slices.Insert(slices.Delete(siblings, from, from+1), to, moving)
		for i, variant := range siblings {
			ids[slots[i]] = variant.ID
		}
		a.async(http.MethodPost, a.base()+"/endpoints/"+url.PathEscape(endpoint.ID)+"/variants/reorder", map[string][]string{"ids": ids}, func(_ map[string]any, err error) {
			a.message.Set(errText(err, a.tr("响应顺序已更新")))
			a.refreshEndpoints()
		})
		return
	}
}

func findVariantFolder(variants []mockapi.TreeVariant, id string) *string {
	for _, variant := range variants {
		if variant.ID == id {
			return variant.FolderID
		}
	}
	return nil
}

func (a *app) dropEndpointTreeRoot(source endpointDragRef) {
	if source.ID == "" {
		return
	}
	switch source.Kind {
	case "endpoint":
		if a.endpointDragParent(source) == "root" {
			return
		}
	case "folder":
		folderParent := a.endpointDragParent(source)
		if source.Owner != "" || folderParent == "root" {
			return
		}
	default:
		return
	}
	a.moveTreeNode(mockapi.TreeMoveInput{Type: source.Kind, ID: source.ID, ParentType: "root"})
}
