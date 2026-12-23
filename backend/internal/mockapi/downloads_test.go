package mockapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDownloads(t *testing.T) {
	dir := t.TempDir()
	router := NewRouter(Config{BasePath: "/studio", DownloadsDir: dir}, nil)
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/studio/api/downloads"+path, nil))
		return w
	}
	if w := get(""); w.Code != 200 || w.Body.String() != `{"data":[]}` {
		t.Fatal(w.Body.String())
	}
	files := map[string]bool{}
	for _, arch := range []string{"amd64", "arm64"} {
		for _, suffix := range []string{"linux-" + arch + ".tar.gz", "windows-" + arch + ".zip", "windows-" + arch + "-setup.exe", "macos-" + arch + ".pkg", "macos-" + arch + ".tar.gz"} {
			name := "reqmocker-1.2.3-rc.1-" + suffix
			files[name] = true
			if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "private.txt"), []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	var list struct {
		Data []downloadPackage `json:"data"`
	}
	if err := json.Unmarshal(get("").Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Data) != len(files) {
		t.Fatalf("packages: %+v", list)
	}
	for _, pkg := range list.Data {
		w := get("/" + pkg.Filename)
		if !files[pkg.Filename] || pkg.Version != "1.2.3-rc.1" || w.Code != 200 || w.Body.String() != pkg.Filename || !strings.Contains(w.Header().Get("Content-Disposition"), pkg.Filename) {
			t.Errorf("download failed: %+v", pkg)
		}
	}
	for _, name := range []string{"private.txt", "reqmocker-1.2.3-windows-amd64.zip", "..%2Fprivate.txt"} {
		if w := get("/" + name); w.Code != 404 {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
}
