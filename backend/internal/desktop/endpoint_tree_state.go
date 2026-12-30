package desktop

import (
	"strings"

	"github.com/waite1x/mocker/internal/mockapi"
)

func (a *app) syncEndpointTreeExpansion(projectID string, tree mockapi.ManagementTree) {
	if a.endpointTreeProject != projectID {
		a.endpointTreeExpanded.Clear()
		a.endpointTreeKnown = nil
		a.endpointTreeProject = projectID
		a.setMockSelection("")
	}
	current := make(map[string]bool, len(tree.Folders)+len(tree.Endpoints))
	for _, folder := range tree.Folders {
		current["folder:"+folder.ID] = true
	}
	for _, endpoint := range tree.Endpoints {
		current["endpoint:"+endpoint.ID] = true
	}
	if len(current) == 0 && a.endpointTreeKnown == nil {
		return
	}
	if a.endpointTreeKnown == nil {
		for key := range current {
			a.endpointTreeExpanded.Add(key)
		}
		a.endpointTreeKnown = current
		return
	}
	for key := range a.endpointTreeKnown {
		if !current[key] {
			a.endpointTreeExpanded.Delete(key)
		}
	}
	a.endpointTreeKnown = current
}

// The cursor follows the tree immediately. The editor keeps its own key
// until the requested detail is ready, including across rapid A/B/A clicks.
func (a *app) setMockSelection(key string) {
	a.detailSequence++
	a.pendingDetail = ""
	a.endpointCursor.Set(key)
	a.endpointTreeSelection.Set(key)
}

func (a *app) fetchMockDetail(key, path string, apply func(map[string]any) error) {
	if a.pendingDetail == key {
		return
	}
	a.detailSequence++
	seq := a.detailSequence
	a.pendingDetail = key
	a.endpointCursor.Set(key)
	a.async("GET", path, nil, func(result map[string]any, err error) {
		if seq != a.detailSequence {
			return
		}
		if err == nil {
			err = apply(result)
		}
		if err != nil {
			a.setMockSelection(a.endpointTreeSelection.Peek())
			a.message.Set(err.Error())
			return
		}
		a.setMockSelection(key)
	})
}

func (a *app) openEndpointTreeNode(node endpointTreeNode) {
	a.treeMoveType.Set("")
	if node.ID == a.endpointTreeSelection.Peek() && a.editor != nil && (node.Kind == "endpoint" && a.endpointEditingID.Peek() == node.Endpoint.ID && a.variantEndpoint.Peek() == "" || node.Kind == "variant" && a.variantDetails.Peek().ID == node.Variant.ID) {
		a.setMockSelection(node.ID)
		return
	}
	switch node.Kind {
	case "folder":
		a.setMockSelection(node.ID)
		a.editor = nil
		a.endpointEditingID.Set("")
		a.variantEndpoint.Set("")
		a.folderParent.Set("folder:" + node.Folder.ID)
		a.folderEditingID.Set("")
		if node.Folder.ResponseEndpointID == nil {
			a.endpointFolder.Set(node.Folder.ID)
		} else {
			a.endpointFolder.Set("")
		}
		a.revealEndpointTreeNode("folder", node.Folder.ID, "")
	case "endpoint":
		a.editEndpoint(*node.Endpoint)
	case "variant":
		a.selectVariantNode(node.VariantEndpointID(), node.Variant.ID)
	}
}

