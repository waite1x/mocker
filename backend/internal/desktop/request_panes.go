package desktop

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) requestForm(d *requestDraft) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(8), s.Padding(8, 10))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.Text(a.tr("请求名称"))
			ui.TextInput(d.Name).Style(flexible)
			ui.Button("cURL").Label(a.tr("复制为 cURL")).Tooltip(a.tr("复制为 cURL")).Style(flatButton).OnClick(func() { a.copyCurl(d) })
		})
		ui.Row().Style(actionRow).Children(func() {
			ui.Text(a.tr("请求描述"))
			ui.TextArea(d.Description).Placeholder(a.tr("说明此请求的用途")).Style(flexible, s.Height(38), s.MinHeight(32))
		})
		ui.Row().Style(actionRow, s.Gap(5), s.Wrap(true)).Children(func() {
			methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
			custom := ui.NewSignal(!slices.Contains(methods, d.Method.Peek()))
			ui.Dynamic(func() {
				if custom.Get() {
					ui.TextInput(d.Method).Placeholder(a.tr("自定义方法")).Style(s.Width(80))
				}
				ui.SelectNamed(d.Method, append(methods, "CUSTOM"), func(method string) string {
					if !slices.Contains(methods, method) {
						return a.tr("自定义方法")
					}
					return method
				}).Label(a.tr("方法")).Style(s.MinWidth(92), s.Width(104)).OnChange(func() {
					custom.Set(d.Method.Peek() == "CUSTOM")
					if custom.Peek() {
						d.Method.Set("")
					}
				})
			})
			ui.TextInput(d.URL).OnSubmit(func() { syncQuery(d); a.sendRequest(d) }).Placeholder(a.tr("https://")).OnChange(d.syncPathParams).Style(s.Grow(1), s.MinWidth(60)).OnFocusLeave(func() { syncQuery(d) })
			ui.Dynamic(func() {
				if d.Sending.Get() {
					ui.Button(a.tr("取消")).OnClick(func() { a.cancelRequest(d) })
				} else {
					ui.PrimaryButton(a.tr("发送")).Disabled(func() bool { return strings.TrimSpace(d.URL.Get()) == "" }).OnClick(func() { a.sendRequest(d) })
				}
			})
			ui.Button(a.tr("保存")).OnClick(a.saveRequestToCollection)
		})
		tabs := ui.Tabs(d.Section, a.tr("参数"), a.tr("请求头"), a.tr("授权"), a.tr("请求体"))
		for i := range 4 {
			tabs.Choice(i).Style(s.Padding(6, 7))
		}
		ui.TabPanels(d.Section,
			func() { a.requestPairs(d, false) },
			func() { a.requestPairs(d, true) },
			func() { a.requestAuth(d) },
			func() { a.requestBodyEditor(d) },
		).Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)))
	})
}

func (a *app) requestResponse(d *requestDraft) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(6), s.Padding(8, 10), s.Background(s.Palette.Surface), s.Radius(8))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.Text(func() string {
				if d.ResponseInfo.Get() == "" {
					return a.tr("响应")
				}
				return d.ResponseInfo.Get()
			}).Style(itemName).TooltipTruncated()
			ui.Button(a.tr("复制响应")).OnClick(func() {
				mygo.Clipboard.WriteText(d.ResponseBody.Peek())
				a.message.Set(a.tr("响应正文已复制"))
			})
			ui.Button(func() string {
				if d.ResponseRaw.Get() {
					return a.tr("格式化")
				}
				return a.tr("原文")
			}).OnClick(func() { a.toggleResponseFormat(d) })
			ui.Button("↓").Label(a.tr("保存响应正文")).Style(flatButton).OnClick(func() { a.saveResponseBody(d) })
		})
		ui.Show(func() bool { return d.ResponseInfo.Get() != "" }, func() {
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(12), s.Align(s.Center))).Children(func() {
				ui.Text(func() string {
					return fmt.Sprintf(a.tr("%d B · %d ms"), d.ResponseSize.Get(), d.ResponseDuration.Get())
				}).Style(s.TextColor(s.Palette.TextMuted))
				ui.Text(d.ResponseFinalURL).Style(s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0), s.MaxLines(1))
			})
		})
		ui.Tabs(d.ResponseSection, a.tr("正文"), a.tr("响应头"))
		ui.Dynamic(func() {
			if d.ResponseSection.Get() == 1 {
				a.responseHeaders(d)
				return
			}
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(6))).Children(func() {
				ui.TextArea(d.ResponseDisplay).ReadOnly(true).Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Font("monospace")))
				ui.Dynamic(func() {
					if d.ResponseTruncated.Get() {
						ui.Text(fmt.Sprintf(a.tr("响应正文已截断，完整内容超过可显示上限。请求耗时 %d ms"), d.ResponseDuration.Get())).Style(s.TextColor(s.Palette.TextMuted))
					}
				})
			})
		})
	})
}

func (a *app) responseHeaders(d *requestDraft) {
	ui.ScrollView().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))).Children(func() {
		ui.For(d.ResponseHeaders, func(pair *requestPair) string { return pair.ID }, func(pair *requestPair) {
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Padding(6, 2))).Children(func() {
				ui.Text(pair.Key).Style(s.FontWeight(s.Medium), s.Width(200), s.MinWidth(80))
				ui.Text(pair.Value).Style(s.Grow(1), s.MinWidth(0), s.Font("monospace"))
			})
			ui.Divider()
		})
	})
}

func (a *app) toggleResponseFormat(d *requestDraft) {
	d.ResponseRaw.Set(!d.ResponseRaw.Peek())
	if d.ResponseRaw.Peek() {
		d.ResponseDisplay.Set(d.ResponseBody.Peek())
	} else {
		d.ResponseDisplay.Set(prettyResponse(d.ResponseBody.Peek()))
	}
}

func prettyResponse(body string) string {
	var value any
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.UseNumber()
	if decoder.Decode(&value) != nil {
		return body
	}
	formatted, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return body
	}
	return string(formatted)
}

func (a *app) saveResponseBody(d *requestDraft) {
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Title: "保存响应正文", DefaultPath: "response.txt"})
	if err != nil {
		a.message.Set(a.tr("选择保存位置失败：") + err.Error())
		return
	}
	if path == "" {
		return
	}
	if err := os.WriteFile(path, []byte(d.ResponseBody.Peek()), 0o600); err != nil {
		a.message.Set(a.tr("保存响应正文失败：") + err.Error())
		return
	}
	a.message.Set(a.tr("响应正文已保存"))
}
