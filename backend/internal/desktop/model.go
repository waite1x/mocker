package desktop

import (
	"context"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
)

type project struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type namedItem struct {
	ID   string
	Name string
	Raw  map[string]any
}

type requestPair struct {
	ID              string
	Key             *ui.Signal[string]
	Value           *ui.Signal[string]
	Enabled         *ui.Signal[bool]
	FieldType       *ui.Signal[string]
	FileName        *ui.Signal[string]
	FileContentType *ui.Signal[string]
	FileBase64      *ui.Signal[string]
}

type requestDraft struct {
	PathParams           *ui.Signal[[]*requestPair]
	Description          *ui.Signal[string]
	ID                   string
	Name                 *ui.Signal[string]
	Method               *ui.Signal[string]
	URL                  *ui.Signal[string]
	Body                 *ui.Signal[string]
	BodyMode             *ui.Signal[string]
	BodyFileName         *ui.Signal[string]
	BodyType             *ui.Signal[string]
	BodyBase64           *ui.Signal[string]
	FormData             *ui.Signal[[]*requestPair]
	Section              *ui.Signal[int]
	Headers              *ui.Signal[[]*requestPair]
	Params               *ui.Signal[[]*requestPair]
	AuthType             *ui.Signal[string]
	AuthValue            *ui.Signal[string]
	AuthPassword         *ui.Signal[string]
	APIKeyName           *ui.Signal[string]
	APIKeyValue          *ui.Signal[string]
	APIKeyPlace          *ui.Signal[string]
	CollectionID         *ui.Signal[string]
	CollectionSettingsID string
	SavedID              string
	ResponseBody         *ui.Signal[string]
	ResponseDisplay      *ui.Signal[string]
	ResponseRaw          *ui.Signal[bool]
	ResponseInfo         *ui.Signal[string]
	ResponseHeaders      *ui.Signal[[]*requestPair]
	ResponseFinalURL     *ui.Signal[string]
	ResponseSize         *ui.Signal[int64]
	ResponseDuration     *ui.Signal[int64]
	ResponseTruncated    *ui.Signal[bool]
	ResponseSection      *ui.Signal[int]
	Sending              *ui.Signal[bool]
	SplitSize            *ui.Signal[float32]
	SendSeq              uint64
}

type matchDraft struct {
	ID       string
	Key      *ui.Signal[string]
	Operator *ui.Signal[string]
	Value    *ui.Signal[string]
}

type serverEntry struct {
	ID      string
	Name    *ui.Signal[string]
	Address *ui.Signal[string]
	Builtin bool
}

