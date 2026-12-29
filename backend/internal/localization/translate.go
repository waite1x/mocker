package localization

import "strings"

type translation struct{ english, traditional string }

var translationSets = []map[string]translation{translationSet1, translationSet2, translationSet3, translationSet4}

func Translate(locale, key string) string {
	if locale == "" || locale == "zh-CN" || strings.HasPrefix(locale, "zh-Hans") {
		return key
	}
	trimmed := strings.TrimSpace(key)
	for _, set := range translationSets {
		if entry, ok := set[trimmed]; ok {
			value := entry.english
			if locale == "zh-TW" || strings.HasPrefix(locale, "zh-Hant") {
				value = entry.traditional
			}
			return strings.Replace(key, trimmed, value, 1)
		}
	}
	return key
}
