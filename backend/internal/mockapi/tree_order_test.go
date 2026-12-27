package mockapi

import (
	"path/filepath"
	"testing"
)

func TestTreeSiblingOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "order.sqlite")
	s, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	a, err := s.CreateFolder(FolderInput{Name: "A"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.CreateFolder(FolderInput{Name: "B"})
	if err != nil {
		t.Fatal(err)
	}
	endpoint := func(name string, folder *string) string {
		e, err := s.CreateEndpoint(EndpointInput{Name: name, Method: "GET", Path: "/" + name, FolderID: folder})
		if err != nil {
			t.Fatal(err)
		}
		return e.ID
	}
	x, y, z := endpoint("x", &a.ID), endpoint("y", &a.ID), endpoint("z", &b.ID)
	for _, in := range []TreeMoveInput{{Type: "folder", ID: a.ID, TargetID: b.ID, Position: "after"}, {Type: "endpoint", ID: y, TargetID: x, Position: "before"}} {
		if ok, err := s.MoveTreeNode(in); !ok || err != nil {
			t.Fatal(in, err)
		}
	}
	if ok, err := s.MoveTreeNode(TreeMoveInput{Type: "endpoint", ID: z, TargetID: y, Position: "before"}); ok || err == nil {
		t.Fatal("accepted different parents")
	}
	s.Close()
	s, err = OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := s.ManagementTree()
	if err != nil || len(tree.Folders) != 2 || tree.Folders[0].ID != b.ID || len(tree.Endpoints) != 3 || tree.Endpoints[0].ID != y || tree.Endpoints[1].ID != x {
		t.Fatalf("%+v %v", tree, err)
	}
}
