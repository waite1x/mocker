package desktop

import (
	"slices"
	"testing"
)

func TestCollectionSiblingOrderAndParentChoices(t *testing.T) {
	group := collection{
		Folders: []requestFolder{
			{ID: "child", ParentID: "root"},
			{ID: "grandchild", ParentID: "child"},
			{ID: "other", Order: 8},
			{ID: "root", Order: 2},
		},
		Requests: []savedRequest{
			{ID: "last", FolderID: "child", Order: 9},
			{ID: "outside", Order: 4},
			{ID: "first", FolderID: "child", Order: 3},
		},
	}
	group.sortTree()
	if got := group.validParents("root"); !slices.Equal(got, []string{"", "other"}) {
		t.Fatalf("invalid parent choices %v", got)
	}
	if group.Folders[0].ID != "root" || group.Folders[1].Order != 1 {
		t.Fatalf("folders %+v", group.Folders)
	}
	rs := group.Requests
	if rs[0].ID != "outside" || rs[0].Order != 0 || rs[1].ID != "first" || rs[1].Order != 0 || rs[2].Order != 1 {
		t.Fatalf("requests %+v", rs)
	}
	rs[1].Order, rs[2].Order = rs[2].Order, rs[1].Order
	group.sortTree()
	if rs[1].ID != "last" || rs[2].ID != "first" {
		t.Fatal("lost sibling order")
	}
}
