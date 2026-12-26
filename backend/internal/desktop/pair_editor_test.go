package desktop

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestHeaderSuggestions(t *testing.T) {
	c := &composer{draft: newTab().Request, section: "请求头"}
	c.Headers = []pair{{ID: "h", Key: "Accept", Enabled: true}, {ID: "h2", Enabled: true}}
	w := workspace{page: "client", active: c, tabs: []*composer{c}}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1350, 960))
	if size := a.Find("id:http-pairs-请求头").Frame.Size; size.Height < 80 || size.Width > 900 {
		t.Fatalf("unexpected header table size %v", size)
	}
	a.Press("id:http-pair-value-h >> role:combobox")
	a.Press("role:option application/json >> nth=0")
	if c.Headers[0].Value != "application/json" {
		t.Fatal(c.Headers)
	}
	a.Type("id:http-pair-key-h2 >> role:combobox", "Acc")
	a.Press("role:option Accept >> nth=0")
	if c.Headers[1].Key != "Accept" {
		t.Fatal(c.Headers)
	}
	a.Type("id:http-pair-key-h2 >> role:combobox", "X-Custom")
	if c.Headers[1].Key != "X-Custom" {
		t.Fatalf("custom values should stay editable: %#v", c.Headers)
	}
	a.Press("id:http-pair-enabled-h")
	if c.Headers[0].Enabled || c.Headers[0].Value != "application/json" {
		t.Fatal(c.Headers)
	}
	a.Press("id:http-pair-remove-h2")
	if len(c.Headers) != 1 || c.Headers[0].Key != "Accept" {
		t.Fatal(c.Headers)
	}
}

func TestFileTypeTransition(t *testing.T) {
	c := composer{}
	p := pair{ID: "upload", Value: "old"}
	c.changeType(&p, "file")
	if !p.Required || !p.Multiple || p.Value != "" {
		t.Fatal(p)
	}
	c.uploads = map[string][]string{p.ID: {"private.txt"}}
	c.changeType(&p, "number")
	if p.Multiple || p.Required || p.ValueType != "number" || len(c.uploads) != 0 {
		t.Fatal(p)
	}
}
