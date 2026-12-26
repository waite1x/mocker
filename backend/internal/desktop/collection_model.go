package desktop

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type savedNode struct{ group, kind, id string }
type libraryData []object

func decodeLibrary(raw string) (libraryData, error) {
	var data libraryData
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	if !json.Valid([]byte(raw)) {
		return nil, errors.New(tr("集合数据不是有效的 JSON"))
	}
	if err := decoder.Decode(&data); err != nil {
		return nil, err
	}
	for _, g := range data {
		if g == nil || str(g, "id") == "" {
			return nil, errors.New(tr("集合缺少 ID"))
		}
		for _, kind := range []string{"folders", "requests"} {
			if g[kind] == nil {
				continue
			}
			rows, ok := g[kind].([]any)
			if !ok || len(list(rows)) != len(rows) {
				return nil, fmt.Errorf(tr("集合 %s 的 %s 格式错误"), g["name"], kind)
			}
		}
	}
	return data, nil
}

func records(rows []object) []any {
	result := make([]any, len(rows))
	for i, r := range rows {
		result[i] = r
	}
	return result
}

func lookup(items []object, id string) object {
	for _, o := range items {
		if str(o, "id") == id {
			return o
		}
	}
	return nil
}

func (n savedNode) parentKey() string {
	if n.kind == "folders" {
		return "parentId"
	}
	return "folderId"
}

func (n savedNode) item(g object) object {
	if n.kind == "root" {
		return g
	}
	return lookup(list(g[n.kind]), n.id)
}

func ordered(items []object, key, parent string) []object {
	var out []object
	for _, o := range items {
		if str(o, key) == parent {
			out = append(out, o)
		}
	}
	slices.SortStableFunc(out, func(a, b object) int {
		i, _ := strconv.Atoi(str(a, "order"))
		j, _ := strconv.Atoi(str(b, "order"))
		return cmp.Compare(i, j)
	})
	return out
}

func assignOrder(items []object) {
	for i, o := range items {
		o["order"] = i
	}
}

func (n savedNode) canDrop(g object, dest savedNode) bool {
	if n.kind == "root" {
		return dest.kind == "root" && n.group != dest.group
	}
	if n.group != dest.group || n == dest || n.item(g) == nil || dest.item(g) == nil {
		return false
	}
	if dest.kind == "requests" {
		return n.kind == "requests"
	}
	if n.kind == "folders" && dest.kind == "folders" {
		folders := list(g["folders"])
		for id, depth := dest.id, 0; id != ""; depth++ {
			if id == n.id || depth >= len(folders) {
				return false
			}
			id = str(lookup(folders, id), "parentId")
		}
	}
	return true
}

func (n savedNode) move(g object, dest savedNode, ratio float64) error {
	if n.kind == "root" || !n.canDrop(g, dest) {
		return errors.New(tr("无法移动到此位置"))
	}
	item := n.item(g)
	key := n.parentKey()
	old := str(item, key)
	parent := ""
	beside := dest.kind == "requests" || (dest.kind == "folders" && n.kind == "folders" && (ratio < .25 || ratio > .75))
	if beside {
		parent = str(dest.item(g), key)
	} else if dest.kind == "folders" {
		parent = dest.id
	}
	items := list(g[n.kind])
	siblings := ordered(items, key, parent)
	siblings = slices.DeleteFunc(siblings, func(o object) bool { return str(o, "id") == n.id })
	at := len(siblings)
	if beside {
		at = slices.IndexFunc(siblings, func(o object) bool { return str(o, "id") == dest.id })
		if at < 0 {
			return errors.New(tr("目标不存在"))
		}
		if ratio > .5 {
			at++
		}
	}
	if parent == "" {
		delete(item, key)
	} else {
		item[key] = parent
	}
	delete(item, "folderPath")
	assignOrder(slices.Insert(siblings, at, item))
	if old != parent {
		assignOrder(ordered(items, key, old))
	}
	return nil
}

func duplicateRequest(g object, id string) (string, error) {
	items := list(g["requests"])
	source := lookup(items, id)
	if source == nil {
		return "", errors.New(tr("请求不存在"))
	}
	var copy object
	if err := json.Unmarshal([]byte(pretty(source)), &copy); err != nil {
		return "", err
	}
	fresh := uuid.NewString()
	copy["id"] = fresh
	copy["savedAt"] = time.Now().UTC().Format(time.RFC3339Nano)
	names := map[string]bool{}
	for _, r := range items {
		names[str(r, "name")] = true
	}
	name := str(source, "name") + tr(" (副本)")
	for i := 2; names[name]; i++ {
		name = fmt.Sprintf(tr("%s (副本 %d)"), source["name"], i)
	}
	copy["name"] = name
	for _, key := range []string{"headers", "params", "pathParams", "formParams"} {
		for _, param := range list(copy[key]) {
			param["id"] = uuid.NewString()
		}
	}
	siblings := ordered(items, "folderId", str(source, "folderId"))
	at := slices.IndexFunc(siblings, func(r object) bool { return str(r, "id") == id })
	assignOrder(slices.Insert(siblings, at+1, copy))
	g["requests"] = records(append(items, copy))
	return fresh, nil
}

func (data libraryData) without(n savedNode) libraryData {
	if n.kind == "root" {
		return slices.DeleteFunc(data, func(o object) bool { return str(o, "id") == n.group })
	}
	g := lookup(data, n.group)
	if n.kind == "requests" {
		g["requests"] = records(slices.DeleteFunc(list(g["requests"]), func(o object) bool { return str(o, "id") == n.id }))
		return data
	}
	gone := map[string]bool{n.id: true}
	folders := list(g["folders"])
	for changed := true; changed; {
		changed = false
		for _, f := range folders {
			if gone[str(f, "parentId")] && !gone[str(f, "id")] {
				gone[str(f, "id")] = true
				changed = true
			}
		}
	}
	g["folders"] = records(slices.DeleteFunc(folders, func(o object) bool { return gone[str(o, "id")] }))
	g["requests"] = records(slices.DeleteFunc(list(g["requests"]), func(o object) bool { return gone[str(o, "folderId")] }))
	return data
}
