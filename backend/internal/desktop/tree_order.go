package desktop

import (
	"slices"

	"github.com/nsgo-dev/nsgo/core"
)

func treeDropStyle(hint string) core.Style {
	switch hint {
	case tr("移入"):
		return core.Style{Background: core.ColorAccent.Faded(.12), BorderColor: core.ColorAccent, BorderWidth: 1}
	case tr("上方"):
		return core.Style{Borders: core.Edges{Top: 2}, BorderColors: core.EdgeColors{Top: core.ColorAccent}}
	case tr("下方"):
		return core.Style{Borders: core.Edges{Bottom: 2}, BorderColors: core.EdgeColors{Bottom: core.ColorAccent}}
	}
	return core.Style{}
}

func (n mockNode) canSortBeside(target mockNode) bool {
	return n.kind == "variant" && target.kind == "variant" && n.owner == target.owner && n.parent == target.parent && n.id != target.id
}

// Return nil when the drop would leave the list unchanged.
func insertBeside(items []object, source, target string, after bool) []object {
	from := slices.IndexFunc(items, func(o object) bool { return str(o, "id") == source })
	to := slices.IndexFunc(items, func(o object) bool { return str(o, "id") == target })
	if from < 0 || to < 0 || from == to {
		return nil
	}
	if from < to {
		to--
	}
	if after {
		to++
	}
	if from == to {
		return nil
	}
	next := slices.Delete(slices.Clone(items), from, from+1)
	return slices.Insert(next, to, items[from])
}

// The endpoint API needs every rule ID. Keep other folders' priority slots intact.
func variantOrder(items []object, source, target string, after bool) []string {
	folder := str(lookup(items, source), "folderId")
	var siblings []object
	var slots []int
	ids := make([]string, len(items))
	for i, item := range items {
		ids[i] = str(item, "id")
		if str(item, "folderId") == folder {
			siblings = append(siblings, item)
			slots = append(slots, i)
		}
	}
	ordered := insertBeside(siblings, source, target, after)
	if ordered == nil {
		return nil
	}
	for i, item := range ordered {
		ids[slots[i]] = str(item, "id")
	}
	return ids
}
