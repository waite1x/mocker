package desktop

import (
	"strings"

	"github.com/egoist/mygo"
	"github.com/waite1x/mocker/internal/localization"
)

func (a *app) tr(key string) string {
	locale := a.locale.Peek()
	if locale == "" {
		locale = mygo.App.Locale()
	}
	return localization.Translate(locale, key)
}

func (a *app) option(value string) string {
	labels := map[string]string{
		"all": "全部", "inherit": "继承集合", "none": "无", "bearer": "Bearer 令牌", "basic": "Basic 认证", "api-key": "API 密钥",
		"header": "请求头", "query": "查询参数", "raw": "原始正文", "form-data": "表单数据", "urlencoded": "URL 编码表单", "binary": "二进制文件",
		"hour": "最近一小时", "today": "今天", "week": "最近七天", "month": "最近三十天",
		"file": "文件", "text": "文本", "empty": "空正文",
	}
	if label, ok := labels[value]; ok {
		return a.tr(label)
	}
	return a.tr(strings.ReplaceAll(value, "-", " "))
}