func (a *app) revealEndpointTreeNode(kind, id, owner string) {

	if kind == "endpoint" {
		for _, endpoint := range a.endpoints.Peek() {
			if endpoint.ID == id && endpoint.FolderID != nil {
				a.expandFolderAncestors(*endpoint.FolderID)
				return
			}
		}
		return
	}
	if kind == "variant" {
		for _, endpoint := range a.endpoints.Peek() {
			if endpoint.ID != owner {
				continue
			}
			if endpoint.FolderID != nil {
				a.expandFolderAncestors(*endpoint.FolderID)
			}
			a.endpointTreeExpanded.Add("endpoint:" + owner)
			for _, variant := range endpoint.Variants {
				if variant.ID == id && variant.FolderID != nil {
					a.expandFolderAncestors(*variant.FolderID)
				}
			}
			return
		}
		return
	}
	if kind != "folder" {
		return
	}
	for _, folder := range a.folders.Peek() {
		if folder.ID != id {
			continue
		}
		if folder.ParentEndpointID != nil {
			a.endpointTreeExpanded.Add("endpoint:" + *folder.ParentEndpointID)
		}
		if folder.ParentID != nil {
			a.expandFolderAncestors(*folder.ParentID)
		}
		return
	}
}

func (a *app) expandFolderAncestors(folderID string) {
	seen := map[string]bool{}
	for folderID != "" && !seen[folderID] {
		seen[folderID] = true
		a.endpointTreeExpanded.Add("folder:" + folderID)
		var parent *string
		for _, folder := range a.folders.Peek() {
			if folder.ID != folderID {
				continue
			}
			if folder.ParentEndpointID != nil {
				a.endpointTreeExpanded.Add("endpoint:" + *folder.ParentEndpointID)
			}
			parent = folder.ParentID
			break
		}
		if parent == nil {
			return
		}
		folderID = *parent
	}
}

func (a *app) selectionAfterTreeDelete(kind, id string) {
	selectedKind, selectedID, _ := strings.Cut(a.endpointTreeSelection.Peek(), ":")
	selectedInside := selectedKind == kind && selectedID == id
	parentSelection := ""
	switch kind {
	case "variant":
		owner := a.findVariantEndpoint(id)
		parentSelection = "endpoint:" + owner
	case "endpoint":
		for _, endpoint := range a.endpoints.Peek() {
			if endpoint.ID != id {
				continue
			}
			if endpoint.FolderID != nil {
				parentSelection = "folder:" + *endpoint.FolderID
			}
			if selectedKind == "variant" && a.findVariantEndpoint(selectedID) == id {
				selectedInside = true
			}
			break
		}
	case "folder":
		for _, folder := range a.folders.Peek() {
			if folder.ID != id {
				continue
			}
			if folder.ParentEndpointID != nil {
				parentSelection = "endpoint:" + *folder.ParentEndpointID
			} else if folder.ParentID != nil {
				parentSelection = "folder:" + *folder.ParentID
			}
			break
		}
		if selectedKind == "folder" {
			selectedInside = selectedInside || a.folderIsDescendant(selectedID, id)
		} else if selectedKind == "endpoint" {
			for _, endpoint := range a.endpoints.Peek() {
				if endpoint.ID == selectedID && endpoint.FolderID != nil {
					selectedInside = selectedInside || a.folderIsDescendant(*endpoint.FolderID, id)
				}
			}
		} else if selectedKind == "variant" {
			for _, endpoint := range a.endpoints.Peek() {
				if endpoint.ID != a.findVariantEndpoint(selectedID) {
					continue
				}
				for _, variant := range endpoint.Variants {
					if variant.ID == selectedID && variant.FolderID != nil {
						selectedInside = selectedInside || a.folderIsDescendant(*variant.FolderID, id)
					}
				}
			}
		}
	}
	if !selectedInside {
		return
	}
	a.setMockSelection(parentSelection)
	a.endpointEditingID.Set("")
	a.variantEndpoint.Set("")
	a.variantID.Set("")
	a.folderEditingID.Set("")
	a.folderParent.Set("")
	if strings.HasPrefix(parentSelection, "folder:") {
		a.folderParent.Set(parentSelection)
		a.expandFolderAncestors(strings.TrimPrefix(parentSelection, "folder:"))
	} else if strings.HasPrefix(parentSelection, "endpoint:") {
		a.folderParent.Set(parentSelection)
		for _, endpoint := range a.endpoints.Peek() {
			if endpoint.ID == strings.TrimPrefix(parentSelection, "endpoint:") {
				a.editEndpoint(endpoint)
				break
			}
		}
	}
}
