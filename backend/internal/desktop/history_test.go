package desktop

import (
	"fmt"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/waite1x/mocker/internal/mockapi"
)

func TestHistoryPaginationMatchesWebPageSize(t *testing.T) {
	entries := make([]historyEntry, 21)
	for i := range entries {
		entries[i] = historyEntry{
			ID:        fmt.Sprint(i),
			Request:   draft{Name: fmt.Sprintf("Request %02d", i), Method: "GET", URL: fmt.Sprintf("https://example.test/%d", i)},
			Response:  mockapi.HTTPResponse{Status: 200},
			CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
		}
	}
	w := &workspace{page: "history", project: "p", history: defaultHistoryFilter(), data: object{"data": object{"history": pretty(entries)}}}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 900))
	a.Find("text:Request 00")
	a.Find("id:history-pagination")
	a.Press("id:history-pagination >> role:button 2")
	a.Find("text:Request 20")
	if w.historyPage != 2 {
		t.Fatalf("page is %d after selecting page 2", w.historyPage)
	}
}

func TestClientHistoryStatusBadgesShowSeverity(t *testing.T) {
	entries := []historyEntry{
		{ID: "ok", Request: draft{Name: "Healthy", Method: "GET", URL: "https://example.test/ok"}, Response: mockapi.HTTPResponse{Status: 200}},
		{ID: "failed", Request: draft{Name: "Failed", Method: "POST", URL: "https://example.test/failed"}, Response: mockapi.HTTPResponse{Status: 500}},
	}
	w := &workspace{page: "client", project: "p", httpPanel: "history", clientHistoryFilter: defaultHistoryFilter(), data: object{"data": object{"history": pretty(entries)}}}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 820))
	success := a.Find("id:http-history-status-ok")
	failure := a.Find("id:http-history-status-failed")
	if success.Style.Background == failure.Style.Background {
		t.Fatal("successful and failed history statuses use the same badge color")
	}
	a.Type("id:http-history-search", "failed")
	if a.Exists("id:http-history-entry-ok") {
		t.Fatal("search did not filter entries")
	}
	a.Press("id:http-history-reset")
	a.Find("id:http-history-entry-ok")
	if w.clientHistoryFilter != defaultHistoryFilter() || w.clientHistoryPage != 1 {
		t.Fatal(w.clientHistoryFilter)
	}
}

func TestHistoryFilters(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 30, 0, 0, time.FixedZone("CST", 8*3600))
	var e historyEntry
	e.Request.Method = "get"
	e.Response.Status = 404
	e.Response.FinalURL = "https://example.org/Final"
	f := historyFilter{query: "  FINAL ", method: "GET", status: "4xx", period: "hour"}
	e.CreatedAt = now.Add(-time.Hour).UTC().Format(time.RFC3339Nano)
	if !f.matches(e, now) {
		t.Fatal("inclusive cutoff and redirect target")
	}
	f.period = "today"
	if f.matches(e, now) {
		t.Fatal("local midnight cutoff")
	}
	e.CreatedAt = now.Format(time.RFC3339Nano)
	if !f.matches(e, now) {
		t.Fatal("today")
	}
	f.method = "POST"
	if f.matches(e, now) {
		t.Fatal("method mismatch")
	}
	f.method = "all"
	f.status = "5xx"
	if f.matches(e, now) {
		t.Fatal("status mismatch")
	}
}
