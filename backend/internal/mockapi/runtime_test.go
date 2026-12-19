package mockapi

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeCORS(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "cors.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	projects, err := store.ListProjects()
	if err != nil {
		t.Fatal(err)
	}
	project, err := store.ProjectStore(projects[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	endpoint, err := project.CreateEndpoint(EndpointInput{Name: "Orders", Enabled: true, Method: "GET", Path: "/orders"})
	if err != nil {
		t.Fatal(err)
	}
	_, ok, err := project.CreateVariant(endpoint.ID, VariantInput{
		Name:            "Default",
		Enabled:         true,
		Status:          200,
		ResponseType:    "json",
		ResponseBody:    `{"ok":true}`,
		ResponseHeaders: map[string]string{"X-Mock-Trace": "trace-1"},
	})
	if err != nil || !ok {
		t.Fatalf("create variant: %v %v", ok, err)
	}

	router := NewRouter(Config{}, store)
	request := func(method, path, origin string, headers map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, nil)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		for key, value := range headers {
			req.Header.Set(key, value)
		}
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		return recorder
	}
	mockPath := "/mock/" + project.projectID + "/orders"

	preflight := request("OPTIONS", mockPath, "https://client.example", map[string]string{
		"Access-Control-Request-Method":  "GET",
		"Access-Control-Request-Headers": "authorization, x-client-version",
	})
	if preflight.Code != 204 {
		t.Fatalf("preflight status = %d, want 204", preflight.Code)
	}
	assertHeader(t, preflight, "Access-Control-Allow-Origin", "https://client.example")
	assertHeader(t, preflight, "Access-Control-Allow-Credentials", "true")
	assertHeader(t, preflight, "Access-Control-Allow-Methods", runtimeCORSAllowMethods)
	assertHeader(t, preflight, "Access-Control-Allow-Headers", "authorization, x-client-version")
	for _, value := range []string{"Origin", "Access-Control-Request-Method", "Access-Control-Request-Headers"} {
		if !strings.Contains(preflight.Header().Get("Vary"), value) {
			t.Fatalf("Vary %q does not contain %q", preflight.Header().Get("Vary"), value)
		}
	}

	response := request("GET", mockPath, "https://client.example", nil)
	if response.Code != 200 || response.Body.String() != `{"ok":true}` {
		t.Fatalf("response = %d %q", response.Code, response.Body.String())
	}
	assertHeader(t, response, "Access-Control-Allow-Origin", "https://client.example")
	assertHeader(t, response, "Access-Control-Allow-Credentials", "true")
	assertHeader(t, response, "X-Mock-Trace", "trace-1")
	exposed := response.Header().Get("Access-Control-Expose-Headers")
	for _, value := range []string{"Content-Disposition", "X-Mock-Trace"} {
		if !strings.Contains(exposed, value) {
			t.Fatalf("Access-Control-Expose-Headers %q does not contain %q", exposed, value)
		}
	}

	withoutOrigin := request("GET", mockPath, "", nil)
	assertHeader(t, withoutOrigin, "Access-Control-Allow-Origin", "*")
	if withoutOrigin.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Fatal("credentialed CORS enabled without an Origin header")
	}
}

func assertHeader(t *testing.T, response *httptest.ResponseRecorder, key, want string) {
	t.Helper()
	if got := response.Header().Get(key); got != want {
		t.Fatalf("%s = %q, want %q", key, got, want)
	}
}