type app struct {
	window                   *mygo.Window
	tray                     *mygo.Tray
	stackMock                *ui.Signal[bool]
	collapseLibrary          *ui.Signal[bool]
	logDetailSeq             uint64
	editor                   *editorSave
	mockPrefix               *ui.Signal[string]
	promptOpen               *ui.Signal[bool]
	promptTitle, promptLabel string
	promptValue              *ui.Signal[string]
	promptSubmit             func()
	clientSidebar            *ui.Signal[float32]
	collectionQuery          *ui.Signal[string]
	collectionTreeSelection  *ui.Signal[string]
	clientDrawer             *ui.Signal[bool]
	logSequence              uint64

	server                     string
	serverCurrent              *ui.Signal[string]
	page                       *ui.Signal[string]
	selected                   *ui.Signal[string]
	projects                   *ui.Signal[[]project]
	message                    *ui.Signal[string]
	projectName                *ui.Signal[string]
	editingID                  *ui.Signal[string]
	deleteOpen                 *ui.Signal[bool]
	deleteID                   *ui.Signal[string]
	deleteName                 *ui.Signal[string]
	deleteKind                 *ui.Signal[string]
	recordName                 *ui.Signal[string]
	editingKind                *ui.Signal[string]
	recordID                   *ui.Signal[string]
	activeEnvironment          *ui.Signal[string]
	sendLocation               *ui.Signal[string]
	variables                  *ui.Signal[[]map[string]any]
	endpointName               *ui.Signal[string]
	endpointPath               *ui.Signal[string]
	endpointDescription        *ui.Signal[string]
	endpointVerb               *ui.Signal[string]
	endpointFolder             *ui.Signal[string]
	endpointEnabled            *ui.Signal[bool]
	endpointEditingID          *ui.Signal[string]
	endpointSearch             *ui.Signal[string]
	endpointFilterMethod       *ui.Signal[string]
	endpointFilterStatus       *ui.Signal[string]
	endpointTreeSelection      *ui.Signal[string]
	endpointCursor             *ui.Signal[string]
	detailSequence             uint64
	pendingDetail              string
	endpointTreeExpanded       *ui.Set[string]
	endpointTreeKnown          map[string]bool
	endpointTreeProject        string
	treeMoveType               *ui.Signal[string]
	treeMoveID                 *ui.Signal[string]
	treeMoveTarget             *ui.Signal[string]
	folderName                 *ui.Signal[string]
	folderParent               *ui.Signal[string]
	folderEditingID            *ui.Signal[string]
	folderEditName             *ui.Signal[string]
	variantEndpoint            *ui.Signal[string]
	variantID                  *ui.Signal[string]
	variantName                *ui.Signal[string]
	variantStatus              *ui.Signal[string]
	variantBody                *ui.Signal[string]
	variantDetails             *ui.Signal[mockapi.Variant]
	variantEnabled             *ui.Signal[bool]
	variantDelay               *ui.Signal[string]
	variantType                *ui.Signal[string]
	variantBodyFormat          *ui.Signal[string]
	variantFolder              *ui.Signal[string]
	variantQuery               *ui.Signal[[]*matchDraft]
	variantMatches             *ui.Signal[[]*matchDraft]
	variantBodyRules           *ui.Signal[[]*matchDraft]
	variantHeaders             *ui.Signal[[]*requestPair]
	tabs                       *ui.Signal[[]*requestDraft]
	activeTab                  *ui.Signal[*requestDraft]
	requestTabIndex            *ui.Signal[int]
	clientPanel                *ui.Signal[int]
	clientHistory              *ui.Signal[[]map[string]any]
	historyClearOpen           *ui.Signal[bool]
	historyQuery               *ui.Signal[string]
	historyMethod              *ui.Signal[string]
	historyStatus              *ui.Signal[string]
	historyPeriod              *ui.Signal[string]
	historyPage                *ui.Signal[int]
	serverDraft                *ui.Signal[string]
	knownServers               *ui.Signal[[]string]
	serverEntries              *ui.Signal[[]*serverEntry]
	locale                     *ui.Signal[string]
	theme                      *ui.Signal[string]
	accent                     *ui.Signal[string]
	accentDraft                *ui.Signal[string]
	accentColor                *ui.Signal[s.Color]
	accentOpen                 *ui.Signal[bool]
	localServer                string
	serverPath                 string
	tabsPath                   string
	tabsServer                 string
	tabsProject                string
	collections                *ui.Signal[[]namedItem]
	openAPIURL                 *ui.Signal[string]
	settingsCollection         *ui.Signal[string]
	collectionSection          *ui.Signal[int]
	collectionHeaders          *ui.Signal[[]*requestPair]
	collectionAuthType         *ui.Signal[string]
	collectionAuthVal          *ui.Signal[string]
	collectionAuthPass         *ui.Signal[string]
	collectionAPIName          *ui.Signal[string]
	collectionAPIValue         *ui.Signal[string]
	collectionAPIPlace         *ui.Signal[string]
	collectionFolderName       *ui.Signal[string]
	collectionFolderParent     *ui.Signal[string]
	collectionFolderTarget     *ui.Signal[string]
	collectionEditCollectionID *ui.Signal[string]
	collectionEditKind         *ui.Signal[string]
	collectionEditID           *ui.Signal[string]
	collectionEditName         *ui.Signal[string]
	collectionMoveCollection   *ui.Signal[string]
	collectionMoveKind         *ui.Signal[string]
	collectionMoveID           *ui.Signal[string]
	collectionMoveParent       *ui.Signal[string]
	deleteCollectionID         *ui.Signal[string]
	environments               *ui.Signal[[]namedItem]
	logs                       *ui.Signal[[]map[string]any]
	logDetail                  *ui.Signal[map[string]any]
	logDetailTab               *ui.Signal[int]
	logSearch                  *ui.Signal[string]
	logMethod                  *ui.Signal[string]
	logStatus                  *ui.Signal[string]
	logPage                    *ui.Signal[int]
	logTotal                   *ui.Signal[int]
	endpoints                  *ui.Signal[[]mockapi.TreeEndpoint]
	folders                    *ui.Signal[[]mockapi.Folder]
	requestCancels             map[string]context.CancelFunc
	compact                    *ui.Signal[bool]
	mockSplitSize              *ui.Signal[float32]
}
