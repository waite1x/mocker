package application

import (
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/waite1x/mocker/internal/mockapi"
)

func TestSharedRuntime(t *testing.T) {
	t.Setenv("HOSTNAME", "127.0.0.1")
	t.Setenv("PORT", "0")
	t.Setenv("VITE_BASE_PATH", "/studio")
	t.Setenv("MOCK_API_PREFIX", "/mock")
	t.Setenv("DATABASE_PATH", filepath.Join(t.TempDir(), "shared.sqlite"))
	app, err := Start(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	}()
	base := "http://127.0.0.1:" + app.Config.Port + "/studio"
	call := func(method, path, body string, status int) string {
		t.Helper()
		request, err := http.NewRequestWithContext(t.Context(), method, base+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Content-Type", "application/json")
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		raw, err := io.ReadAll(response.Body)
		if err != nil || response.StatusCode != status {
			t.Fatalf("%s %s: %d %s %v", method, path, response.StatusCode, raw, err)
		}
		return string(raw)
	}
	project, err := app.Store.SaveProject("", "desktop")
	if err != nil {
		t.Fatal(err)
	}
	direct, err := app.Store.ProjectStore(project.ID)
	if err != nil {
		t.Fatal(err)
	}
	prefix := "/api/projects/" + project.ID
	var created struct{ Data mockapi.Endpoint }
	raw := call("POST", prefix+"/endpoints", `{"name":"From API","method":"GET","path":"/orders"}`, 201)
	if err := json.Unmarshal([]byte(raw), &created); err != nil {
		t.Fatal(err)
	}
	endpoint, found, err := direct.GetEndpoint(created.Data.ID)
	if err != nil || !found || endpoint.Name != "From API" {
		t.Fatal("API write missing from direct store")
	}
	variant, found, err := direct.CreateVariant(endpoint.ID, mockapi.VariantInput{Name: "desktop", Enabled: true, Status: 200, ResponseType: "text", ResponseBody: "shared", BodyFormat: "json"})
	if err != nil || !found {
		t.Fatalf("direct write failed: %v", err)
	}
	route := "/mock/" + project.ID + "/orders"
	if call("GET", route, "", 200) != "shared" {
		t.Fatal("direct response missing")
	}
	call("PATCH", prefix+"/endpoints/"+endpoint.ID+"/variants/"+variant.ID+"/toggle", `{"enabled":false}`, 200)
	call("GET", route, "", 404)
	stats, err := direct.Dashboard()
	if err != nil || stats.Requests != 2 || stats.Errors != 1 || stats.EnabledVariants != 0 {
		t.Fatalf("dashboard mismatch: %+v %v", stats, err)
	}
	if err := direct.WriteWorkspace("active-tab", "from-desktop"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(call("GET", prefix+"/http-data", "", 200), "from-desktop") {
		t.Fatal("workspace write missing")
	}
	call("PUT", prefix+"/http-data/active-tab", `{"value":"\"from-web\""}`, 200)
	var tab string
	if err := direct.ReadWorkspace("active-tab", &tab); err != nil || tab != "from-web" {
		t.Fatalf("workspace mismatch: %q %v", tab, err)
	}
}
