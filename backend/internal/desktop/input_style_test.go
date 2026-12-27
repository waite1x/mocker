package desktop

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"testing"
)

func TestDesktopInputMetrics(t *testing.T) {
	var plain, multi, header string
	a := startDesktop(t, func(cx *core.Scope) node {
		return stack(fieldWithID(cx, &plain, "搜索", false, "plain"), fieldWithID(cx, &multi, "说明", true, "multi"), desktopInput{TestID: "password", Masked: true}, suggestionInput(cx, &header, "请求头", "header", func() []string { return []string{"Content-Type"} }, environment{}, nil))
	}, nsgotest.Size(880, 640))
	for _, id := range []string{"plain", "multi", "password", "header >> role:combobox"} {
		selector := "id:" + id
		check := func() {
			input := a.Find(selector).Input
			if input.Style.Font.Size != inputFontSize || input.Style.LineHeight != inputLineHeight || input.CaretColor != input.Style.Color {
				t.Fatalf("%s: size=%v line=%v caret=%x text=%x", id, input.Style.Font.Size, input.Style.LineHeight, input.CaretColor, input.Style.Color)
			}
			if input.Content.Size.Height < input.Style.LineHeight {
				t.Fatalf("%s: text clipped by %v", id, input.Content)
			}
		}
		check()
		a.Type(selector, "Hello中文123")
		check()
	}
	if plain != "Hello中文123" || multi != plain || header != plain {
		t.Fatal(plain, multi, header)
	}
}
