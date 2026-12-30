package desktop

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

type savedProjectTabs struct {
	ActiveID string     `json:"activeId"`
	Tabs     []savedTab `json:"tabs"`
}

type savedTab struct {
	PathParams           []map[string]any `json:"pathParams"`
	Description          string           `json:"description"`
	ID                   string           `json:"id"`
	Name                 string           `json:"name"`
	Method               string           `json:"method"`
	URL                  string           `json:"url"`
	Body                 string           `json:"body"`
	BodyMode             string           `json:"bodyMode"`
	BodyFileName         string           `json:"bodyFileName"`
	BodyType             string           `json:"bodyType"`
	FormData             []map[string]any `json:"formData"`
	Section              int              `json:"section"`
	Headers              []map[string]any `json:"headers"`
	Params               []map[string]any `json:"params"`
	AuthType             string           `json:"authType"`
	AuthValue            string           `json:"authValue"`
	AuthPassword         string           `json:"authPassword"`
	APIKeyName           string           `json:"apiKeyName"`
	APIKeyValue          string           `json:"apiKeyValue"`
	APIKeyPlace          string           `json:"apiKeyPlace"`
	CollectionID         string           `json:"collectionId"`
	CollectionSettingsID string           `json:"collectionSettingsId,omitempty"`
	SavedID              string           `json:"savedId"`
	ResponseBody         string           `json:"responseBody"`
	ResponseDisplay      string           `json:"responseDisplay"`
	ResponseRaw          bool             `json:"responseRaw"`
	ResponseInfo         string           `json:"responseInfo"`
	ResponseHeaders      []map[string]any `json:"responseHeaders"`
	ResponseFinalURL     string           `json:"responseFinalUrl"`
	ResponseSize         int64            `json:"responseSize"`
	ResponseDuration     int64            `json:"responseDuration"`
	ResponseTruncated    bool             `json:"responseTruncated"`
	ResponseSection      int              `json:"responseSection"`
}

func (a *app) saveOpenTabsFor(server, projectID string) {
	if a.tabsPath == "" || projectID == "" {
		return
	}
	state := map[string]savedProjectTabs{}
	if raw, err := os.ReadFile(a.tabsPath); err == nil {
		if err := json.Unmarshal(raw, &state); err != nil {
			log.Printf("could not read saved HTTP tabs: %v", err)
			return
		}
	}
	if state == nil {
		state = map[string]savedProjectTabs{}
	}
	tabs := make([]savedTab, 0, len(a.tabs.Peek()))
	for _, draft := range a.tabs.Peek() {
		if draft != nil {
			tabs = append(tabs, saveTab(draft))
		}
	}
	activeID := ""
	if active := a.activeTab.Peek(); active != nil {
		activeID = active.ID
	}
	state[server+"\n"+projectID] = savedProjectTabs{ActiveID: activeID, Tabs: tabs}
	raw, err := json.Marshal(state)
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(a.tabsPath), 0o700); err != nil {
		log.Printf("could not save HTTP tabs: %v", err)
		return
	}
	if err := os.WriteFile(a.tabsPath, raw, 0o600); err != nil {
		log.Printf("could not save HTTP tabs: %v", err)
	}
}

func (a *app) loadOpenTabsFor(server, projectID string) {
	if projectID == "" || a.tabsPath == "" {
		return
	}
	raw, err := os.ReadFile(a.tabsPath)
	if err != nil {
		return
	}
	var state map[string]savedProjectTabs
	if json.Unmarshal(raw, &state) != nil {
		return
	}
	saved, ok := state[server+"\n"+projectID]
	if !ok || len(saved.Tabs) == 0 {
		draft := newRequestDraft(a.tr("新请求"))
		a.tabs.Set([]*requestDraft{draft})
		a.selectRequestTab(draft)
		return
	}
	tabs := make([]*requestDraft, 0, len(saved.Tabs))
	for _, tab := range saved.Tabs {
		tabs = append(tabs, restoreTab(tab))
	}
	active := tabs[0]
	for _, tab := range tabs {
		if tab.ID == saved.ActiveID {
			active = tab
			break
		}
	}
	a.tabs.Set(tabs)
	a.selectRequestTab(active)
}

