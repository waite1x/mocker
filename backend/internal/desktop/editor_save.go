package desktop

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// Each editor session owns its baseline. A late reply must not mark a newer
// selection, or changes made during the request, as saved.
type editorSave struct {
	baseline string
	pending  bool
}

func (a *app) editorSnapshot() string {
	var fields []any
	if a.variantEndpoint.Peek() != "" {
		fields = []any{a.variantName.Peek(), a.variantFolder.Peek(), a.variantStatus.Peek(), a.variantDelay.Peek(), a.variantEnabled.Peek(), a.variantType.Peek(), a.variantBody.Peek(), a.variantBodyFormat.Peek(), conditionsFrom(a.variantQuery.Peek()), conditionsFrom(a.variantMatches.Peek()), conditionsFrom(a.variantBodyRules.Peek()), serializePairs(a.variantHeaders.Peek())}
	} else {
		fields = []any{a.endpointName.Peek(), a.endpointVerb.Peek(), a.endpointPath.Peek(), a.endpointFolder.Peek(), a.endpointDescription.Peek(), a.endpointEnabled.Peek()}
	}
	data, _ := json.Marshal(fields)
	return string(data)
}
func (a *app) startEditor() {
	a.editor = &editorSave{baseline: a.editorSnapshot()}
}
func (a *app) saveEditor(automatic bool) {
	if a.promptOpen.Peek() || a.deleteOpen.Peek() || a.accentOpen.Peek() {
		return
	}
	if a.page.Peek() == "client" && !automatic {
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
	if automatic && a.editor.baseline == a.editorSnapshot() {
		return
	}
	if a.variantEndpoint.Peek() != "" {
		if key == "new-response" || key == "variant:"+a.variantID.Peek() {
			a.saveVariant()
		}
	} else if key == "new" || key == "endpoint:"+a.endpointEditingID.Peek() {
		if !automatic || strings.TrimSpace(a.endpointName.Peek()) != "" && strings.TrimSpace(a.endpointPath.Peek()) != "" {
			a.createEndpoint()
		}
	}
}
func (a *app) mockSaveCycle() {
	ctx := ui.Current()
	var tick, cancel func()
	tick = func() { a.saveEditor(true); cancel = ctx.After(10*time.Second, tick) }
	cancel = ctx.After(10*time.Second, tick)
	ui.OnCleanup(func() { cancel() })
}
