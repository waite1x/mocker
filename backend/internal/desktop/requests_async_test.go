package desktop

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/waite1x/mocker/internal/mockapi"
)

func TestAddressBarSendAndCancel(t *testing.T) {
	started := make(chan string, 2)
	cancelled := make(chan struct{}, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		var input mockapi.HTTPRequest
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
			return
		}
		started <- input.URL
		select {
		case <-r.Context().Done():
			cancelled <- struct{}{}
		case <-time.After(3 * time.Second):
			t.Error("request was not cancelled")
		}
	}))
	defer srv.Close()
	c := &composer{id: "tab", draft: newTab().Request, section: "正文"}
	w := workspace{page: "client", active: c, tabs: []*composer{c}, local: srv.URL, server: srv.URL}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 820))
	a.Type("id:http-url", "https://example.org/users/{id}?limit=5")
	a.Press("role:tab 参数")
	a.Find("role:tab 参数 (2)")
	if c.URL != "https://example.org/users/{id}" || len(c.Params) != 1 || len(c.PathParams) != 1 {
		t.Fatal(c.draft)
	}
	a.Press("id:http-pair-enabled-" + c.Params[0].ID)
	a.Find("role:tab 参数 (1)")
	a.Press("role:button 添加参数")
	a.Find("role:tab 参数 (1)")
	a.Type("id:http-pair-key-"+c.Params[1].ID, "new")
	a.Find("role:tab 参数 (2)")
	for i := range 2 {
		a.Clear("id:http-url")
		a.Type("id:http-url", "https://example.org/orders?sort=asc")
		if i == 0 {
			a.Key("enter")
		} else {
			a.Press("id:http-send")
		}
		a.WaitUntil(2*time.Second, func() bool { return len(started) > 0 })
		if address := <-started; !strings.Contains(address, "sort=asc") || strings.Contains(address, "limit=") {
			t.Fatal(address)
		}
		a.Press("id:http-stop")
		a.WaitUntil(time.Second, func() bool { return len(cancelled) > 0 })
		<-cancelled
		a.Find("id:http-send")
		if c.sending || c.sendError != "" || c.response != nil {
			t.Fatal("canceled response changed the tab")
		}
	}
}

func TestPersistHistorySerializesConcurrentSends(t *testing.T) {
	var mu sync.Mutex
	raw := "[]"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			mu.Lock()
			value := raw
			mu.Unlock()
			fmt.Fprintf(w, `{"data":{"history":%q}}`, value)
		case http.MethodPut:
			var body struct {
				Value string `json:"value"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			mu.Lock()
			raw = body.Value
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, `{"success":true}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	w := &workspace{}
	const count = 16
	var wg sync.WaitGroup
	errCh := make(chan error, count)
	for i := range count {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			entry := historyEntry{ID: fmt.Sprint(i), CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
			_, err := w.persistHistory(srv.URL, "/projects/p", entry)
			if err != nil {
				errCh <- err
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}

	var entries []historyEntry
	if err := json.Unmarshal([]byte(raw), &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != count {
		t.Fatalf("history has %d entries, want %d", len(entries), count)
	}
}

func TestNativeComposerSendsAcrossTabsWithoutCanceling(t *testing.T) {
	secondStarted := make(chan struct{})
	var once sync.Once
	var mu sync.Mutex
	historyRaw := "[]"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/http/execute":
			var input mockapi.HTTPRequest
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if strings.HasSuffix(input.URL, "/a") {
				select {
				case <-secondStarted:
				case <-r.Context().Done():
					return
				case <-time.After(2 * time.Second):
					http.Error(w, "second request never started", http.StatusGatewayTimeout)
					return
				}
			} else {
				once.Do(func() { close(secondStarted) })
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(mockapi.HTTPResponse{Status: 200, StatusText: "OK", Body: input.URL})
		case r.Method == http.MethodGet && r.URL.Path == "/api/projects/p/http-data":
			mu.Lock()
			value := historyRaw
			mu.Unlock()
			fmt.Fprintf(w, `{"data":{"history":%q}}`, value)
		case r.Method == http.MethodPut && r.URL.Path == "/api/projects/p/http-data/history":
			var body struct {
				Value string `json:"value"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			mu.Lock()
			historyRaw = body.Value
			mu.Unlock()
			fmt.Fprint(w, `{"success":true}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	aDraft := newTab().Request
	aDraft.Name, aDraft.URL = "A", "https://request.example/a"
	bDraft := newTab().Request
	bDraft.Name, bDraft.URL = "B", "https://request.example/b"
	aTab := &composer{draft: aDraft, section: "正文"}
	bTab := &composer{draft: bDraft, section: "正文"}
	w := &workspace{page: "client", project: "p", server: srv.URL, local: srv.URL, data: object{"data": object{"history": "[]"}}, tabs: []*composer{aTab, bTab}, active: aTab}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 960))
	a.Press("id:http-send")
	a.Press("role:tab B")
	a.Press("id:http-send")
	a.WaitUntil(4*time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		var entries []historyEntry
		return json.Unmarshal([]byte(historyRaw), &entries) == nil && len(entries) == 2
	})
	mu.Lock()
	defer mu.Unlock()
	var entries []historyEntry
	if err := json.Unmarshal([]byte(historyRaw), &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Response.Body == entries[1].Response.Body {
		t.Fatalf("concurrent tab results were lost or duplicated: %#v", entries)
	}
	for _, entry := range entries {
		if entry.Execution == nil || entry.Execution.Method != "GET" || entry.Execution.SendLocation != "browser" || !strings.HasPrefix(entry.Execution.URL, "https://request.example/") {
			t.Fatalf("execution snapshot missing or incomplete: %#v", entry.Execution)
		}
	}
}

func TestBackgroundRequestKeepsEnvironmentLayout(t *testing.T) {
	env := defaultEnv()
	initial := object{"data": object{"environments": pretty([]environment{env}), "active-environment": pretty(env.ID), "history": "[]"}}
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/http/execute":
			select {
			case <-release:
			case <-r.Context().Done():
				return
			case <-time.After(3 * time.Second):
				return
			}
			json.NewEncoder(rw).Encode(mockapi.HTTPResponse{Status: 200, Body: "ready"})
		case "/api/projects/p/http-data":
			json.NewEncoder(rw).Encode(initial)
		case "/api/projects/p/http-data/history":
			fmt.Fprint(rw, "{}")
		default:
			http.NotFound(rw, r)
		}
	}))
	defer server.Close()
	c := &composer{id: "a", draft: newTab().Request, section: "正文"}
	c.URL = "https://example.org"
	w := workspace{page: "client", project: "p", local: server.URL, server: server.URL, tabs: []*composer{c}, active: c, data: initial}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 820))
	a.Press("id:http-send")
	a.Press("id:http-environment-settings")
	a.WaitUntil(2*time.Second, func() bool { return w.page == "environments" && a.Exists("id:environment-name") })
	bounds := a.Find("id:environment-editor").Bounds()
	revision := w.tick.GetUntracked()
	close(release)
	a.WaitUntil(3*time.Second, func() bool { return c.response != nil && w.read("history") != "[]" })
	if w.tick.GetUntracked() != revision || a.Find("id:environment-editor").Bounds() != bounds {
		t.Fatal("background response or history write disturbed the environment editor")
	}
}
