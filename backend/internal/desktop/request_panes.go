package desktop

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) requestForm(d *requestDraft) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(10), s.Padding(8, 10))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.TextInput(d.Name).Placeholder(a.tr("请求名称")).Style(s.Width(180))
			ui.SelectNamed(d.CollectionID, func() []string {
				ids := make([]string, 0, len(a.collections.Get()))
				for _, item := range a.collections.Get() {
					ids = append(ids, item.ID)
				}
				return ids
			}, func(id string) string {
				for _, item := range a.collections.Get() {
					if item.ID == id {
						return item.Name
					}
				}
				return a.tr("选择集合")
			}).Label(a.tr("集合")).Style(s.Width(180))
			ui.Spacer()
			ui.Button(a.tr("关闭")).Label(a.tr("关闭请求标签")).OnClick(func() { a.closeRequestTab(d) })
		})
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.Select(d.Method, []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}).Label(a.tr("方法")).Style(s.Width(132))
			ui.TextInput(d.URL).Placeholder(a.tr("https://")).Style(s.Grow(1), s.MinWidth(100))
			ui.Dynamic(func() {
				if d.Sending.Get() {
					ui.Button(a.tr("取消")).OnClick(func() { a.cancelRequest(d) })
				} else {
					ui.PrimaryButton(a.tr("发送")).OnClick(func() { a.sendRequest(d) })
				}
			})
		})
		ui.Tabs(d.Section, a.tr("参数"), a.tr("请求头"), a.tr("授权"), a.tr("正文"))
		ui.TabPanels(d.Section,
			func() { a.requestPairs(d, false) },
			func() { a.requestPairs(d, true) },
			func() { a.requestAuth(d) },
			func() { a.requestBodyEditor(d) },
		).Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)))
	})
}

func (a *app) requestResponse(d *requestDraft) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(8), s.Padding(8, 10))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.Text(d.ResponseInfo).Style(s.FontWeight(s.Medium), s.Grow(1), s.MinWidth(0))
			ui.Button(a.tr("复制")).OnClick(func() {
				mygo.Clipboard.WriteText(d.ResponseBody.Peek())
				a.message.Set(a.tr("响应正文已复制"))
			})
			ui.Button(a.tr("保存")).OnClick(func() { a.saveResponseBody(d) })
		})
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(12), s.Align(s.Center))).Children(func() {
			ui.Text(func() string {
				if d.ResponseInfo.Get() == "" {
					return a.tr("")
				}
				return fmt.Sprintf(a.tr("%d B · %d ms"), d.ResponseSize.Get(), d.ResponseDuration.Get())
			}).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(d.ResponseFinalURL).Style(s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0), s.MaxLines(1))
		})
		ui.Tabs(d.ResponseSection, a.tr("正文"), a.tr("响应头"))
		ui.Dynamic(func() {
			if d.ResponseSection.Get() == 1 {
				a.responseHeaders(d)
				return
			}
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(6))).Children(func() {
				ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center))).Children(func() {
					ui.Text(func() string {
						if d.ResponseRaw.Get() {
							return a.tr("原文")
						}
						return a.tr("格式化")
					}).Style(s.TextColor(s.Palette.TextMuted))
					ui.Spacer()
					ui.Button(a.tr("切换显示")).OnClick(func() { a.toggleResponseFormat(d) })
				})
				ui.TextArea(d.ResponseDisplay).Disabled(true).Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(120), s.Font("monospace")))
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
