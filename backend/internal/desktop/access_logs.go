package desktop

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) historyView() {
	ui.Column().Style(content).Children(func() {
		heading(a.tr("请求记录"), func() {
			ui.Button(a.tr("刷新")).OnClick(a.refreshLogs)
			ui.Button(a.tr("清空记录")).Style(s.TextColor(s.Palette.Danger)).Disabled(func() bool { return a.logTotal.Get() == 0 }).OnClick(func() {
				a.deleteID.Set("")
				a.deleteName.Set("当前项目的全部访问日志")
				a.deleteKind.Set("访问日志")
				a.deleteOpen.Set(true)
			})
		})
		ui.Column().Style(panel, s.Grow(1), s.MinHeight(0)).Children(func() {
			filter := func() { a.changeLogPage(1) }
			ui.Row().Style(actionRow).Children(func() {
				ui.SearchField(a.logSearch).Placeholder(a.tr("搜索请求路径或匹配规则")).Style(flexible).OnChange(filter)
				ui.SelectNamed(a.logMethod, []string{"", "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}, func(value string) string {
					if value == "" {
						return a.tr("全部方法")
					}
					return value
				}).Style(s.MinWidth(116), s.Width(124)).OnChange(filter)
				ui.SelectNamed(a.logStatus, []string{"", "success", "error"}, func(value string) string {
					switch value {
					case "success":
						return a.tr("成功（< 400）")
					case "error":
						return a.tr("错误（≥ 400）")
					default:
						return a.tr("全部状态")
					}
				}).Style(s.MinWidth(116), s.Width(124)).OnChange(filter)
			})
			ui.DynamicOn(func() bool { return len(a.logs.Get()) > 0 }, func(hasRows bool) {
				if !hasRows {
					emptyHint(a.tr("没有请求记录"))
					ui.Spacer()
					return
				}
				ui.Table(a.logs, func(row map[string]any) string { return text(row, "id") }, []ui.TableColumn{
					{Title: a.tr("方法"), Width: 72, MinWidth: 68, MaxWidth: 92},
					{Title: a.tr("请求路径"), Width: 300, MinWidth: 200, MaxWidth: 420},
					{Title: a.tr("匹配规则"), Width: 190, MinWidth: 120, MaxWidth: 280},
					{Title: a.tr("状态"), Width: 72, MinWidth: 60, MaxWidth: 90},
					{Title: a.tr("耗时"), Width: 84, MinWidth: 70, MaxWidth: 110},
					{Title: a.tr("请求时间"), Width: 190, MinWidth: 160, MaxWidth: 240},
					{Width: 48, Fixed: true},
				}, func(row map[string]any, col int) {
					open := func() { a.loadLogDetail(text(row, "id")) }
					switch col {
					case 0:
						ui.Text(text(row, "method")).Style(s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent)).OnClick(open)
					case 1:
						ui.Text(text(row, "path")).Style(s.SingleLine(true)).TooltipTruncated().OnClick(open)
					case 2:
						name := text(row, "matchedRuleName")
						if name == "" {
							name = a.tr("未匹配")
						}
						ui.Text(name).Style(s.SingleLine(true)).TooltipTruncated().OnClick(open)
					case 3:
						ui.Text(text(row, "status")).OnClick(open)
					case 4:
						ui.Text(fmt.Sprintf(a.tr("%d ms"), intValue(row["durationMs"]))).OnClick(open)
					case 6:
						ui.Button("⧉").Style(flatButton).Label(a.tr("复制请求路径")).OnClick(func() { ui.Current().WriteClipboard(text(row, "path")); a.message.Set(a.tr("请求路径已复制")) })
					case 5:
						ui.Text(text(row, "createdAt")).Style(s.SingleLine(true)).TooltipTruncated().OnClick(open)
					}
				}).Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)))
			})

			ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
				ui.Text(func() string { return fmt.Sprintf(a.tr("共 %d 条记录"), a.logTotal.Get()) })
				ui.Spacer()
				ui.Button(a.tr("上一页")).Disabled(func() bool { return a.logPage.Get() <= 1 }).OnClick(func() { a.changeLogPage(a.logPage.Peek() - 1) })
				ui.Text(func() string { return fmt.Sprintf("%d / %d", a.logPage.Get(), max(1, (a.logTotal.Get()+24)/25)) })
				ui.Button(a.tr("下一页")).Disabled(func() bool { return a.logPage.Get()*25 >= a.logTotal.Get() }).OnClick(func() { a.changeLogPage(a.logPage.Peek() + 1) })
			})
		})
		ui.Show(func() bool { return text(a.logDetail.Get(), "id") != "" }, func() {
			ui.Divider()
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(10), s.Align(s.Center))).Children(func() {
				ui.Text(a.tr("访问详情")).Style(s.FontWeight(s.Bold))
				ui.Text(func() string { return text(a.logDetail.Get(), "method") + " " + text(a.logDetail.Get(), "path") }).Style(s.Font("monospace"), flexible, s.SingleLine(true))
				ui.Text(func() string {
					return fmt.Sprintf(a.tr("%s · %d ms"), text(a.logDetail.Get(), "status"), intValue(a.logDetail.Get()["durationMs"]))
				})
				ui.Button(a.tr("关闭")).OnClick(func() { a.logDetailSeq++; a.logDetail.Set(map[string]any{}) })
			})
			ui.Tabs(a.logDetailTab, a.tr("请求"), a.tr("响应"), a.tr("匹配条件"))
			ui.TabPanels(a.logDetailTab, func() { a.renderLogMessage("请求") }, func() { a.renderLogMessage("响应") }, a.renderLogMatch).Style(s.Of(s.Width(s.Fill), s.Height(190), s.MinHeight(160)))
		})
	})
}

