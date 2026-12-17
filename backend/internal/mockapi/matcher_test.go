package mockapi

import "testing"

func TestXMLDocumentValidation(t *testing.T) {
	for _, input := range []string{"text", "<a/><b/>", "<a/>text", "text<a/>", "<unclosed>", "<!-- only -->"} {
		if validXML(input) {
			t.Errorf("accepted invalid XML %q", input)
		}
	}
	if !validXML(`<?xml version="1.0"?><order><item/></order>`) {
		t.Fatal("rejected valid XML")
	}
}

func TestBodySelectors(t *testing.T) {
	const single = `<order><item sku="A">first</item></order>`
	const repeated = `<order><item>first</item><item>second</item></order>`
	for _, test := range []struct {
		format, body, path, value string
		want                      bool
	}{
		{"xml", single, "order.item[0].@_sku", "A", true},
		{"xml", single, "order.item[*].#text", "first", true},
		{"xml", single, "order.item[1].#text", "first", false},
		{"xml", repeated, "order.item[*].#text", "second", true},
		{"xml", repeated, "order.item[0]", "first", true},
		{"xml", single + "extra", "order.item.@_sku", "A", false},
		{"json", `{"item":{"sku":"A"}}`, "$.item[0].sku", "A", false},
		{"json", `{"item":[{"sku":"A"}]}`, "$.item[*].sku", "A", true},
	} {
		variant := VariantInput{BodyFormat: test.format, Body: []MatchCondition{{Key: test.path, Operator: "equals", Value: test.value}}}
		if got := matchesConditions(variant, MatchRequest{BodyText: test.body}); got != test.want {
			t.Errorf("%s on %s: got %t, want %t", test.path, test.body, got, test.want)
		}
	}
}
