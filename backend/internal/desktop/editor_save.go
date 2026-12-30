package desktop

import "strings"

// Tracks whether an editor save is already in flight.
type editorSave struct {
	pending bool
}

func (a *app) startEditor() {
	a.editor = &editorSave{}
}
func (a *app) saveEditor() {
	if a.promptOpen.Peek() || a.deleteOpen.Peek() || a.accentOpen.Peek() {
		return
	}
	if a.page.Peek() == "client" {
		if a.settingsCollection.Peek() != "" {
			a.saveCollectionSettings()
		} else {
			a.saveRequestToCollection()
		}
		return
	}
	if a.pendingDetail != "" || a.page.Peek() != "mocks" || a.selected.Peek() == "" || a.treeMoveType.Peek() != "" || a.editor == nil || a.editor.pending {
		return
	}
	key := a.endpointTreeSelection.Peek()
	if key == "" || strings.HasPrefix(key, "folder:") {
		return
	}
	if a.variantEndpoint.Peek() != "" {
		if key == "new-response" || key == "variant:"+a.variantID.Peek() {
			a.saveVariant()
		}
	} else if key == "new" || key == "endpoint:"+a.endpointEditingID.Peek() {
		a.createEndpoint()
	}
}
