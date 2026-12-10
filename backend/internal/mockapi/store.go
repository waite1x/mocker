package mockapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

type Store struct{ db *sql.DB }

func OpenStore(path string) (*Store, error) {
	if path == "" {
		path = "data/mock-api.sqlite"
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return nil, err
	}
	dsnPath := filepath.ToSlash(abs)
	if filepath.VolumeName(abs) != "" {
		dsnPath = "/" + dsnPath
	}
	dsn := (&url.URL{Scheme: "file", Path: dsnPath}).String()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	store := &Store{db: db}
	if err := store.initialize(); err != nil {
		db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) initialize() error {
	statements := []string{
		`PRAGMA foreign_keys = ON`,
		`PRAGMA busy_timeout = 5000`,
		`CREATE TABLE IF NOT EXISTS mock_endpoints (id TEXT PRIMARY KEY, name TEXT NOT NULL, description TEXT NOT NULL DEFAULT '', enabled INTEGER NOT NULL DEFAULT 1, method TEXT NOT NULL, path TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL, UNIQUE(method, path))`,
		`CREATE INDEX IF NOT EXISTS idx_mock_endpoints_order ON mock_endpoints(created_at ASC)`,
		`CREATE TABLE IF NOT EXISTS mock_variants (id TEXT PRIMARY KEY, endpoint_id TEXT NOT NULL REFERENCES mock_endpoints(id) ON DELETE CASCADE, name TEXT NOT NULL, enabled INTEGER NOT NULL DEFAULT 1, position INTEGER NOT NULL DEFAULT 0, data TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_mock_variants_order ON mock_variants(endpoint_id, position, created_at)`,
		`CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS request_logs (id TEXT PRIMARY KEY, method TEXT NOT NULL, path TEXT NOT NULL, status INTEGER NOT NULL, matched_rule_id TEXT, matched_rule_name TEXT, duration_ms INTEGER NOT NULL, created_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_request_logs_created ON request_logs(created_at DESC)`,
	}
	for _, statement := range statements {
		if _, err := s.db.Exec(statement); err != nil {
			return err
		}
	}
	return s.migrateLegacy()
}

func (s *Store) migrateLegacy() error {
	var migrated int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 1`).Scan(&migrated); err != nil || migrated > 0 {
		return err
	}
	var hasLegacy int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='mock_rules'`).Scan(&hasLegacy); err != nil {
		return err
	}
	if hasLegacy == 0 {
		_, err := s.db.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES(1, ?)`, nowString())
		return err
	}
	rows, err := s.db.Query(`SELECT id, name, enabled, method, path, data, created_at, updated_at FROM mock_rules ORDER BY created_at, rowid`)
	if err != nil {
		return err
	}
	type oldRule struct {
		id, name, method, path, data, created, updated string
		enabled                                        int
	}
	oldRules := []oldRule{}
	for rows.Next() {
		var old oldRule
		if err := rows.Scan(&old.id, &old.name, &old.enabled, &old.method, &old.path, &old.data, &old.created, &old.updated); err != nil {
			rows.Close()
			return err
		}
		oldRules = append(oldRules, old)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	positions := map[string]int{}
	endpointIDs := map[string]string{}
	for _, old := range oldRules {
		var legacy map[string]any
		if err := json.Unmarshal([]byte(old.data), &legacy); err != nil {
			tx.Rollback()
			return err
		}
		endpointPath, _ := legacy["path"].(string)
		if endpointPath == "" {
			endpointPath = old.path
		}
		endpointPath = normalizeEndpointPath(endpointPath)
		method := old.method
		if value, ok := legacy["method"].(string); ok && value != "" {
			method = value
		}
		endpointName := old.name
		if value, ok := legacy["name"].(string); ok && value != "" {
			endpointName = value
		}
		key := method + "\x00" + endpointPath
		endpointID := old.id
		if _, ok := positions[key]; !ok {
			description, _ := legacy["description"].(string)
			if _, err := tx.Exec(`INSERT INTO mock_endpoints(id,name,description,enabled,method,path,created_at,updated_at) VALUES(?,?,?,1,?,?,?,?)`, endpointID, endpointName, description, method, endpointPath, old.created, old.updated); err != nil {
				tx.Rollback()
				return err
			}
			positions[key] = 0
			endpointIDs[key] = endpointID
		} else {
			endpointID = endpointIDs[key]
		}
		data := map[string]any{"query": legacy["query"], "headers": legacy["headers"], "bodyFormat": legacy["bodyFormat"], "body": legacy["body"], "status": legacy["status"], "responseType": legacy["responseType"], "responseBody": legacy["responseBody"], "responseHeaders": legacy["responseHeaders"]}
		defaults := map[string]any{"query": []any{}, "headers": []any{}, "bodyFormat": "json", "body": []any{}, "status": 200, "responseType": "json", "responseBody": "", "responseHeaders": map[string]any{}}
		for key, value := range defaults {
			if data[key] == nil {
				data[key] = value
			}
		}
		encoded, _ := json.Marshal(data)
		if _, err := tx.Exec(`INSERT INTO mock_variants(id,endpoint_id,name,enabled,position,data,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)`, old.id, endpointID, endpointName, old.enabled, positions[key], string(encoded), old.created, old.updated); err != nil {
			tx.Rollback()
			return err
		}
		positions[key]++
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES(1, ?)`, nowString()); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) ListEndpoints(search, method, enabled string) ([]Endpoint, error) {
	where, args := []string{}, []any{}
	if search != "" {
		q := "%" + strings.ReplaceAll(search[:min(len(search), 200)], "%", "\\%") + "%"
		where = append(where, `(e.name LIKE ? ESCAPE '\' OR e.path LIKE ? ESCAPE '\' OR e.description LIKE ? ESCAPE '\')`)
		args = append(args, q, q, q)
	}
	if method != "" {
		where = append(where, `e.method = ?`)
		args = append(args, method)
	}
	if enabled == "true" || enabled == "false" {
		where = append(where, `e.enabled = ?`)
		args = append(args, enabled == "true")
	}
	query := `SELECT e.id,e.name,e.description,e.enabled,e.method,e.path,e.created_at,e.updated_at,COUNT(v.id),COALESCE(SUM(CASE WHEN v.enabled=1 THEN 1 ELSE 0 END),0) FROM mock_endpoints e LEFT JOIN mock_variants v ON v.endpoint_id=e.id`
	if len(where) > 0 {
		query += ` WHERE ` + strings.Join(where, ` AND `)
	}
	query += ` GROUP BY e.id ORDER BY e.rowid ASC`
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Endpoint{}
	for rows.Next() {
		item, err := scanEndpoint(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

type endpointScanner interface{ Scan(...any) error }

func scanEndpoint(row endpointScanner) (Endpoint, error) {
	var item Endpoint
	var enabled int
	var created, updated string
	err := row.Scan(&item.ID, &item.Name, &item.Description, &enabled, &item.Method, &item.Path, &created, &updated, &item.VariantCount, &item.EnabledVariantCount)
	item.Enabled = enabled != 0
	item.CreatedAt, _ = parseTime(created)
	item.UpdatedAt, _ = parseTime(updated)
	return item, err
}

func (s *Store) GetEndpoint(id string) (EndpointDetail, bool, error) {
	var item EndpointDetail
	var enabled int
	var created, updated string
	err := s.db.QueryRow(`SELECT id,name,description,enabled,method,path,created_at,updated_at FROM mock_endpoints WHERE id=?`, id).Scan(&item.ID, &item.Name, &item.Description, &enabled, &item.Method, &item.Path, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return item, false, nil
	}
	if err != nil {
		return item, false, err
	}
	item.Enabled, item.CreatedAt, item.UpdatedAt = enabled != 0, mustTime(created), mustTime(updated)
	variants, err := s.listVariants(id)
	if err != nil {
		return item, false, err
	}
	item.Variants = make([]VariantSummary, 0, len(variants))
	for _, variant := range variants {
		item.Variants = append(item.Variants, summarizeVariant(variant))
	}
	return item, true, nil
}

func (s *Store) GetVariant(endpointID, variantID string) (Variant, bool, error) {
	var item Variant
	var enabled int
	var name, data, created, updated string
	err := s.db.QueryRow(`SELECT id,endpoint_id,name,enabled,position,data,created_at,updated_at FROM mock_variants WHERE endpoint_id=? AND id=?`, endpointID, variantID).Scan(&item.ID, &item.EndpointID, &name, &enabled, &item.Position, &data, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return item, false, nil
	}
	if err != nil {
		return item, false, err
	}
	item.CreatedAt, item.UpdatedAt = mustTime(created), mustTime(updated)
	if err := decodeVariantData(data, &item.VariantInput); err != nil {
		return item, false, err
	}
	item.VariantInput.Name = name
	item.Enabled = enabled != 0
	return item, true, nil
}

func (s *Store) CreateEndpoint(input EndpointInput) (Endpoint, error) {
	now, id := nowString(), uuid.NewString()
	_, err := s.db.Exec(`INSERT INTO mock_endpoints(id,name,description,enabled,method,path,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)`, id, input.Name, input.Description, input.Enabled, input.Method, input.Path, now, now)
	if err != nil {
		return Endpoint{}, err
	}
	return Endpoint{ID: id, Name: input.Name, Description: input.Description, Enabled: input.Enabled, Method: input.Method, Path: input.Path, CreatedAt: mustTime(now), UpdatedAt: mustTime(now)}, nil
}

func (s *Store) UpdateEndpoint(id string, input EndpointInput) (Endpoint, bool, error) {
	var created string
	if err := s.db.QueryRow(`SELECT created_at FROM mock_endpoints WHERE id=?`, id).Scan(&created); errors.Is(err, sql.ErrNoRows) {
		return Endpoint{}, false, nil
	} else if err != nil {
		return Endpoint{}, false, err
	}
	now := nowString()
	if _, err := s.db.Exec(`UPDATE mock_endpoints SET name=?,description=?,enabled=?,method=?,path=?,updated_at=? WHERE id=?`, input.Name, input.Description, input.Enabled, input.Method, input.Path, now, id); err != nil {
		return Endpoint{}, true, err
	}
	var total, enabled int
	_ = s.db.QueryRow(`SELECT COUNT(*),COALESCE(SUM(enabled),0) FROM mock_variants WHERE endpoint_id=?`, id).Scan(&total, &enabled)
	return Endpoint{ID: id, Name: input.Name, Description: input.Description, Enabled: input.Enabled, Method: input.Method, Path: input.Path, VariantCount: total, EnabledVariantCount: enabled, CreatedAt: mustTime(created), UpdatedAt: mustTime(now)}, true, nil
}

func (s *Store) SetEndpointEnabled(id string, enabled bool) (bool, error) {
	result, err := s.db.Exec(`UPDATE mock_endpoints SET enabled=?,updated_at=? WHERE id=?`, enabled, nowString(), id)
	return affected(result, err)
}

func (s *Store) DeleteEndpoint(id string) (bool, error) {
	result, err := s.db.Exec(`DELETE FROM mock_endpoints WHERE id=?`, id)
	return affected(result, err)
}

func (s *Store) DeleteEndpoints(ids []string) (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		if _, err := tx.Exec(`DELETE FROM mock_endpoints WHERE id=?`, id); err != nil {
			tx.Rollback()
			return 0, err
		}
	}
	return len(ids), tx.Commit()
}

func (s *Store) CreateVariant(endpointID string, input VariantInput) (Variant, bool, error) {
	var exists int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM mock_endpoints WHERE id=?`, endpointID).Scan(&exists); err != nil || exists == 0 {
		return Variant{}, false, err
	}
	var position int
	if err := s.db.QueryRow(`SELECT COALESCE(MAX(position),-1)+1 FROM mock_variants WHERE endpoint_id=?`, endpointID).Scan(&position); err != nil {
		return Variant{}, true, err
	}
	now, id := nowString(), uuid.NewString()
	if err := insertVariant(s.db, endpointID, input, position, now, id); err != nil {
		return Variant{}, true, err
	}
	return Variant{VariantInput: input, ID: id, EndpointID: endpointID, Position: position, CreatedAt: mustTime(now), UpdatedAt: mustTime(now)}, true, nil
}

func (s *Store) UpdateVariant(endpointID, variantID string, input VariantInput) (Variant, bool, error) {
	old, ok, err := s.GetVariant(endpointID, variantID)
	if err != nil || !ok {
		return old, ok, err
	}
	data, err := encodeVariantData(input)
	if err != nil {
		return old, true, err
	}
	now := nowString()
	_, err = s.db.Exec(`UPDATE mock_variants SET name=?,enabled=?,data=?,updated_at=? WHERE endpoint_id=? AND id=?`, input.Name, input.Enabled, data, now, endpointID, variantID)
	if err != nil {
		return old, true, err
	}
	old.VariantInput, old.UpdatedAt = input, mustTime(now)
	return old, true, nil
}

func (s *Store) SetVariantEnabled(endpointID, variantID string, enabled bool) (bool, error) {
	result, err := s.db.Exec(`UPDATE mock_variants SET enabled=?,updated_at=? WHERE endpoint_id=? AND id=?`, enabled, nowString(), endpointID, variantID)
	return affected(result, err)
}

func (s *Store) DeleteVariant(endpointID, variantID string) (bool, error) {
	result, err := s.db.Exec(`DELETE FROM mock_variants WHERE endpoint_id=? AND id=?`, endpointID, variantID)
	return affected(result, err)
}

func (s *Store) ReorderVariants(endpointID string, ids []string) (bool, error) {
	rows, err := s.db.Query(`SELECT id FROM mock_variants WHERE endpoint_id=? ORDER BY position,rowid`, endpointID)
	if err != nil {
		return false, err
	}
	current := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return false, err
		}
		current = append(current, id)
	}
	rows.Close()
	if len(ids) != len(current) {
		return false, nil
	}
	seen := map[string]bool{}
	for _, id := range ids {
		seen[id] = true
	}
	if len(seen) != len(current) {
		return false, nil
	}
	for _, id := range current {
		if !seen[id] {
			return false, nil
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	for i, id := range ids {
		if _, err := tx.Exec(`UPDATE mock_variants SET position=? WHERE endpoint_id=? AND id=?`, i, endpointID, id); err != nil {
			tx.Rollback()
			return false, err
		}
	}
	return true, tx.Commit()
}

func (s *Store) ExportEndpoints() ([]EndpointBundle, error) {
	rows, err := s.db.Query(`SELECT id,name,description,enabled,method,path FROM mock_endpoints ORDER BY rowid`)
	if err != nil {
		return nil, err
	}
	type bundleRow struct {
		id     string
		bundle EndpointBundle
	}
	items := []bundleRow{}
	for rows.Next() {
		var bundle EndpointBundle
		var enabled int
		var id string
		if err := rows.Scan(&id, &bundle.Name, &bundle.Description, &enabled, &bundle.Method, &bundle.Path); err != nil {
			rows.Close()
			return nil, err
		}
		bundle.Enabled = enabled != 0
		items = append(items, bundleRow{id: id, bundle: bundle})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	result := make([]EndpointBundle, 0, len(items))
	for _, row := range items {
		bundle := row.bundle
		variants, err := s.listVariants(row.id)
		if err != nil {
			return nil, err
		}
		bundle.Variants = make([]VariantInput, 0, len(variants))
		for _, variant := range variants {
			bundle.Variants = append(bundle.Variants, variant.VariantInput)
		}
		result = append(result, bundle)
	}
	return result, rows.Err()
}

func (s *Store) ImportEndpoints(bundles []EndpointBundle) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	now := nowString()
	for _, bundle := range bundles {
		id := uuid.NewString()
		if _, err := tx.Exec(`INSERT INTO mock_endpoints(id,name,description,enabled,method,path,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)`, id, bundle.Name, bundle.Description, bundle.Enabled, bundle.Method, bundle.Path, now, now); err != nil {
			tx.Rollback()
			return err
		}
		for position, input := range bundle.Variants {
			if err := insertVariant(tx, id, input, position, now, uuid.NewString()); err != nil {
				tx.Rollback()
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *Store) FindMatch(request MatchRequest) (*MatchResult, error) {
	rows, err := s.db.Query(`SELECT id,name,description,enabled,method,path,created_at,updated_at FROM mock_endpoints WHERE enabled=1 AND method IN (?, 'ANY') ORDER BY rowid ASC`, strings.ToUpper(request.Method))
	if err != nil {
		return nil, err
	}
	endpoints := []Endpoint{}
	for rows.Next() {
		var endpoint Endpoint
		var enabled int
		var created, updated string
		if err := rows.Scan(&endpoint.ID, &endpoint.Name, &endpoint.Description, &enabled, &endpoint.Method, &endpoint.Path, &created, &updated); err != nil {
			return nil, err
		}
		endpoint.Enabled, endpoint.CreatedAt, endpoint.UpdatedAt = enabled != 0, mustTime(created), mustTime(updated)
		endpoints = append(endpoints, endpoint)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for _, endpoint := range endpoints {
		if !matchPath(endpoint.Path, request.Path) {
			continue
		}
		variants, err := s.listVariants(endpoint.ID)
		if err != nil {
			return nil, err
		}
		for _, variant := range variants {
			if variant.Enabled && matchesConditions(variant.VariantInput, request) {
				return &MatchResult{Endpoint: endpoint, Variant: variant}, nil
			}
		}
	}
	return nil, nil
}

func (s *Store) AddRequestLog(log RequestLog) error {
	_, err := s.db.Exec(`INSERT INTO request_logs(id,method,path,status,matched_rule_id,matched_rule_name,duration_ms,created_at) VALUES(?,?,?,?,?,?,?,?)`, uuid.NewString(), log.Method, log.Path, log.Status, log.MatchedRuleID, log.MatchedRuleName, log.DurationMs, nowString())
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`DELETE FROM request_logs WHERE id IN (SELECT id FROM request_logs ORDER BY created_at DESC LIMIT -1 OFFSET 5000)`)
	return err
}

func (s *Store) ListRequestLogs(search, method, status string, page, limit int) (map[string]any, error) {
	where, args := []string{}, []any{}
	if search != "" {
		q := "%" + strings.ReplaceAll(search[:min(len(search), 200)], "%", "\\%") + "%"
		where = append(where, `(path LIKE ? ESCAPE '\' OR matched_rule_name LIKE ? ESCAPE '\')`)
		args = append(args, q, q)
	}
	if method != "" {
		where, args = append(where, `method=?`), append(args, method)
	}
	if status == "success" {
		where = append(where, `status<400`)
	} else if status == "error" {
		where = append(where, `status>=400`)
	}
	clause := ""
	if len(where) > 0 {
		clause = " WHERE " + strings.Join(where, " AND ")
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM request_logs`+clause, args...).Scan(&total); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(`SELECT id,method,path,status,matched_rule_id,matched_rule_name,duration_ms,created_at FROM request_logs`+clause+` ORDER BY created_at DESC LIMIT ? OFFSET ?`, append(args, limit, (page-1)*limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	logs := []RequestLog{}
	for rows.Next() {
		var item RequestLog
		var matchedID, matchedName sql.NullString
		var created string
		if err := rows.Scan(&item.ID, &item.Method, &item.Path, &item.Status, &matchedID, &matchedName, &item.DurationMs, &created); err != nil {
			return nil, err
		}
		if matchedID.Valid {
			item.MatchedRuleID = &matchedID.String
		}
		if matchedName.Valid {
			item.MatchedRuleName = &matchedName.String
		}
		item.CreatedAt = mustTime(created)
		logs = append(logs, item)
	}
	return map[string]any{"logs": logs, "total": total, "page": page, "limit": limit}, rows.Err()
}

func (s *Store) ClearRequestLogs() error {
	_, err := s.db.Exec(`DELETE FROM request_logs`)
	return err
}

func (s *Store) Dashboard() (Dashboard, error) {
	var result Dashboard
	if err := s.db.QueryRow(`SELECT COUNT(*),COALESCE(SUM(enabled),0) FROM mock_endpoints`).Scan(&result.Endpoints, &result.EnabledEndpoints); err != nil {
		return result, err
	}
	if err := s.db.QueryRow(`SELECT COUNT(*),COALESCE(SUM(enabled),0) FROM mock_variants`).Scan(&result.Variants, &result.EnabledVariants); err != nil {
		return result, err
	}
	if err := s.db.QueryRow(`SELECT COUNT(*),COALESCE(SUM(CASE WHEN status>=400 THEN 1 ELSE 0 END),0) FROM request_logs`).Scan(&result.Requests, &result.Errors); err != nil {
		return result, err
	}
	data, err := s.requestLogRows(`SELECT id,method,path,status,matched_rule_id,matched_rule_name,duration_ms,created_at FROM request_logs ORDER BY created_at DESC LIMIT 8`)
	result.Recent = data
	return result, err
}

func (s *Store) requestLogRows(query string) ([]RequestLog, error) {
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []RequestLog{}
	for rows.Next() {
		var item RequestLog
		var id, name sql.NullString
		var created string
		if err := rows.Scan(&item.ID, &item.Method, &item.Path, &item.Status, &id, &name, &item.DurationMs, &created); err != nil {
			return nil, err
		}
		if id.Valid {
			item.MatchedRuleID = &id.String
		}
		if name.Valid {
			item.MatchedRuleName = &name.String
		}
		item.CreatedAt = mustTime(created)
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) listVariants(endpointID string) ([]Variant, error) {
	rows, err := s.db.Query(`SELECT id,endpoint_id,name,enabled,position,data,created_at,updated_at FROM mock_variants WHERE endpoint_id=? ORDER BY position ASC,rowid ASC`, endpointID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Variant{}
	for rows.Next() {
		var item Variant
		var enabled int
		var name, data, created, updated string
		if err := rows.Scan(&item.ID, &item.EndpointID, &name, &enabled, &item.Position, &data, &created, &updated); err != nil {
			return nil, err
		}
		item.CreatedAt, item.UpdatedAt = mustTime(created), mustTime(updated)
		if err := decodeVariantData(data, &item.VariantInput); err != nil {
			return nil, err
		}
		item.VariantInput.Name = name
		item.Enabled = enabled != 0
		result = append(result, item)
	}
	return result, rows.Err()
}

type execer interface {
	Exec(string, ...any) (sql.Result, error)
}

func insertVariant(ex execer, endpointID string, input VariantInput, position int, now, id string) error {
	data, err := encodeVariantData(input)
	if err != nil {
		return err
	}
	_, err = ex.Exec(`INSERT INTO mock_variants(id,endpoint_id,name,enabled,position,data,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)`, id, endpointID, input.Name, input.Enabled, position, data, now, now)
	return err
}

func encodeVariantData(input VariantInput) (string, error) {
	data := map[string]any{"query": input.Query, "headers": input.Headers, "bodyFormat": input.BodyFormat, "body": input.Body, "status": input.Status, "responseType": input.ResponseType, "responseBody": input.ResponseBody, "responseHeaders": input.ResponseHeaders}
	encoded, err := json.Marshal(data)
	return string(encoded), err
}

func decodeVariantData(raw string, input *VariantInput) error {
	if err := json.Unmarshal([]byte(raw), input); err != nil {
		return err
	}
	if input.Query == nil {
		input.Query = []MatchCondition{}
	}
	if input.Headers == nil {
		input.Headers = []MatchCondition{}
	}
	if input.Body == nil {
		input.Body = []MatchCondition{}
	}
	if input.ResponseHeaders == nil {
		input.ResponseHeaders = map[string]string{}
	}
	return nil
}

func summarizeVariant(item Variant) VariantSummary {
	preview := item.ResponseBody
	if len(preview) > 140 {
		preview = preview[:140]
	}
	return VariantSummary{ID: item.ID, EndpointID: item.EndpointID, Name: item.Name, Enabled: item.Enabled, Query: item.Query, Headers: item.Headers, BodyFormat: item.BodyFormat, Body: item.Body, Status: item.Status, ResponseType: item.ResponseType, Position: item.Position, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt, ResponsePreview: preview}
}

func normalizeEndpointPath(path string) string {
	parts := strings.FieldsFunc(path, func(r rune) bool { return r == '/' })
	if len(parts) == 0 {
		return "/"
	}
	return "/" + strings.Join(parts, "/")
}

func nowString() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func parseTime(value string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse timestamp %q: %w", value, err)
	}
	return parsed, nil
}

func mustTime(value string) time.Time { parsed, _ := parseTime(value); return parsed }

func affected(result sql.Result, err error) (bool, error) {
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}
