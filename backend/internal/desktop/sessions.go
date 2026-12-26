package desktop

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/waite1x/mocker/internal/mockapi"
)

type tabSession struct {
	Active string
	Tabs   []requestTab
}

func (w *workspace) sessionPath() string {
	server := w.server
	if server == w.local {
		server = "local"
	}
	key := sha256.Sum256([]byte(server + "\x00" + w.project))
	return filepath.Join(w.config+".tabs", fmt.Sprintf("%x.json", key))
}

// Keep drafts on this desktop. File handles, upload paths and environment values
// are intentionally not part of a saved tab.
func (w *workspace) persistTabs() error {
	if w.config == "" || w.project == "" {
		return nil
	}
	path := w.sessionPath()
	if len(w.tabs) == 0 || w.active == nil {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	session := tabSession{Active: w.active.id}
	for _, c := range w.tabs {
		session.Tabs = append(session.Tabs, requestTab{ID: c.id, Request: c.draft, Response: c.response, SavedRef: c.ref, SourceHistoryID: c.historyID})
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), "session-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(session)
	if e := file.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func (w *workspace) restoreTabs() error {
	if w.project == "" || w.config == "" {
		return nil
	}
	f, err := os.Open(w.sessionPath())
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	var session tabSession
	if err = json.NewDecoder(f).Decode(&session); err != nil {
		return err
	}
	var preview *composer
	for _, tab := range session.Tabs {
		c := &composer{id: tab.ID, draft: tab.Request, ref: tab.SavedRef, historyID: tab.SourceHistoryID, section: "正文"}
		c.showResponse(tab.Response)
		if c.historyID != "" {
			if preview == nil {
				preview = c
			} else if tab.ID == session.Active {
				preview.historyID = ""
				preview = c
			} else {
				c.historyID = ""
			}
		}
		w.tabs = append(w.tabs, c)
		if w.active == nil || tab.ID == session.Active {
			w.active = c
		}
	}
	return nil
}

func (c *composer) showResponse(r *mockapi.HTTPResponse) {
	c.sendError = ""
	c.response = r
	c.showHeaders = false
}

func (w *workspace) showRequest() {
	if w.page != "client" {
		w.open("client")
		return
	}
	w.detail = nil
	w.redraw()
}

func (w *workspace) openSaved(d draft, collectionID, requestID, historyID string, r *mockapi.HTTPResponse) {
	for i, c := range w.tabs {
		if historyID != "" && c.historyID != "" {
			if c.historyID != historyID {
				w.cancelSend(c)
				c = &composer{id: c.id, historyID: historyID, draft: d, section: "正文", env: c.env, remote: c.remote}
				c.showResponse(r)
				w.tabs[i] = c
			}
			w.active = c
			w.showRequest()
			return
		}
		if requestID != "" && c.ref["collectionId"] == collectionID && c.ref["requestId"] == requestID {
			w.active = c
			w.showRequest()
			return
		}
	}
	w.add(d)
	if requestID != "" {
		w.active.ref = map[string]string{"collectionId": collectionID, "requestId": requestID}
	}
	w.active.historyID = historyID
	w.active.showResponse(r)
	w.showRequest()
}

// Patch only the request fields the editor owns. Retain folder ordering,
// OpenAPI source information and collection settings written by Web.
func saveDraft(raw string, d draft, groupID, requestID string) (string, map[string]string, error) {
	d.Name = strings.TrimSpace(d.Name)
	if d.Name == "" {
		return "", nil, fmt.Errorf("%s", tr("请输入请求名称"))
	}
	var groups []object
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&groups); err != nil {
		return "", nil, err
	}
	if groupID == "" {
		groupID = uuid.NewString()
		groups = append(groups, object{"id": groupID, "name": d.Name, "requests": []any{}})
	}
	for _, group := range groups {
		if str(group, "id") != groupID {
			continue
		}
		items, ok := group["requests"].([]any)
		if !ok && group["requests"] != nil {
			return "", nil, fmt.Errorf("%s", tr("请求集合格式错误"))
		}
		var target object
		count := 0
		for _, item := range items {
			entry, ok := item.(object)
			if !ok {
				continue
			}
			if str(entry, "folderId") == "" {
				count++
			}
			if requestID != "" && str(entry, "id") == requestID {
				target = entry
			}
		}
		if target == nil {
			if requestID != "" {
				return "", nil, fmt.Errorf("%s", tr("原请求已移除，请另存"))
			}
			requestID = uuid.NewString()
			target = object{"id": requestID, "order": count}
			group["requests"] = append(items, target)
		}
		var fields object
		if err := json.Unmarshal([]byte(pretty(d)), &fields); err != nil {
			return "", nil, err
		}
		maps.Copy(target, fields)
		target["savedAt"] = time.Now().UTC().Format(time.RFC3339Nano)
		result, err := json.Marshal(groups)
		return string(result), map[string]string{"collectionId": groupID, "requestId": requestID}, err
	}
	return "", nil, fmt.Errorf("%s", tr("原集合已移除，请另存"))
}

func (w *workspace) storeRequest(c *composer, groupID, requestID string) {
	data, ok := w.data["data"].(object)
	if !ok {
		w.message.Set(tr("请先加载项目数据"))
		return
	}
	raw, ref, err := saveDraft(w.read("collections"), c.draft, groupID, requestID)
	if err != nil {
		w.message.Set(err.Error())
		return
	}
	w.api("PUT", w.base()+"/http-data/collections", object{"value": raw}, func(object) {
		data["collections"] = raw
		c.ref = ref
		c.historyID = ""
		c.section = "正文"
		w.message.Set(tr("请求已保存"))
	})
}
