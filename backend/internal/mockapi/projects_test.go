package mockapi

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestMockProjectIsolation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.sqlite")
	open := func(legacy bool) *Store {
		t.Helper()
		opener := OpenStore
		if legacy {
			opener = openDatabase
		}
		s, err := opener(path)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	legacy := open(true)
	folder, err := legacy.CreateFolder(FolderInput{Name: "legacy"})
	if err != nil {
		t.Fatal(err)
	}
	if err = legacy.Close(); err != nil {
		t.Fatal(err)
	}

	config := Config{BasePath: "/studio", MockPrefix: "/serve"}
	store := open(false)
	defer func() { store.Close() }()
	router := NewRouter(config, store)
	call := func(method, url, body string, want int) string {
		t.Helper()
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, "/studio"+url, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, url, w.Code, want, w.Body.String())
		}
		return w.Body.String()
	}
	var list struct{ Data []Project }
	if err = json.Unmarshal([]byte(call("GET", "/api/projects", "", 200)), &list); err != nil || len(list.Data) != 1 {
		t.Fatalf("initial projects: %v %v", list, err)
	}
	var created struct{ Data Project }
	if err = json.Unmarshal([]byte(call("POST", "/api/projects", `{"name":"Another"}`, 201)), &created); err != nil {
		t.Fatal(err)
	}
	first, second := list.Data[0].ID, created.Data.ID
	a, b := "/api/projects/"+first, "/api/projects/"+second
	if !strings.Contains(call("GET", a+"/tree", "", 200), folder.ID) || strings.Contains(call("GET", b+"/tree", "", 200), folder.ID) {
		t.Fatal("legacy folder assigned incorrectly")
	}
	call("DELETE", b+"/folders/"+folder.ID, "", 404)
	call("GET", "/api/tree", "", 404)
	call("GET", "/api/projects/unknown/tree", "", 404)
	call("GET", "/serve/unknown/orders", "", 404)
	call("PUT", b, `{"name":"Renamed"}`, 200)
	for _, id := range []string{first, second} {
		payload := fmt.Sprintf(`{"endpoints":[{"name":"Orders","method":"GET","path":"/orders","enabled":true,"variants":[{"name":"Default","enabled":true,"responseType":"text","responseBody":"%s","status":200}]}]}`, id)
		call("POST", "/api/projects/"+id+"/endpoints/import", payload, 201)
		if got := call("GET", "/serve/"+id+"/orders", "", 200); got != id {
			t.Fatalf("wrong project response %s", got)
		}
	}
	var endpoints struct{ Data []Endpoint }
	if err = json.Unmarshal([]byte(call("GET", a+"/endpoints", "", 200)), &endpoints); err != nil || len(endpoints.Data) != 1 {
		t.Fatal("missing endpoint")
	}
	call("DELETE", b+"/endpoints/"+endpoints.Data[0].ID, "", 404)
	if strings.Contains(call("GET", b+"/endpoints/export", "", 200), first) {
		t.Fatal("cross-project export")
	}
	call("DELETE", a+"/requests", "", 200)
	if err = store.Close(); err != nil {
		t.Fatal(err)
	}
	store = open(false)
	router = NewRouter(config, store)
	if !strings.Contains(call("GET", b, "", 200), "Renamed") {
		t.Fatal("rename not persisted")
	}
	for id, want := range map[string]int{first: 0, second: 1} {
		var logs struct{ Total int }
		if err = json.Unmarshal([]byte(call("GET", "/api/projects/"+id+"/requests", "", 200)), &logs); err != nil || logs.Total != want {
			t.Fatalf("project %s: logs=%d want %d", id, logs.Total, want)
		}
		if call("GET", "/serve/"+id+"/orders", "", 200) != id {
			t.Fatal("wrong project after restart")
		}
	}
}

func TestOpenStoreRepairsMissingOriginalProject(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing-original.sqlite")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	remaining, err := store.SaveProject("", "Remaining")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.db.Exec("DELETE FROM mock_projects WHERE original=1"); err != nil {
		t.Fatal(err)
	}
	if err = store.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if reopened.projectID != remaining.ID {
		t.Fatalf("default project = %q, want %q", reopened.projectID, remaining.ID)
	}
	var originals int
	if err = reopened.db.QueryRow("SELECT COUNT(*) FROM mock_projects WHERE original=1").Scan(&originals); err != nil || originals != 1 {
		t.Fatalf("original projects = %d, want 1: %v", originals, err)
	}
}

func TestDeletingOriginalProjectPromotesRemainingProject(t *testing.T) {
	path := filepath.Join(t.TempDir(), "delete-original.sqlite")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	projects, err := store.ListProjects()
	if err != nil {
		t.Fatal(err)
	}
	originalID := projects[0].ID
	remaining, err := store.SaveProject("", "Remaining")
	if err != nil {
		t.Fatal(err)
	}

	router := NewRouter(Config{}, store)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest("DELETE", "/api/projects/"+originalID, nil))
	if recorder.Code != 204 {
		t.Fatalf("delete status = %d, want 204: %s", recorder.Code, recorder.Body.String())
	}
	if err = store.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if reopened.projectID != remaining.ID {
		t.Fatalf("default project = %q, want %q", reopened.projectID, remaining.ID)
	}
	var originals int
	if err = reopened.db.QueryRow("SELECT COUNT(*) FROM mock_projects WHERE original=1").Scan(&originals); err != nil || originals != 1 {
		t.Fatalf("original projects = %d, want 1: %v", originals, err)
	}
}
