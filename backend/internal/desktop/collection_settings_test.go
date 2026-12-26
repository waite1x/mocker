package desktop

import (
	"net/url"
	"testing"
)

func TestCollectionHeaderPriority(t *testing.T) {
	env := environment{Variables: []pair{{Key: "token", Value: "value", Enabled: true}}}
	d := newTab().Request
	d.URL = "https://example.org"
	d.defaults = &collectionSettings{
		Auth:    collectionAuth{Type: "bearer", AuthValue: "{{token}}"},
		Headers: []pair{{Key: "X-Test", Value: "default", Enabled: true}, {Key: "Authorization", Value: "default", Enabled: true}},
	}
	req, err := d.prepare(env, nil)
	if err != nil || req.Headers["Authorization"] != "Bearer value" {
		t.Fatal(req, err)
	}
	d.Headers = []pair{{Key: "x-test", Value: "override", Enabled: true}, {Key: "authorization", Value: "custom", Enabled: true}}
	req, err = d.prepare(env, nil)
	if err != nil || req.Headers["Authorization"] != "custom" || req.Headers["X-Test"] != "override" {
		t.Fatal(req, err)
	}
	d.Auth = "bearer"
	d.AuthValue = "direct"
	req, err = d.prepare(env, nil)
	if err != nil || req.Headers["Authorization"] != "Bearer direct" {
		t.Fatal(req, err)
	}
}

func TestInheritedQueryKey(t *testing.T) {
	d := newTab().Request
	d.URL = "https://example.org?key=local"
	d.defaults = &collectionSettings{Auth: collectionAuth{Type: "api-key", APIKeyLocation: "query", APIKeyName: "key", APIKeyValue: "default"}}
	for _, value := range []string{"local", "explicit", "default"} {
		req, err := d.prepare(environment{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		u, err := url.Parse(req.URL)
		if err != nil || len(u.Query()["key"]) != 1 || u.Query().Get("key") != value {
			t.Fatal(req.URL, err)
		}
		d.URL = "https://example.org"
		d.Params = []pair{{Key: "key", Value: "explicit", Enabled: value == "local"}}
	}
}

func TestEnvironmentRoundTrip(t *testing.T) {
	e, err := importEnv(`{"name":"Development","values":[{"key":"url","value":"https://example.org"},{"key":"user","enabled":false}]}`)
	if err != nil || e.SendLocation != "server" || !e.Variables[0].Enabled || e.Variables[1].Enabled {
		t.Fatal(err, e)
	}
	again, err := importEnv(exportEnv(e))
	if err != nil || again.ID == e.ID || again.Variables[0].Value != e.Variables[0].Value || again.Variables[1].Enabled {
		t.Fatal(err, again)
	}
	w := workspace{tabs: []*composer{{}, {}}, data: object{"data": object{"environments": pretty([]environment{e, again}), "active-environment": pretty(again.ID)}}}
	w.syncEnvironment()
	for _, tab := range w.tabs {
		if tab.env.ID != again.ID || !tab.remote {
			t.Fatal("active environment not applied")
		}
	}
}
