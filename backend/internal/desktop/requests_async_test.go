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
	a.Press("role:button B")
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
