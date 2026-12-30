package desktop

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const maxUploadSize = 10 << 20

func (a *app) requestFormFields(d *requestDraft, urlEncoded bool) {
	label := "表单字段"
	if urlEncoded {
		label = "URL 编码字段"
	}
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Gap(6))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
			ui.Text(label).Style(s.FontWeight(s.Medium))
			ui.Spacer()
			ui.Button(a.tr("添加")).OnClick(func() {
				d.FormData.Set(append(append([]*requestPair(nil), d.FormData.Peek()...), newRequestPair()))
			})
		})
		columns := []ui.TableColumn{{Title: a.tr("启用"), Width: 76}, {Title: a.tr("键")}}
		if !urlEncoded {
			columns = append(columns, ui.TableColumn{Title: a.tr("字段类型"), Width: 130})
		}
		columns = append(columns, ui.TableColumn{Title: a.tr("值")}, ui.TableColumn{Title: a.tr("操作"), Width: 74, Fixed: true})
		ui.Table(d.FormData, func(item *requestPair) string { return item.ID }, columns, func(item *requestPair, col int) {
			switch {
			case col == 0:
				ui.Checkbox(item.Enabled, "")
			case col == 1:
				ui.TextInput(item.Key).Placeholder(a.tr("键")).Style(tableControl)
			case !urlEncoded && col == 2:
				ui.SelectNamed(item.FieldType, []string{"text", "file"}, a.option).Style(tableControl)
			case col == len(columns)-2:
				if urlEncoded {
					ui.TextInput(item.Value).Placeholder(a.tr("值")).Style(tableControl)
				} else {
					ui.Dynamic(func() {
						if item.FieldType.Get() == "file" {
							ui.Button(func() string {
								if item.FileName.Get() == "" {
									return a.tr("选择文件")
								}
								if item.FileBase64.Get() == "" {
									return a.tr("重新选择") + "：" + item.FileName.Get()
								}
								return item.FileName.Get()
							}).Style(tableControl).TooltipTruncated().OnClick(func() { a.chooseFormFile(item) })
						} else {
							ui.TextInput(item.Value).Placeholder(a.tr("值")).Style(tableControl)
						}
					})
				}
			case col == len(columns)-1:
				ui.Button(a.tr("删除")).OnClick(func() { d.FormData.Set(filterPairs(d.FormData.Peek(), item.ID)) })
			}
		}).RowHeight(editableTableRowHeight).Style(s.Width(s.Fill), tableContentHeight(func() int { return len(d.FormData.Get()) }))
	})
}

func (a *app) requestBinaryBody(d *requestDraft) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.Button(func() string {
				if d.BodyFileName.Get() == "" {
					return a.tr("选择文件")
				}
				if d.BodyBase64.Get() == "" {
					return "重新选择：" + d.BodyFileName.Get()
				}
				return d.BodyFileName.Get()
			}).OnClick(func() { a.chooseRequestBodyFile(d) })
			ui.Button(a.tr("清除")).Disabled(func() bool { return d.BodyBase64.Get() == "" }).OnClick(func() {
				d.BodyFileName.Set("")
				d.BodyBase64.Set("")
			})
		})
		ui.TextInput(d.BodyType).Placeholder(a.tr("Content-Type")).Style(field)
		ui.Text(a.tr("二进制正文最多 10 MB；重新打开标签后需要重新选择文件。")).Style(s.TextColor(s.Palette.TextMuted))
	})
}

func (a *app) chooseFormFile(pair *requestPair)      { a.chooseUpload(nil, pair) }
func (a *app) chooseRequestBodyFile(d *requestDraft) { a.chooseUpload(d, nil) }

func (a *app) chooseUpload(d *requestDraft, pair *requestPair) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: mygo.FocusedWindow(), Title: "选择请求文件"})
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	if len(paths) == 0 {
		return
	}
	path := paths[0]
	info, err := os.Stat(path)
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	if info.Size() > maxUploadSize {
		a.message.Set(a.tr("请求文件不能超过 10 MB"))
		return
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	contentType := mime.TypeByExtension(filepath.Ext(path))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	encoded := base64.StdEncoding.EncodeToString(contents)
	if d != nil {
		d.BodyFileName.Set(filepath.Base(path))
		d.BodyType.Set(contentType)
		d.BodyBase64.Set(encoded)
	} else if pair != nil {
		pair.FileName.Set(filepath.Base(path))
		pair.FileContentType.Set(contentType)
		pair.FileBase64.Set(encoded)
	}
	a.message.Set(a.tr(""))
}

func filterPairs(rows []*requestPair, id string) []*requestPair {
	filtered := make([]*requestPair, 0, len(rows))
	for _, row := range rows {
		if row.ID != id {
			filtered = append(filtered, row)
		}
	}
	return filtered
}

func fileField(pair *requestPair) (string, string, string, error) {
	if strings.TrimSpace(pair.FileName.Peek()) == "" || pair.FileBase64.Peek() == "" {
		return "", "", "", errors.New("请选择表单文件：" + pair.Key.Peek())
	}
	return pair.FileName.Peek(), pair.FileContentType.Peek(), pair.FileBase64.Peek(), nil
}

func (a *app) responseFilePicker() {
	ui.Row().Style(actionRow).Children(func() {
		ui.Button(a.tr("选择文件")).OnClick(func() {
			paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: mygo.FocusedWindow(), Title: a.tr("响应文件")})
			if err != nil {
				a.message.Set(err.Error())
				return
			}
			if len(paths) == 0 {
				return
			}
			info, err := os.Stat(paths[0])
			if err != nil {
				a.message.Set(err.Error())
				return
			}
			if info.Size() > 5<<20 {
				a.message.Set(a.tr("文件大小不能超过 5 MB"))
				return
			}
			data, err := os.ReadFile(paths[0])
			if err != nil {
				a.message.Set(err.Error())
				return
			}
			body, _ := json.Marshal(map[string]string{"name": filepath.Base(paths[0]), "mimeType": defaultString(mime.TypeByExtension(filepath.Ext(paths[0])), "application/octet-stream"), "data": base64.StdEncoding.EncodeToString(data)})
			a.variantBody.Set(string(body))
		})
		ui.Text(func() string {
			var f struct{ Name string }
			_ = json.Unmarshal([]byte(a.variantBody.Get()), &f)
			return defaultString(f.Name, a.tr("最大 5 MB，文件保存在 SQLite 中"))
		}).Style(itemName)
	})
}
