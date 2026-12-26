package application

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/waite1x/mocker/internal/mockapi"
)

func TestSharedRuntime(t *testing.T) {
	t.Setenv("HOSTNAME", "127.0.0.1")
	t.Setenv("PORT", "0")
	t.Setenv("WEB_SUB_PATH", "/studio")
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

func TestDesktopRuntimeUsesAvailablePortAndHonorsExplicitPort(t *testing.T) {
	start := func(name string) *Application {
		t.Helper()
		t.Setenv("REQMOCKER_HOST", "127.0.0.1")
		t.Setenv("DATABASE_PATH", filepath.Join(t.TempDir(), name+".sqlite"))
		app, err := StartDesktop(nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := app.Close(); err != nil {
				t.Error(err)
			}
		})
		return app
	}

	t.Run("default is ephemeral", func(t *testing.T) {
		t.Setenv("PORT", "")
		app := start("ephemeral")
		if app.Config.Port == "3000" || app.Config.Port == "0" || app.Config.Port == "" {
			t.Fatalf("desktop port = %q, want an assigned available port", app.Config.Port)
		}
		response, err := http.Get("http://127.0.0.1:" + app.Config.Port + "/api/health")
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("embedded health status = %d", response.StatusCode)
		}
	})

	t.Run("explicit port is preserved", func(t *testing.T) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		_, rawPort, err := net.SplitHostPort(listener.Addr().String())
		if closeErr := listener.Close(); closeErr != nil {
			t.Fatal(closeErr)
		}
		if err != nil {
			t.Fatal(err)
		}
		port, err := strconv.Atoi(rawPort)
		if err != nil || port < 1 {
			t.Fatalf("invalid test port %q: %v", rawPort, err)
		}
		t.Setenv("PORT", rawPort)
		app := start("explicit")
		if app.Config.Port != rawPort {
			t.Fatalf("desktop port = %q, want configured port %q", app.Config.Port, rawPort)
		}
	})
}