func (a *app) changeLogPage(page int) {
	a.logPage.Set(max(1, page))
	a.logDetailSeq++
	a.logDetail.Set(map[string]any{})
	a.refreshLogs()
}

func (a *app) refreshLogs() {
	a.logSequence++
	seq := a.logSequence
	projectID := a.selected.Get()
	if projectID == "" {
		a.logs.Set(nil)
		a.logTotal.Set(0)
		return
	}
	query := url.Values{"page": {fmt.Sprint(a.logPage.Peek())}, "limit": {"25"}, "search": {a.logSearch.Peek()}, "method": {a.logMethod.Peek()}, "status": {a.logStatus.Peek()}}
	path := "/projects/" + url.PathEscape(projectID) + "/requests?" + query.Encode()
	a.async(http.MethodGet, path, nil, func(result map[string]any, err error) {
		if seq != a.logSequence || a.selected.Peek() != projectID {
			return
		}
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		a.logs.Set(objects(result["logs"]))
		a.logTotal.Set(intValue(result["total"]))
		a.message.Set(a.tr(""))
	})
}

func (a *app) loadLogDetail(id string) {
	a.logDetailSeq++
	seq := a.logDetailSeq
	projectID := a.selected.Get()
	path := "/projects/" + url.PathEscape(projectID) + "/requests/" + url.PathEscape(id)
	a.async(http.MethodGet, path, nil, func(result map[string]any, err error) {
		if a.selected.Peek() != projectID {
			return
		}
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		if seq != a.logDetailSeq {
			return
		}
		a.logDetail.Set(result)
		a.logDetailTab.Set(0)
	})
}

func (a *app) renderLogMessage(side string) {
	ui.Dynamic(func() {
		log := a.logDetail.Get()
		details, _ := log["details"].(map[string]any)
		headers, bodyKey := "requestHeaders", "requestBody"
		if side == "响应" {
			headers, bodyKey = "responseHeaders", "responseBody"
		}
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(6))).Children(func() {
			ui.Text(side + "头").Style(s.FontWeight(s.Medium))
			ui.Text(prettyLogValue(details[headers])).Style(s.Of(s.Font("monospace"), s.Padding(4, 0)))
			ui.Text(side + "正文").Style(s.FontWeight(s.Medium))
			ui.ScrollView().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))).Children(func() {
				body := text(details, bodyKey)
				if body == "" && text(details, bodyKey+"Base64") != "" {
					body = "此正文按二进制保存。"
				}
				ui.Text(body).Style(s.Font("monospace"))
			})
		})
	})
}

func (a *app) renderLogMatch() {
	ui.Dynamic(func() {
		log := a.logDetail.Get()
		details, _ := log["details"].(map[string]any)
		ui.ScrollView().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
				ui.Text(a.tr("匹配响应：") + text(log, "matchedRuleName")).Style(s.FontWeight(s.Medium))
				ui.Text(a.tr("接口 ID：") + text(details, "matchedEndpointId"))
				ui.Text(a.tr("响应类型：") + text(details, "responseType"))
				ui.Text(a.tr("匹配条件")).Style(s.FontWeight(s.Medium))
				endpointID, variantID := text(details, "matchedEndpointId"), text(log, "matchedRuleId")
				if endpointID != "" && variantID != "" {
					ui.Button(a.tr("打开匹配响应")).OnClick(func() {
						a.treeMoveType.Set("")
						a.endpointSearch.Set("")
						a.endpointFilterMethod.Set("all")
						a.endpointFilterStatus.Set("all")
						a.selectVariantNode(endpointID, variantID)
						a.page.Set("mocks")
					})
				}
				ui.Text(prettyLogValue(details["matchConditions"])).Style(s.Font("monospace"))
			})
		})
	})
}

func (a *app) clearHistory() {
	projectID := a.selected.Get()
	if projectID == "" {
		return
	}
	path := "/projects/" + url.PathEscape(projectID) + "/requests"
	a.async(http.MethodDelete, path, nil, func(_ map[string]any, err error) {
		if a.selected.Peek() != projectID {
			return
		}
		a.message.Set(errText(err, a.tr("访问日志已清空")))
		if err == nil {
			a.logs.Set(nil)
			a.logTotal.Set(0)
			a.logDetailSeq++
			a.logDetail.Set(map[string]any{})
		}
	})
}

func prettyLogValue(value any) string {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return ""
	}
	return string(data)
}
