package desktop

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/waite1x/mocker/internal/application"
)

func TestColorAndLanguage(t *testing.T) {
	for input, want := range map[string]string{"#AbC": "#aabbcc", " 228BE6 ": "#228be6", "##aaaaaa": "", "ab": "", "red": "", "12345678": ""} {
		if got := hexColor(input); got != want {
			t.Errorf("%q got %q", input, got)
		}
	}
	for tag, want := range map[string]string{"zh-HK": "zh-TW", "zh_Hant": "zh-TW", "zh-CN": "zh-CN", "en-US": "en", "fr": "zh-CN"} {
		if got := hostLanguage(tag); got != want {
			t.Errorf("%q got %q", tag, got)
		}
	}
	if appTheme("#ffffff").Dark.AccentText != core.RGB(0) || appTheme("#000000").Light.AccentText != core.RGB(0xffffff) {
		t.Error("bad text contrast")
	}
}

func TestNativePreferences(t *testing.T) {
	previous := language.Load()
	defer language.Store(previous)
	dir := t.TempDir()
	t.Setenv("DATABASE_PATH", filepath.Join(dir, "prefs.sqlite"))
	t.Setenv("REQMOCKER_HOST", "127.0.0.1")
	t.Setenv("PORT", "0")
	t.Setenv("WEB_SUB_PATH", "/demo")
	server, err := application.Start(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	address := "http://127.0.0.1:" + server.Config.Port + "/demo"
	request := func(method, path string, body object) object {
		result, e := call(t.Context(), address, method, path, body)
		if e != nil {
			t.Fatal(e)
		}
		return result
	}
	group := request("POST", "/projects", object{"name": "保存"})["data"].(object)
	request("PUT", "/settings/http-active-project", object{"value": group["id"]})
	launch := func() (*workspace, *nsgotest.App) {
		w := &workspace{page: "projects", config: filepath.Join(dir, "desktop-server"), local: address, hostLocale: "zh-CN"}
		a := startDesktop(t, func(cx *core.Scope) node {
			w.cx = cx
			w.tick = core.NewSignal(cx, 0)
			w.message = core.NewSignal(cx, "")
			w.applyPreferences(nil)
			w.connect(address)
			return w.shell(cx)
		}, nsgotest.Size(1280, 960))
		a.WaitUntil(3*time.Second, func() bool { return w.server == address })
		if w.project != str(group, "id") {
			t.Fatal(w.project)
		}
		return w, a
	}
	w, a := launch()
	a.Press("id:nav-settings")
	a.WaitUntil(2*time.Second, func() bool { return w.page == "preferences" })
	a.WaitUntil(2*time.Second, func() bool { return w.message.GetUntracked() == "" })
	a.Find("id:sidebar-server >> text:本机服务")
	a.Press("id:locale-select")
	a.Press("id:locale-en")
	a.WaitUntil(2*time.Second, func() bool { return w.prefs.locale == "en" })
	a.Find("text:Accent color")
	a.Find("text:Theme")
	a.Press("id:theme-select")
	a.Press("id:theme-dark")
	a.WaitUntil(2*time.Second, func() bool { return w.prefs.mode == "dark" })
	if a.Exists("id:accent-color-picker") {
		t.Fatal("inline color picker")
	}
	a.Press("id:accent-select")
	a.Find("id:accent-color-picker")
	a.Press("id:accent-12b886")
	a.Press("id:accent-cancel")
	if w.prefs.accent != defaultAccent {
		t.Fatal(w.prefs.accent)
	}
	a.Press("id:accent-preview")
	a.Press("id:accent-12b886")
	a.Press("id:accent-apply")
	a.Find("text:#12b886")
	a.WaitUntil(time.Second, func() bool { return !a.Exists("id:accent-color-picker") })
	if got, _ := os.ReadFile(w.config + ".accent"); string(got) != "#12b886" {
		t.Fatal(string(got))
	}
	data := request("GET", "/settings", nil)["data"].(object)
	if data["theme"] != "dark" || data["locale"] != "en" || data["active-project"] != group["id"] {
		t.Fatal(data)
	}
	again, b := launch()
	if again.prefs != w.prefs {
		t.Fatal(again.prefs, w.prefs)
	}
	b.Find("id:mock-tree")
	again.open("preferences")
	b.WaitUntil(2*time.Second, func() bool { return again.page == "preferences" })
	b.WaitUntil(2*time.Second, func() bool { return again.message.GetUntracked() == "" })
	b.Press("id:locale-select")
	b.Press("id:locale-zh-TW")
	b.WaitUntil(2*time.Second, func() bool { return again.prefs.locale == "zh-TW" })
	b.Find("text:主題色")
}
