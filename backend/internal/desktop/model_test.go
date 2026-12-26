package desktop

import (
	"strings"
	"testing"
)

func TestSplitQuery(t *testing.T) {
	existing := []pair{{ID: "original", Key: "q", Value: "a b", Description: "keep"}, {Key: "extra"}}
	base, fields, err := splitQuery("{{host}}/path?q=a+b&q=a%20b#part?x", existing)
	if err != nil || base != "{{host}}/path#part?x" || len(fields) != 3 || fields[0].Description != "keep" || fields[0].Enabled || fields[1].ID == "original" || !fields[1].Enabled || fields[2].Key != "extra" {
		t.Fatalf("split %q %+v %v", base, fields, err)
	}
}

func TestSplitQueryUsesForgivingURLSearchParamsDecoding(t *testing.T) {
	base, fields, err := splitQuery("https://example.org/search?bad=%ZZ&space=a+b&bare=%", nil)
	if err != nil {
		t.Fatal(err)
	}
	if base != "https://example.org/search" || len(fields) != 3 {
		t.Fatalf("unexpected split: %q %+v", base, fields)
	}
	want := []pair{
		{Key: "bad", Value: "%ZZ", Enabled: true},
		{Key: "space", Value: "a b", Enabled: true},
		{Key: "bare", Value: "%", Enabled: true},
	}
	for i := range want {
		if fields[i].Key != want[i].Key || fields[i].Value != want[i].Value || fields[i].Enabled != want[i].Enabled {
			t.Errorf("field %d = %+v, want key=%q value=%q enabled=true", i, fields[i], want[i].Key, want[i].Value)
		}
	}
}

func TestPreparePathParameters(t *testing.T) {
	d := draft{
		URL: "https://example.com/users/{id}/posts/{postId}",
		PathParams: []pair{
			{Enabled: true, Key: "id", Value: "{{userId}}"},
			{Enabled: true, Key: "postId", Value: "a/b"},
		},
	}
	env := environment{Variables: []pair{{Enabled: true, Key: "userId", Value: "user 1"}}}
	input, err := d.prepare(env, nil)
	if err != nil {
		t.Fatal(err)
	}
	if input.URL != "https://example.com/users/user%201/posts/a%2Fb" {
		t.Fatalf("unexpected URL %q", input.URL)
	}
	d.PathParams = []pair{{Enabled: true, Key: "id", Value: "a b/!*'()~"}}
	d.URL = "https://example.com/users/{id}"
	input, err = d.prepare(env, nil)
	if err != nil || input.URL != "https://example.com/users/a%20b%2F!*'()~" {
		t.Fatalf("path parameter encoding = %q, %v", input.URL, err)
	}
}

func TestPrepareSplitsQueryIntroducedByEnvironmentVariable(t *testing.T) {
	d := newTab().Request
	d.URL = "{{target}}"
	env := environment{Variables: []pair{{Enabled: true, Key: "target", Value: "https://example.org/search?fixed=one+two"}}}
	input, err := d.prepare(env, nil)
	if err != nil {
		t.Fatal(err)
	}
	if input.URL != "https://example.org/search?fixed=one+two" {
		t.Fatalf("expanded URL query = %q", input.URL)
	}
}

