package desktop

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
	"github.com/waite1x/mocker/internal/mockapi"
)

func openFile(message *ui.Signal[string], limit int64, apply func(string, []byte) error) {
	pickFiles(false, message, func(paths []string) {
		path := paths[0]
		file, err := os.Open(path)
		if err != nil {
			message.Set(err.Error())
			return
		}
		defer file.Close()
		raw, err := io.ReadAll(io.LimitReader(file, limit+1))
		if err == nil && int64(len(raw)) > limit {
			err = fmt.Errorf(tr("文件超过 %d MB"), limit>>20)
		}
		if err == nil {
			err = apply(filepath.Base(path), raw)
		}
		if err != nil {
			message.Set(err.Error())
		}
	})
}

func saveJSON(message *ui.Signal[string], filename string, value any) {
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{DefaultPath: filename})
	if err != nil {
		message.Set(err.Error())
		return
	}
	if path == "" {
		return
	}
	raw, err := json.MarshalIndent(value, "", "  ")
	if err == nil {
		err = os.WriteFile(path, raw, 0600)
	}
	if err != nil {
		message.Set(err.Error())
		return
	}
	message.Set(tr("已导出 ") + filepath.Base(path))
}

func (ed *editor) importMocks(folder *string) {
	openFile(ed.message, 25<<20, func(_ string, raw []byte) error {
		var bundle struct {
			Endpoints []mockapi.EndpointBundle `json:"endpoints"`
		}
		if err := json.Unmarshal(raw, &bundle); err != nil {
			return err
		}
		if err := mockapi.ValidateImport(bundle.Endpoints); err != nil {
			return err
		}
		if err := ed.store.ImportEndpointsInFolder(bundle.Endpoints, folder); err != nil {
			return err
		}
		ed.message.Set(fmt.Sprintf(tr("已导入 %d 个接口"), len(bundle.Endpoints)))
		ed.reload()
		return nil
	})
}

func (ed *editor) exportMocks() {
	endpoints, err := ed.store.ExportEndpoints()
	if err != nil {
		ed.message.Set(err.Error())
		return
	}
	saveJSON(ed.message, "mock-api-endpoints.json", map[string]any{"version": 2, "exportedAt": time.Now().UTC(), "endpoints": endpoints})
}

func responseFile(message, body, kind *ui.Signal[string]) {
	openFile(message, 5<<20, func(name string, raw []byte) error {
		contentType := mime.TypeByExtension(filepath.Ext(name))
		if contentType == "" {
			contentType = http.DetectContentType(raw)
		}
		data, err := json.Marshal(map[string]string{"name": name, "mimeType": contentType, "data": base64.StdEncoding.EncodeToString(raw)})
		if err != nil {
			return err
		}
		kind.Set("file")
		body.Set(string(data))
		return nil
	})
}

func importEnvironment(message *ui.Signal[string], apply func(environment)) {
	openFile(message, 10<<20, func(filename string, raw []byte) error {
		var doc struct {
			Name     string            `json:"name"`
			Location string            `json:"sendLocation"`
			Values   []json.RawMessage `json:"values"`
		}
		if err := json.Unmarshal(raw, &doc); err != nil {
			return err
		}
		if doc.Values == nil {
			return fmt.Errorf("%s", tr("文件缺少环境变量列表"))
		}
		if doc.Name == "" {
			doc.Name = filename
		}
		if doc.Location != "browser" {
			doc.Location = "server"
		}
		env := environment{uuid.NewString(), doc.Name, []pair{}, doc.Location}
		for _, entry := range doc.Values {
			field := pair{Enabled: true}
			if err := json.Unmarshal(entry, &field); err != nil {
				return err
			}
			field.ID = uuid.NewString()
			env.Variables = append(env.Variables, field)
		}
		apply(env)
		return nil
	})
}
