package desktop

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

const historyPageSize = 20

type historyFilter struct{ query, method, status, period string }

func defaultHistoryFilter() historyFilter {
	return historyFilter{method: "all", status: "all", period: "all"}
}

func observedHistoryMethods(raw []json.RawMessage) []string {
	seen := map[string]bool{}
	for _, data := range raw {
		var entry historyEntry
		if json.Unmarshal(data, &entry) != nil {
			continue
		}
		if method := strings.ToUpper(strings.TrimSpace(entry.Request.Method)); method != "" {
			seen[method] = true
		}
	}
	methods := make([]string, 0, len(seen))
	for method := range seen {
		methods = append(methods, method)
	}
	slices.SortFunc(methods, func(a, b string) int {
		ai, bi := slices.Index(requestMethodNames, a), slices.Index(requestMethodNames, b)
		if ai >= 0 && bi >= 0 {
			return ai - bi
		}
		if ai >= 0 {
			return -1
		}
		if bi >= 0 {
			return 1
		}
		return strings.Compare(a, b)
	})
	return methods
}

func (f historyFilter) matches(entry historyEntry, now time.Time) bool {
	d, r := entry.Request, entry.Response
	method := strings.ToUpper(d.Method)
	if f.method != "all" && f.method != method {
		return false
	}
	if f.status != "all" && f.status != strconv.Itoa(r.Status/100)+"xx" {
		return false
	}
	var cutoff time.Time
	switch f.period {
	case "hour":
		cutoff = now.Add(-time.Hour)
	case "today":
		cutoff = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	case "week":
		cutoff = now.Add(-7 * 24 * time.Hour)
	case "month":
		cutoff = now.Add(-30 * 24 * time.Hour)
	}
	if !cutoff.IsZero() {
		t, e := time.Parse(time.RFC3339Nano, entry.CreatedAt)
		if e != nil || t.Before(cutoff) {
			return false
		}
	}
	q := strings.ToLower(strings.TrimSpace(f.query))
	if q == "" {
		return true
	}
	for _, value := range []string{d.Name, d.URL, d.Description, method, strconv.Itoa(r.Status), r.StatusText, r.FinalURL} {
		if strings.Contains(strings.ToLower(value), q) {
			return true
		}
	}
	return false
}

func (w *workspace) historyView(cx *core.Scope) []node {
	var raw []json.RawMessage
	if e := json.Unmarshal([]byte(w.read("history")), &raw); e != nil {
		return []node{label(e.Error())}
	}
	methodOptions := []ui.Option[string]{{Value: "all", Label: tr("全部方法")}}
	for _, method := range observedHistoryMethods(raw) {
		methodOptions = append(methodOptions, ui.Option[string]{Value: method, Label: method})
	}
	f := &w.history
	nodes := []node{
		row(
			grow(field(cx, &f.query, tr("名称、说明、网址或状态"), false)),
			btn(tr("搜索"), func() { w.historyPage = 1; w.redraw() }),
			btn(tr("重置"), func() { w.history = defaultHistoryFilter(); w.historyPage = 1; w.redraw() }),
		),
		row(
			label(tr("方法")),
			grow(ui.Select[string]{Placement: core.PlaceBottom, Style: autoSelectStyle(), Value: func() string { return f.method }, Options: methodOptions, OnChange: func(value string) { f.method = value; w.historyPage = 1; w.redraw() }}),
			label(tr("状态")),
			grow(w.picker(f.status, "all 2xx 3xx 4xx 5xx", func(v string) { f.status = v; w.historyPage = 1 })),
			label(tr("时间")),
			grow(w.picker(f.period, "all hour today week month", func(v string) { f.period = v; w.historyPage = 1 })),
		),
	}
	confirm := func(title string, next []json.RawMessage) {
		w.confirmPrompt(title, func() { w.write("history", pretty(next)) })
	}
	type matchedEntry struct {
		index int
		entry historyEntry
	}
	var matches []matchedEntry
	now := time.Now()
	for i, data := range raw {
		var entry historyEntry
		if json.Unmarshal(data, &entry) == nil && f.matches(entry, now) {
			matches = append(matches, matchedEntry{index: i, entry: entry})
		}
	}
	pages := max(1, (len(matches)+historyPageSize-1)/historyPageSize)
	if w.historyPage < 1 {
		w.historyPage = 1
	}
	if w.historyPage > pages {
		w.historyPage = pages
	}
	start := (w.historyPage - 1) * historyPageSize
	end := min(start+historyPageSize, len(matches))
	rows := make([]node, 0, end-start)
	for _, matched := range matches[start:end] {
		i, entry := matched.index, matched.entry
		stamp := entry.CreatedAt
		if t, e := time.Parse(time.RFC3339Nano, stamp); e == nil {
			stamp = t.Local().Format("01-02 15:04")
		}
		d := entry.Request
		rows = append(rows, row(
			label(stamp),
			label(strconv.Itoa(entry.Response.Status)),
			grow(btn(d.Method+"   "+d.Name+"   "+d.URL, func() { w.openSaved(d, "", "", entry.ID, &entry.Response) })),
			btn(tr("删除"), func() { confirm(tr("删除这条发送历史？"), slices.Delete(slices.Clone(raw), i, i+1)) }),
		))
	}
	nodes = append(nodes, row(
		label(fmt.Sprintf(tr("显示 %d / %d 条"), len(rows), len(matches))),
		btn(tr("清空全部"), func() { confirm(tr("删除全部发送历史，包括筛选外的记录？"), []json.RawMessage{}) }),
	))
	nodes = append(nodes, rows...)
	if pages > 1 {
		nodes = append(nodes, ui.Pagination{
			Page:          func() int { return w.historyPage },
			TotalPages:    func() int { return pages },
			VisiblePages:  5,
			Label:         tr("历史记录分页"),
			PreviousLabel: tr("上一页"),
			NextLabel:     tr("下一页"),
			TestID:        "history-pagination",
			OnChange:      func(page int) { w.historyPage = page; w.redraw() },
		})
	}
	if len(matches) == 0 {
		message := tr("尚无发送历史")
		if len(raw) > 0 {
			message = tr("没有符合条件的发送历史")
		}
		nodes = append(nodes, label(message))
	}
	return nodes
}