func TestRequestAPIKeyQueryReplacesExistingValues(t *testing.T) {
	d := newTab().Request
	d.URL = "https://example.org/search?keep=one&key=local&key=older"
	d.Params = []pair{{Enabled: true, Key: "key", Value: "explicit"}, {Enabled: true, Key: "tag", Value: "a"}}
	d.Auth = "api-key"
	d.APIKeyLocation = "query"
	d.APIKeyName = "key"
	d.APIKeyValue = "token value"

	input, err := d.prepare(environment{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if input.URL != "https://example.org/search?keep=one&key=token+value&tag=a" {
		t.Fatalf("API key query should replace same-name URL and parameter values: %q", input.URL)
	}
}

func TestRequestAPIKeyQueryReplacesMalformedEscapedKey(t *testing.T) {
	d := newTab().Request
	d.URL = "https://example.org/search?%ZZ=local&keep=one"
	d.Auth = "api-key"
	d.APIKeyLocation = "query"
	d.APIKeyName = "%ZZ"
	d.APIKeyValue = "token"
	input, err := d.prepare(environment{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if input.URL != "https://example.org/search?%25ZZ=token&keep=one" {
		t.Fatalf("API key should replace the URLSearchParams-decoded key: %q", input.URL)
	}
}

func TestURLSearchParamsEncodingOrderForQueryAndForm(t *testing.T) {
	fields := []pair{
		{Enabled: true, Key: "z", Value: "first"},
		{Enabled: true, Key: "a", Value: "second"},
		{Enabled: true, Key: "z", Value: "three~* "},
	}
	want := "z=first&a=second&z=three%7E*+"
	query := newTab().Request
	query.URL = "https://example.org"
	query.Params = fields
	preparedQuery, err := query.prepare(environment{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimPrefix(preparedQuery.URL, "https://example.org?"); got != want {
		t.Fatalf("query serialization = %q, want %q", got, want)
	}
	form := newTab().Request
	form.URL = "https://example.org"
	form.BodyMode = "form-urlencoded"
	form.FormParams = fields
	preparedForm, err := form.prepare(environment{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if preparedForm.Body != want {
		t.Fatalf("form serialization = %q, want %q", preparedForm.Body, want)
	}
}

func TestEmptyAPIKeyNameIsSkipped(t *testing.T) {
	for _, location := range []string{"header", "query"} {
		d := newTab().Request
		d.URL = "https://example.org/search?keep=one"
		d.Auth = "api-key"
		d.APIKeyLocation = location
		d.APIKeyValue = "token"
		input, err := d.prepare(environment{}, nil)
		if err != nil || input.URL != d.URL || len(input.Headers) != 0 {
			t.Fatalf("empty API key name should be ignored for %s: %#v %v", location, input, err)
		}
	}
}

func TestJSONContentTypeMatchesWebBodyPresenceRule(t *testing.T) {
	d := newTab().Request
	d.URL = "https://example.org"
	d.BodyMode = "json"
	input, err := d.prepare(environment{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := input.Headers["Content-Type"]; ok {
		t.Fatalf("empty JSON body got automatic Content-Type: %#v", input.Headers)
	}
	d.Body = "{{empty}}"
	env := environment{Variables: []pair{{Enabled: true, Key: "empty", Value: ""}}}
	input, err = d.prepare(env, nil)
	if err != nil {
		t.Fatal(err)
	}
	if input.Headers["Content-Type"] != "application/json" {
		t.Fatalf("nonempty JSON template lost Content-Type after expansion: %#v", input.Headers)
	}
	d.Body = ""
	d.Headers = []pair{{Enabled: true, Key: "Content-Type", Value: "application/problem+json"}}
	input, err = d.prepare(environment{}, nil)
	if err != nil || input.Headers["Content-Type"] != "application/problem+json" {
		t.Fatalf("explicit Content-Type was changed: %#v, %v", input.Headers, err)
	}
}

func TestPrepareUppercasesHTTPMethodLikeWebClient(t *testing.T) {
	d := newTab().Request
	d.Method = "patch"
	d.URL = "https://example.org"
	input, err := d.prepare(environment{}, nil)
	if err != nil || input.Method != "PATCH" {
		t.Fatalf("prepared method = %q, %v", input.Method, err)
	}
}

func TestTypedFormValues(t *testing.T) {
	for _, tc := range []struct {
		kind, value string
		valid       bool
	}{
		{"integer", "+32", true}, {"integer", "1.5", false},
		{"number", "-.4e+3", true}, {"number", "1e9999", false},
		{"number", "NaN", false}, {"number", "0x1p5", false},
		{"boolean", "false", true}, {"boolean", "TRUE", false},
		{"integer", "", false},
	} {
		field := pair{Enabled: true, Key: "test", ValueType: tc.kind, Value: "{{input}}", Required: true}
		env := environment{Variables: []pair{{Enabled: true, Key: "input", Value: tc.value}}}
		for _, mode := range []string{"form-data", "form-urlencoded"} {
			d := draft{BodyMode: mode, FormParams: []pair{field}}
			if _, err := d.prepare(env, nil); (err == nil) != tc.valid {
				t.Errorf("%s %s %q: %v", mode, tc.kind, tc.value, err)
			}
		}
	}
}

func TestOptionalFormFile(t *testing.T) {
	d := draft{BodyMode: "form-data", FormParams: []pair{{Enabled: true, Key: "upload", FieldType: "file"}}}
	if input, err := d.prepare(environment{}, nil); err != nil || len(input.FormData) != 0 {
		t.Fatalf("optional upload: %+v %v", input, err)
	}
	d.FormParams[0].Required = true
	if _, err := d.prepare(environment{}, nil); err == nil {
		t.Fatal("missing required file accepted")
	}
	d.BodyMode = "form-urlencoded"
	if input, err := d.prepare(environment{}, nil); err != nil || input.Body != "" {
		t.Fatalf("unexpected upload field: %+v %v", input, err)
	}
}
