package desktop

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const clientHistoryPageSize = 20

func (a *app) clientHistoryView() {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(8))).Children(func() {
		ui.SearchField(a.historyQuery).Placeholder(a.tr("搜索名称、URL、方法或状态")).Style(s.Of(s.Width(s.Fill), s.MinWidth(180))).OnChange(func() { a.historyPage.Set(1) })
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(4), s.Align(s.Center), s.Wrap(true))).Children(func() {
			ui.SelectNamed(a.historyMethod, a.historyMethods, a.option).Label(a.tr("方法")).Style(s.Grow(1), s.MinWidth(66)).OnChange(func() { a.historyPage.Set(1) })
			ui.SelectNamed(a.historyStatus, func() []string { return []string{"all", "2xx", "3xx", "4xx", "5xx"} }, func(value string) string {
				if value == "all" {
					return a.tr("全部状态")
				}
				return value
			}).Label(a.tr("状态")).Style(s.Grow(1), s.MinWidth(66)).OnChange(func() { a.historyPage.Set(1) })
			ui.SelectNamed(a.historyPeriod, func() []string { return []string{"all", "hour", "today", "week", "month"} }, a.option).Label(a.tr("时间")).Style(s.Grow(1), s.MinWidth(66)).OnChange(func() { a.historyPage.Set(1) })
			ui.Button("↺").Label(a.tr("重置")).Disabled(func() bool {
				return a.historyQuery.Get() == "" && a.historyMethod.Get() == "all" && a.historyStatus.Get() == "all" && a.historyPeriod.Get() == "all"
			}).OnClick(func() {
				a.historyQuery.Set("")
				a.historyMethod.Set("all")
				a.historyStatus.Set("all")
				a.historyPeriod.Set("all")
				a.historyPage.Set(1)
			})
		})
		ui.Dynamic(func() {
			all := a.clientHistory.Get()
			filtered := a.filteredClientHistory(all, time.Now())
			pages := max(1, (len(filtered)+clientHistoryPageSize-1)/clientHistoryPageSize)
			page := min(max(1, a.historyPage.Get()), pages)
			start := min((page-1)*clientHistoryPageSize, len(filtered))
			end := min(start+clientHistoryPageSize, len(filtered))
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(6))).Children(func() {
				ui.ScrollView().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))).Children(func() {
					for _, entry := range filtered[start:end] {
						a.clientHistoryRow(entry)
					}
					if len(filtered) == 0 {
						message := "没有符合条件的发送历史"
						if len(all) == 0 {
							message = "尚无发送历史"
						}
						ui.Text(a.tr(message)).Style(s.TextColor(s.Palette.TextMuted), s.Padding(8))
					}
				})
				if pages > 1 {
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
						ui.Button(a.tr("上一页")).Disabled(page <= 1).OnClick(func() { a.historyPage.Set(max(1, page-1)) })
						ui.Text(fmt.Sprintf(a.tr("%d / %d · %d 条"), page, pages, len(filtered))).Style(s.TextColor(s.Palette.TextMuted))
						ui.Button(a.tr("下一页")).Disabled(page >= pages).OnClick(func() { a.historyPage.Set(min(pages, page+1)) })
					})
				}
			})
		})
		ui.AlertDialog(a.historyClearOpen,
			a.tr("删除全部发送历史，包括筛选外的记录？"),
			a.tr("此操作不可撤销。"),
			ui.AlertButton{Label: a.tr("取消")},
			ui.AlertButton{Label: a.tr("清空"), Destructive: true, OnClick: func() { a.historyClearOpen.Set(false); a.clearClientHistory() }},
		)
	})
}

func (a *app) historyMethods() []string {
	seen := map[string]bool{"all": true}
	for _, entry := range a.clientHistory.Get() {
		request, _ := entry["request"].(map[string]any)
		if method := strings.ToUpper(strings.TrimSpace(text(request, "method"))); method != "" {
			seen[method] = true
		}
	}
	methods := []string{"all"}
	for method := range seen {
		if method != "all" {
			methods = append(methods, method)
		}
	}
	order := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	slices.SortFunc(methods[1:], func(left, right string) int {
		li, ri := slices.Index(order, left), slices.Index(order, right)
		if li >= 0 && ri >= 0 {
			return li - ri
		}
		if li >= 0 {
			return -1
		}
		if ri >= 0 {
			return 1
		}
		return strings.Compare(left, right)
	})
	return methods
}

func (a *app) filteredClientHistory(entries []map[string]any, now time.Time) []map[string]any {
	query := strings.ToLower(strings.TrimSpace(a.historyQuery.Get()))
	method, status, period := a.historyMethod.Get(), a.historyStatus.Get(), a.historyPeriod.Get()
	var cutoff time.Time
	switch period {
	case "hour":
		cutoff = now.Add(-time.Hour)
	case "today":
		cutoff = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	case "week":
		cutoff = now.Add(-7 * 24 * time.Hour)
	case "month":
		cutoff = now.Add(-30 * 24 * time.Hour)
	}
	filtered := make([]map[string]any, 0, len(entries))
	for _, entry := range entries {
		request, _ := entry["request"].(map[string]any)
		response, _ := entry["response"].(map[string]any)
		entryMethod := strings.ToUpper(text(request, "method"))
		code := intValue(response["status"])
		if method != "all" && method != entryMethod {
			continue
		}
		if status != "all" && status != strconv.Itoa(code/100)+"xx" {
			continue
		}
		if !cutoff.IsZero() {
			created, err := time.Parse(time.RFC3339Nano, text(entry, "createdAt"))
			if err != nil || created.Before(cutoff) {
				continue
			}
		}
		if query != "" {
			matched := false
			for _, value := range []string{text(request, "name"), text(request, "url"), text(request, "description"), entryMethod, strconv.Itoa(code), text(response, "statusText"), text(response, "finalUrl")} {
				if strings.Contains(strings.ToLower(value), query) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		filtered = append(filtered, entry)
	}
	return filtered
}

func (a *app) clientHistoryRow(entry map[string]any) {
	request, _ := entry["request"].(map[string]any)
	response, _ := entry["response"].(map[string]any)
	method := strings.ToUpper(text(request, "method"))
	name := defaultString(text(request, "name"), "新请求")
	status := intValue(response["status"])
	statusLabel := strconv.Itoa(status)
	if statusText := text(response, "statusText"); statusText != "" {
		statusLabel += " " + statusText
	}
	created := text(entry, "createdAt")
	if stamp, err := time.Parse(time.RFC3339Nano, created); err == nil {
		created = stamp.Local().Format("2006-01-02 15:04")
	}
	statusColor := s.Palette.Success
	if status >= 400 {
		statusColor = s.Palette.Danger
	}
	ui.Column().Style(field, s.Gap(4), s.Padding(8), s.Hover(s.Background(s.Palette.SurfaceHover))).OnClick(func() { a.openHistoryRequest(entry) }).Children(func() {
		ui.Row().Style(actionRow).Children(func() {
			ui.Text(method).Style(s.TextColor(s.Palette.Accent))
			ui.Text(name).Style(itemName)
			ui.Text(statusLabel).Style(s.TextColor(statusColor))
		})
		ui.Text(text(request, "url")).Style(field, s.SingleLine(true)).TooltipTruncated()
		ui.Text(created).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
	ui.Divider()
}