func (a *app) switchOpenTabs(server, projectID string) {
	if server == a.tabsServer && projectID == a.tabsProject {
		return
	}
	a.logDetailSeq++
	a.logPage.Set(1)
	a.logDetail.Set(map[string]any{})
	if a.tabsProject != "" {
		a.saveOpenTabsFor(a.tabsServer, a.tabsProject)
	}
	a.setMockSelection("")
	a.beginNewEndpoint()
	a.setMockSelection("")
	a.promptOpen.Set(false)
	a.collectionQuery.Set("")
	a.collectionTreeSelection.Set("")
	a.clientDrawer.Set(false)
	a.endpointTreeProject = ""
	a.endpointFilterMethod.Set("all")
	a.endpointFilterStatus.Set("all")
	a.endpointSearch.Set("")
	a.folderName.Set("")
	a.folderEditingID.Set("")
	a.activeEnvironment.Set("")
	a.sendLocation.Set("server")
	a.editingID.Set("")
	a.projectName.Set("")
	a.collectionFolderParent.Set("")
	a.collectionFolderName.Set("")
	a.deleteOpen.Set(false)
	a.endpoints.Set(nil)
	a.folders.Set(nil)
	a.collections.Set(nil)
	a.environments.Set(nil)
	a.variables.Set(nil)
	a.clientHistory.Set(nil)
	a.logs.Set(nil)
	a.settingsCollection.Set("")
	a.editingKind.Set("")
	a.recordName.Set("")
	a.collectionFolderTarget.Set("")
	a.cancelCollectionMove()
	a.cancelCollectionRename()
	draft := newRequestDraft(a.tr("新请求"))
	a.tabs.Set([]*requestDraft{draft})
	a.selectRequestTab(draft)
	a.tabsServer, a.tabsProject = server, projectID
	a.loadOpenTabsFor(server, projectID)
}

func saveTab(d *requestDraft) savedTab {
	return savedTab{
		ID: d.ID, PathParams: serializePairs(d.PathParams.Peek()), Description: d.Description.Peek(), Name: d.Name.Peek(), Method: d.Method.Peek(), URL: d.URL.Peek(), Body: d.Body.Peek(), BodyMode: d.BodyMode.Peek(),
		BodyFileName: d.BodyFileName.Peek(), BodyType: d.BodyType.Peek(),
		FormData: serializePairs(d.FormData.Peek()), Section: d.Section.Peek(), Headers: serializePairs(d.Headers.Peek()), Params: serializePairs(d.Params.Peek()),
		AuthType: d.AuthType.Peek(), AuthValue: d.AuthValue.Peek(), AuthPassword: d.AuthPassword.Peek(), APIKeyName: d.APIKeyName.Peek(),
		APIKeyValue: d.APIKeyValue.Peek(), APIKeyPlace: d.APIKeyPlace.Peek(), CollectionID: d.CollectionID.Peek(), CollectionSettingsID: d.CollectionSettingsID, SavedID: d.SavedID,
		ResponseBody: d.ResponseBody.Peek(), ResponseDisplay: d.ResponseDisplay.Peek(), ResponseRaw: d.ResponseRaw.Peek(), ResponseInfo: d.ResponseInfo.Peek(),
		ResponseHeaders: serializePairs(d.ResponseHeaders.Peek()), ResponseFinalURL: d.ResponseFinalURL.Peek(), ResponseSize: d.ResponseSize.Peek(),
		ResponseDuration: d.ResponseDuration.Peek(), ResponseTruncated: d.ResponseTruncated.Peek(), ResponseSection: d.ResponseSection.Peek(),
	}
}

func restoreTab(tab savedTab) *requestDraft {
	d := newRequestDraft(defaultString(tab.Name, "新请求"))
	d.ID = defaultString(tab.ID, d.ID)
	d.Method.Set(defaultString(tab.Method, "GET"))
	d.Description.Set(tab.Description)
	d.URL.Set(tab.URL)
	d.PathParams.Set(requestPairsFrom(tab.PathParams))
	d.syncPathParams()
	d.Body.Set(tab.Body)
	d.BodyMode.Set(defaultString(tab.BodyMode, "raw"))
	d.BodyFileName.Set(tab.BodyFileName)
	d.BodyType.Set(defaultString(tab.BodyType, "application/octet-stream"))
	d.FormData.Set(requestPairsFrom(tab.FormData))
	d.Section.Set(tab.Section)
	d.Headers.Set(requestPairsFrom(tab.Headers))
	d.Params.Set(requestPairsFrom(tab.Params))
	d.AuthType.Set(defaultString(tab.AuthType, "inherit"))
	d.AuthValue.Set(tab.AuthValue)
	d.AuthPassword.Set(tab.AuthPassword)
	d.APIKeyName.Set(tab.APIKeyName)
	d.APIKeyValue.Set(tab.APIKeyValue)
	d.APIKeyPlace.Set(defaultString(tab.APIKeyPlace, "header"))
	d.CollectionID.Set(tab.CollectionID)
	d.CollectionSettingsID = tab.CollectionSettingsID
	d.SavedID = tab.SavedID
	d.ResponseBody.Set(tab.ResponseBody)
	d.ResponseDisplay.Set(defaultString(tab.ResponseDisplay, prettyResponse(tab.ResponseBody)))
	d.ResponseRaw.Set(tab.ResponseRaw)
	d.ResponseInfo.Set(tab.ResponseInfo)
	d.ResponseHeaders.Set(requestPairsFrom(tab.ResponseHeaders))
	d.ResponseFinalURL.Set(tab.ResponseFinalURL)
	d.ResponseSize.Set(tab.ResponseSize)
	d.ResponseDuration.Set(tab.ResponseDuration)
	d.ResponseTruncated.Set(tab.ResponseTruncated)
	d.ResponseSection.Set(tab.ResponseSection)
	return d
}
