package desktop

import (
	"cmp"
	"maps"
	"slices"
)

type collectionGroupDrag struct{ ID string }

func (a *app) reorderCollectionGroups(sourceID, targetID string, after bool) {
	if sourceID == "" || targetID == "" || sourceID == targetID {
		return
	}
	items := slices.Clone(a.collections.Peek())
	from := slices.IndexFunc(items, func(item namedItem) bool { return item.ID == sourceID })
	to := slices.IndexFunc(items, func(item namedItem) bool { return item.ID == targetID })
	if from < 0 || to < 0 {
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
	moving := items[from]
	items = slices.Insert(slices.Delete(items, from, from+1), to, moving)
	a.persistNamedItems("collections", items)
}

func (a *app) dropCollectionNode(source collectionDrag, target collectionTreeNode, ratio float64) {
	if source.CollectionID != target.Collection || source.ID == "" {
		return
	}
	kind, parentKey := "folders", "parentId"
	if source.Kind == "request" {
		kind, parentKey = "requests", "folderId"
	}
	if source.Kind != "folder" && source.Kind != "request" {
		return
	}
	if target.Kind == "request" && source.Kind != "request" {
		return
	}
	if target.Kind != "folder" && target.Kind != "request" {
		return
	}

	items := slices.Clone(a.collections.Peek())
	for i := range items {
		if items[i].ID != source.CollectionID {
			continue
		}
		items[i].Raw = maps.Clone(items[i].Raw)
		rows := objects(items[i].Raw[kind])
		var sourceRow map[string]any
		for _, row := range rows {
			if text(row, "id") == source.ID {
				sourceRow = maps.Clone(row)
				break
			}
		}
		if sourceRow == nil {
			return
		}
		oldParent := text(sourceRow, parentKey)
		inside := target.Kind == "folder" && !(source.Kind == "folder" && (ratio < .25 || ratio > .75))
		newParent := ""
		if inside {
			newParent = text(target.Folder, "id")
		} else if target.Kind == "folder" {
			newParent = text(target.Folder, parentKey)
		} else {
			newParent = text(target.Request, parentKey)
		}
		if source.Kind == "folder" && collectionFolderWouldCycle(objects(items[i].Raw["folders"]), source.ID, newParent) {
			return
		}

		rows = slices.DeleteFunc(rows, func(row map[string]any) bool { return text(row, "id") == source.ID })
		if newParent == "" {
			delete(sourceRow, parentKey)
		} else {
			sourceRow[parentKey] = newParent
		}

		var siblings []map[string]any
		for _, row := range rows {
			if text(row, parentKey) == newParent {
				siblings = append(siblings, row)
			}
		}
		slices.SortStableFunc(siblings, func(left, right map[string]any) int {
			return cmp.Compare(intValue(left["order"]), intValue(right["order"]))
		})
		at := len(siblings)
		if !inside {
			targetID := text(target.Request, "id")
			if target.Kind == "folder" {
				targetID = text(target.Folder, "id")
			}
			at = slices.IndexFunc(siblings, func(row map[string]any) bool { return text(row, "id") == targetID })
			if at < 0 {
				return
			}
			if ratio > .5 {
				at++
			}
		}
		siblings = slices.Insert(siblings, at, sourceRow)
		for order, row := range siblings {
			row["order"] = order
		}
		for j, row := range rows {
			if text(row, parentKey) == newParent {
				rows[j] = maps.Clone(row)
			}
		}
		rows = append(rows, sourceRow)
		if oldParent != newParent {
			var oldSiblings []map[string]any
			for _, row := range rows {
				if text(row, parentKey) == oldParent {
					oldSiblings = append(oldSiblings, row)
				}
			}
			slices.SortStableFunc(oldSiblings, func(left, right map[string]any) int {
				return cmp.Compare(intValue(left["order"]), intValue(right["order"]))
			})
			for order, row := range oldSiblings {
				row["order"] = order
			}
		}
		items[i].Raw[kind] = rows
		break
	}
	a.persistNamedItems("collections", items)
}
