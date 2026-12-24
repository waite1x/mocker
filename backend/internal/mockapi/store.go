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

type Store struct {
	db        *sql.DB
	path      string
	projectID string
}

func OpenStore(path string) (*Store, error) {
	root, err := openDatabase(path)
	if err != nil {
		return nil, err
	}
	if err := root.initProjects(); err != nil {
		root.Close()
		return nil, err
	}
	return root, nil
}

func openDatabase(path string) (*Store, error) {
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
	store := &Store{db: db, path: abs}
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
		`CREATE TABLE IF NOT EXISTS mock_endpoints (id TEXT PRIMARY KEY, project_id TEXT NOT NULL DEFAULT '', name TEXT NOT NULL, description TEXT NOT NULL DEFAULT '', enabled INTEGER NOT NULL DEFAULT 1, method TEXT NOT NULL, path TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL, UNIQUE(project_id, method, path))`,
		`CREATE INDEX IF NOT EXISTS idx_mock_endpoints_order ON mock_endpoints(created_at ASC)`,
		`CREATE TABLE IF NOT EXISTS mock_folders (id TEXT PRIMARY KEY, project_id TEXT NOT NULL DEFAULT '', parent_id TEXT REFERENCES mock_folders(id) ON DELETE SET NULL, name TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_mock_folders_parent ON mock_folders(parent_id,name)`,
		`CREATE TABLE IF NOT EXISTS mock_variants (id TEXT PRIMARY KEY, project_id TEXT NOT NULL DEFAULT '', endpoint_id TEXT NOT NULL REFERENCES mock_endpoints(id) ON DELETE CASCADE, name TEXT NOT NULL, enabled INTEGER NOT NULL DEFAULT 1, position INTEGER NOT NULL DEFAULT 0, data TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_mock_variants_order ON mock_variants(endpoint_id, position, created_at)`,
		`CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS request_logs (id TEXT PRIMARY KEY, project_id TEXT NOT NULL DEFAULT '', method TEXT NOT NULL, path TEXT NOT NULL, status INTEGER NOT NULL, matched_rule_id TEXT, matched_rule_name TEXT, duration_ms INTEGER NOT NULL, created_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_request_logs_created ON request_logs(created_at DESC)`,
	}
	for _, statement := range statements {
		if _, err := s.db.Exec(statement); err != nil {
			return err
		}
	}
	if err := s.migrateLegacy(); err != nil {
		return err
	}
	if err := s.migrateFolders(); err != nil {
		return err
	}
	if err := s.migrateEndpointChildFolders(); err != nil {
		return err
	}
	if err := s.migrateVariantFolders(); err != nil {
		return err
	}
	if err := s.migrateRequestLogDetails(); err != nil {
		return err
	}
	return nil
}

func (s *Store) migrateFolders() error {
	var migrated int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 2`).Scan(&migrated); err != nil || migrated > 0 {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`ALTER TABLE mock_endpoints ADD COLUMN folder_id TEXT REFERENCES mock_folders(id) ON DELETE SET NULL`); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`CREATE INDEX IF NOT EXISTS idx_mock_endpoints_folder ON mock_endpoints(folder_id,created_at)`); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES(2, ?)`, nowString()); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) migrateEndpointChildFolders() error {
	var migrated int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 3`).Scan(&migrated); err != nil || migrated > 0 {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`ALTER TABLE mock_folders ADD COLUMN parent_endpoint_id TEXT REFERENCES mock_endpoints(id) ON DELETE SET NULL`); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`CREATE INDEX IF NOT EXISTS idx_mock_folders_endpoint_parent ON mock_folders(parent_endpoint_id,name)`); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES(3, ?)`, nowString()); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) migrateVariantFolders() error {
	var migrated int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 4`).Scan(&migrated); err != nil || migrated > 0 {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`ALTER TABLE mock_variants ADD COLUMN folder_id TEXT REFERENCES mock_folders(id) ON DELETE SET NULL`); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`CREATE INDEX IF NOT EXISTS idx_mock_variants_folder ON mock_variants(folder_id,endpoint_id,position)`); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`UPDATE mock_folders SET parent_id=NULL,parent_endpoint_id=(SELECT owner.parent_endpoint_id FROM mock_folders owner WHERE owner.id=mock_folders.parent_id) WHERE parent_id IN (SELECT id FROM mock_folders WHERE parent_endpoint_id IS NOT NULL)`); err != nil {
		tx.Rollback()
		return err
	}
	// Folders owned by an API group its response conditions; legacy APIs accidentally
	// placed in such folders are promoted to the owning API's own folder or the root.
	if _, err := tx.Exec(`UPDATE mock_endpoints SET folder_id=(SELECT CASE WHEN owner.folder_id IN (SELECT id FROM mock_folders WHERE parent_endpoint_id IS NOT NULL) THEN NULL ELSE owner.folder_id END FROM mock_folders f JOIN mock_endpoints owner ON owner.id=f.parent_endpoint_id WHERE f.id=mock_endpoints.folder_id) WHERE folder_id IN (SELECT id FROM mock_folders WHERE parent_endpoint_id IS NOT NULL)`); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES(4, ?)`, nowString()); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) migrateRequestLogDetails() error {
	var migrated int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 5`).Scan(&migrated); err != nil || migrated > 0 {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`ALTER TABLE request_logs ADD COLUMN details TEXT NOT NULL DEFAULT '{}'`); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES(5, ?)`, nowString()); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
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
	return s.listEndpoints(search, method, enabled, nil)
}

func (s *Store) ListEndpointsInFolder(search, method, enabled, folderID string) ([]Endpoint, error) {
	return s.listEndpoints(search, method, enabled, &folderID)
}

func (s *Store) listEndpoints(search, method, enabled string, folderID *string) ([]Endpoint, error) {
	where, args := []string{"e.project_id=?"}, []any{s.projectID}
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
	if folderID != nil {
		if *folderID == "" || *folderID == "root" {
			where = append(where, `e.folder_id IS NULL`)
		} else {
			where = append(where, `e.folder_id = ?`)
			args = append(args, *folderID)
		}
	}
	query := `SELECT e.id,e.name,e.description,e.enabled,e.method,e.path,e.folder_id,e.created_at,e.updated_at,COUNT(v.id),COALESCE(SUM(CASE WHEN v.enabled=1 THEN 1 ELSE 0 END),0) FROM mock_endpoints e LEFT JOIN mock_variants v ON v.project_id=e.project_id AND v.endpoint_id=e.id`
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

func (s *Store) ListFolders() ([]Folder, error) {
	rows, err := s.db.Query(`SELECT f.id,f.parent_id,f.parent_endpoint_id,f.name,f.created_at,f.updated_at,(SELECT COUNT(*) FROM mock_endpoints e WHERE e.project_id=f.project_id AND e.folder_id=f.id),(SELECT COUNT(*) FROM mock_variants v WHERE v.project_id=f.project_id AND v.folder_id=f.id) FROM mock_folders f WHERE f.project_id=? ORDER BY COALESCE(f.parent_id,f.parent_endpoint_id),f.name,f.rowid`, s.projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	folders := []Folder{}
	for rows.Next() {
		var folder Folder
		var parentID, parentEndpointID sql.NullString
		var created, updated string
		if err := rows.Scan(&folder.ID, &parentID, &parentEndpointID, &folder.Name, &created, &updated, &folder.EndpointCount, &folder.VariantCount); err != nil {
			return nil, err
		}
		if parentID.Valid {
			folder.ParentID = &parentID.String
		}
		if parentEndpointID.Valid {
			folder.ParentEndpointID = &parentEndpointID.String
		}
		folder.CreatedAt, folder.UpdatedAt = mustTime(created), mustTime(updated)
		folders = append(folders, folder)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	byID := make(map[string]Folder, len(folders))
	for _, folder := range folders {
		byID[folder.ID] = folder
	}
	for i := range folders {
		ownerID := folders[i].ParentEndpointID
		parentID := folders[i].ParentID
		for depth := 0; ownerID == nil && parentID != nil && depth < len(folders); depth++ {
			parent, ok := byID[*parentID]
			if !ok {
				break
			}
			ownerID = parent.ParentEndpointID
			parentID = parent.ParentID
		}
		folders[i].ResponseEndpointID = ownerID
	}
	return folders, nil
}

func (s *Store) FolderExists(id string) (bool, error) {
	var exists int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM mock_folders WHERE project_id=? AND id=?`, s.projectID, id).Scan(&exists)
	return exists > 0, err
}

func (s *Store) CreateFolder(input FolderInput) (Folder, error) {
	if input.ParentID != nil && *input.ParentID != "" && input.ParentEndpointID != nil && *input.ParentEndpointID != "" {
		return Folder{}, errors.New("folder may have only one parent")
	}
	if input.ParentID != nil && *input.ParentID != "" {
		var exists int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM mock_folders WHERE project_id=? AND id=?`, s.projectID, *input.ParentID).Scan(&exists); err != nil {
			return Folder{}, err
		}
		if exists == 0 {
			return Folder{}, sql.ErrNoRows
		}
	} else {
		input.ParentID = nil
	}
	if input.ParentEndpointID != nil && *input.ParentEndpointID != "" {
		var exists int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM mock_endpoints WHERE project_id=? AND id=?`, s.projectID, *input.ParentEndpointID).Scan(&exists); err != nil {
			return Folder{}, err
		}
		if exists == 0 {
			return Folder{}, sql.ErrNoRows
		}
	} else {
		input.ParentEndpointID = nil
	}
	now, id := nowString(), uuid.NewString()
	if _, err := s.db.Exec(`INSERT INTO mock_folders(project_id,id,parent_id,parent_endpoint_id,name,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, s.projectID, id, input.ParentID, input.ParentEndpointID, input.Name, now, now); err != nil {
		return Folder{}, err
	}
	return Folder{ID: id, ParentID: input.ParentID, ParentEndpointID: input.ParentEndpointID, Name: input.Name, CreatedAt: mustTime(now), UpdatedAt: mustTime(now)}, nil
}

func (s *Store) FolderCanContainEndpoints(id string) (bool, error) {
	exists, err := s.FolderExists(id)
	if err != nil || !exists {
		return false, err
	}
	ownerID, err := s.FolderResponseOwner(id)
	return err == nil && ownerID == nil, err
}

func (s *Store) FolderBelongsToEndpoint(folderID, endpointID string) (bool, error) {
	ownerID, err := s.FolderResponseOwner(folderID)
	return err == nil && ownerID != nil && *ownerID == endpointID, err
}

func (s *Store) FolderResponseOwner(folderID string) (*string, error) {
	return s.folderResponseOwner(s.db, folderID)
}

type queryRower interface {
	QueryRow(string, ...any) *sql.Row
}

func (s *Store) folderResponseOwner(query queryRower, folderID string) (*string, error) {
	var ownerID sql.NullString
	err := query.QueryRow(`WITH RECURSIVE ancestors(id,parent_id,parent_endpoint_id) AS (
		SELECT id,parent_id,parent_endpoint_id FROM mock_folders WHERE project_id=? AND id=?
		UNION ALL
		SELECT f.id,f.parent_id,f.parent_endpoint_id FROM mock_folders f JOIN ancestors a ON f.id=a.parent_id WHERE f.project_id=?
	) SELECT parent_endpoint_id FROM ancestors WHERE parent_endpoint_id IS NOT NULL LIMIT 1`, s.projectID, folderID, s.projectID).Scan(&ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if ownerID.Valid {
		return &ownerID.String, nil
	}
	return nil, nil
}

func (s *Store) RenameFolder(id, name string) (bool, error) {
	result, err := s.db.Exec(`UPDATE mock_folders SET name=?,updated_at=? WHERE id=? AND project_id=?`, name, nowString(), id, s.projectID)
	return affected(result, err)
}

func (s *Store) DeleteFolder(id string) (bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	var parentID, parentEndpointID sql.NullString
	if err := tx.QueryRow(`SELECT parent_id,parent_endpoint_id FROM mock_folders WHERE project_id=? AND id=?`, s.projectID, id).Scan(&parentID, &parentEndpointID); errors.Is(err, sql.ErrNoRows) {
		tx.Rollback()
		return false, nil
	} else if err != nil {
		tx.Rollback()
		return false, err
	}
	var promotedFolderParent, promotedEndpointParent, endpointFolderID any
	if parentID.Valid {
		promotedFolderParent = parentID.String
		endpointFolderID = parentID.String
		ownerID, err := s.folderResponseOwner(tx, parentID.String)
		if err != nil {
			tx.Rollback()
			return false, err
		}
		if ownerID != nil {
			if _, err := tx.Exec(`UPDATE mock_variants SET folder_id=? WHERE folder_id=? AND project_id=?`, parentID.String, id, s.projectID); err != nil {
				tx.Rollback()
				return false, err
			}
		}
	} else if parentEndpointID.Valid {
		promotedEndpointParent = parentEndpointID.String
		var parentFolderID sql.NullString
		if err := tx.QueryRow(`SELECT folder_id FROM mock_endpoints WHERE project_id=? AND id=?`, s.projectID, parentEndpointID.String).Scan(&parentFolderID); err != nil {
			tx.Rollback()
			return false, err
		}
		if parentFolderID.Valid {
			endpointFolderID = parentFolderID.String
		}
	}
	if _, err := tx.Exec(`UPDATE mock_endpoints SET folder_id=? WHERE folder_id=? AND project_id=?`, endpointFolderID, id, s.projectID); err != nil {
		tx.Rollback()
		return false, err
	}
	if _, err := tx.Exec(`UPDATE mock_folders SET parent_id=?,parent_endpoint_id=?,updated_at=? WHERE parent_id=? AND project_id=?`, promotedFolderParent, promotedEndpointParent, nowString(), id, s.projectID); err != nil {
		tx.Rollback()
		return false, err
	}
	result, err := tx.Exec(`DELETE FROM mock_folders WHERE project_id=? AND id=?`, s.projectID, id)
	if err != nil {
		tx.Rollback()
		return false, err
	}
	deleted, err := affected(result, nil)
	if err != nil {
		tx.Rollback()
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return deleted, nil
}

func (s *Store) ManagementTree() (ManagementTree, error) {
	folders, err := s.ListFolders()
	if err != nil {
		return ManagementTree{}, err
	}
	endpoints, err := s.ListEndpoints("", "", "")
	if err != nil {
		return ManagementTree{}, err
	}
	tree := ManagementTree{Folders: folders, Endpoints: make([]TreeEndpoint, 0, len(endpoints))}
	for _, endpoint := range endpoints {
		variants, err := s.listVariants(endpoint.ID)
		if err != nil {
			return ManagementTree{}, err
		}
		nodes := make([]TreeVariant, 0, len(variants))
		for _, variant := range variants {
			nodes = append(nodes, TreeVariant{ID: variant.ID, Name: variant.Name, Enabled: variant.Enabled, Position: variant.Position, FolderID: variant.FolderID})
		}
		tree.Endpoints = append(tree.Endpoints, TreeEndpoint{ID: endpoint.ID, Name: endpoint.Name, Method: endpoint.Method, Path: endpoint.Path, Enabled: endpoint.Enabled, FolderID: endpoint.FolderID, Variants: nodes})
	}
	return tree, nil
}

// MoveTreeNode changes a node's parent while preserving the separation between
// API folders and API-owned response groups.
func (s *Store) MoveTreeNode(input TreeMoveInput) (bool, error) {
	if input.ID == "" || (input.ParentType != "root" && input.ParentID == "") {
		return false, errors.New("invalid tree move")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	switch input.Type {
	case "endpoint":
		var exists int
		var current sql.NullString
		if err := tx.QueryRow(`SELECT folder_id FROM mock_endpoints WHERE project_id=? AND id=?`, s.projectID, input.ID).Scan(&current); err != nil {
			return false, err
		}
		if input.ParentType == "root" {
			if !current.Valid {
				return false, nil
			}
			_, err = tx.Exec(`UPDATE mock_endpoints SET folder_id=NULL,updated_at=? WHERE id=? AND project_id=?`, nowString(), input.ID, s.projectID)
		} else if input.ParentType == "folder" {
			var owner *string
			owner, err = s.folderResponseOwner(tx, input.ParentID)
			if err != nil {
				return false, err
			}
			if owner != nil {
				return false, errors.New("invalid tree move")
			}
			if current.Valid && current.String == input.ParentID {
				return false, nil
			}
			if err = tx.QueryRow(`SELECT COUNT(*) FROM mock_folders WHERE project_id=? AND id=?`, s.projectID, input.ParentID).Scan(&exists); err != nil {
				return false, err
			}
			if exists == 0 {
				return false, sql.ErrNoRows
			}
			_, err = tx.Exec(`UPDATE mock_endpoints SET folder_id=?,updated_at=? WHERE id=? AND project_id=?`, input.ParentID, nowString(), input.ID, s.projectID)
		} else {
			return false, errors.New("invalid tree move")
		}
	case "folder":
		var sourceParent, sourceEndpoint sql.NullString
		if err := tx.QueryRow(`SELECT parent_id,parent_endpoint_id FROM mock_folders WHERE project_id=? AND id=?`, s.projectID, input.ID).Scan(&sourceParent, &sourceEndpoint); err != nil {
			return false, err
		}
		sourceOwner, err := s.folderResponseOwner(tx, input.ID)
		if err != nil {
			return false, err
		}
		var destinationOwner *string
		switch input.ParentType {
		case "root":
		case "folder":
			if input.ParentID == input.ID {
				return false, errors.New("invalid tree move")
			}
			var exists int
			if err := tx.QueryRow(`SELECT COUNT(*) FROM mock_folders WHERE project_id=? AND id=?`, s.projectID, input.ParentID).Scan(&exists); err != nil {
				return false, err
			}
			if exists == 0 {
				return false, sql.ErrNoRows
			}
			var descendant int
			if err := tx.QueryRow(`WITH RECURSIVE descendants(id) AS (SELECT id FROM mock_folders WHERE project_id=?1 AND parent_id=? UNION ALL SELECT f.id FROM mock_folders f JOIN descendants d ON f.parent_id=d.id WHERE f.project_id=?1) SELECT COUNT(*) FROM descendants WHERE id=?`, s.projectID, input.ID, input.ParentID).Scan(&descendant); err != nil {
				return false, err
			}
			if descendant > 0 {
				return false, errors.New("invalid tree move")
			}
			destinationOwner, err = s.folderResponseOwner(tx, input.ParentID)
			if err != nil {
				return false, err
			}
		case "endpoint":
			var exists, nestedEndpoints int
			if err := tx.QueryRow(`SELECT COUNT(*) FROM mock_endpoints WHERE project_id=? AND id=?`, s.projectID, input.ParentID).Scan(&exists); err != nil {
				return false, err
			}
			if exists == 0 {
				return false, sql.ErrNoRows
			}
			if err := tx.QueryRow(`WITH RECURSIVE descendants(id) AS (SELECT id FROM mock_folders WHERE project_id=?1 AND id=? UNION ALL SELECT f.id FROM mock_folders f JOIN descendants d ON f.parent_id=d.id WHERE f.project_id=?1) SELECT COUNT(*) FROM mock_endpoints e JOIN descendants d ON e.folder_id=d.id WHERE e.project_id=?1`, s.projectID, input.ID).Scan(&nestedEndpoints); err != nil {
				return false, err
			}
			if nestedEndpoints > 0 {
				return false, errors.New("invalid tree move")
			}
			destinationOwner = &input.ParentID
		default:
			return false, errors.New("invalid tree move")
		}
		if (sourceOwner == nil) != (destinationOwner == nil) || (sourceOwner != nil && destinationOwner != nil && *sourceOwner != *destinationOwner) {
			return false, errors.New("invalid tree move")
		}
		if input.ParentType == "root" {
			if !sourceParent.Valid && !sourceEndpoint.Valid {
				return false, nil
			}
			_, err = tx.Exec(`UPDATE mock_folders SET parent_id=NULL,parent_endpoint_id=NULL,updated_at=? WHERE id=? AND project_id=?`, nowString(), input.ID, s.projectID)
		} else if input.ParentType == "folder" {
			if sourceParent.Valid && sourceParent.String == input.ParentID {
				return false, nil
			}
			_, err = tx.Exec(`UPDATE mock_folders SET parent_id=?,parent_endpoint_id=NULL,updated_at=? WHERE id=? AND project_id=?`, input.ParentID, nowString(), input.ID, s.projectID)
		} else {
			if sourceEndpoint.Valid && sourceEndpoint.String == input.ParentID {
				return false, nil
			}
			_, err = tx.Exec(`UPDATE mock_folders SET parent_id=NULL,parent_endpoint_id=?,updated_at=? WHERE id=? AND project_id=?`, input.ParentID, nowString(), input.ID, s.projectID)
		}
	case "variant":
		if input.EndpointID == "" {
			return false, errors.New("invalid tree move")
		}
		var currentFolder sql.NullString
		var actualEndpoint string
		if err := tx.QueryRow(`SELECT endpoint_id,folder_id FROM mock_variants WHERE project_id=? AND endpoint_id=? AND id=?`, s.projectID, input.EndpointID, input.ID).Scan(&actualEndpoint, &currentFolder); err != nil {
			return false, err
		}
		var destinationFolder any
		switch input.ParentType {
		case "endpoint":
			if input.ParentID != actualEndpoint {
				return false, errors.New("invalid tree move")
			}
		case "folder":
			owner, err := s.folderResponseOwner(tx, input.ParentID)
			if err != nil {
				return false, err
			}
			if owner == nil || *owner != actualEndpoint {
				return false, errors.New("invalid tree move")
			}
			var folderExists int
			if err := tx.QueryRow(`SELECT COUNT(*) FROM mock_folders WHERE project_id=? AND id=?`, s.projectID, input.ParentID).Scan(&folderExists); err != nil {
				return false, err
			}
			if folderExists == 0 {
				return false, sql.ErrNoRows
			}
			destinationFolder = input.ParentID
		default:
			return false, errors.New("invalid tree move")
		}
		if input.ParentType == "endpoint" && !currentFolder.Valid {
			return false, nil
		}
		if input.ParentType == "folder" && currentFolder.Valid && currentFolder.String == input.ParentID {
			return false, nil
		}
		_, err = tx.Exec(`UPDATE mock_variants SET folder_id=?,updated_at=? WHERE endpoint_id=? AND id=? AND project_id=?`, destinationFolder, nowString(), actualEndpoint, input.ID, s.projectID)
	default:
		return false, errors.New("invalid tree move")
	}
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

type endpointScanner interface{ Scan(...any) error }

func scanEndpoint(row endpointScanner) (Endpoint, error) {
	var item Endpoint
	var enabled int
	var folderID sql.NullString
	var created, updated string
	err := row.Scan(&item.ID, &item.Name, &item.Description, &enabled, &item.Method, &item.Path, &folderID, &created, &updated, &item.VariantCount, &item.EnabledVariantCount)
	item.Enabled = enabled != 0
	if folderID.Valid {
		item.FolderID = &folderID.String
	}
	item.CreatedAt, _ = parseTime(created)
	item.UpdatedAt, _ = parseTime(updated)
	return item, err
}

func (s *Store) GetEndpoint(id string) (EndpointDetail, bool, error) {
	var item EndpointDetail
	var enabled int
	var folderID sql.NullString
	var created, updated string
	err := s.db.QueryRow(`SELECT id,name,description,enabled,method,path,folder_id,created_at,updated_at FROM mock_endpoints WHERE project_id=? AND id=?`, s.projectID, id).Scan(&item.ID, &item.Name, &item.Description, &enabled, &item.Method, &item.Path, &folderID, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return item, false, nil
	}
	if err != nil {
		return item, false, err
	}
	item.Enabled, item.CreatedAt, item.UpdatedAt = enabled != 0, mustTime(created), mustTime(updated)
	if folderID.Valid {
		item.FolderID = &folderID.String
	}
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
	var folderID sql.NullString
	err := s.db.QueryRow(`SELECT id,endpoint_id,name,enabled,position,data,created_at,updated_at,folder_id FROM mock_variants WHERE project_id=? AND endpoint_id=? AND id=?`, s.projectID, endpointID, variantID).Scan(&item.ID, &item.EndpointID, &name, &enabled, &item.Position, &data, &created, &updated, &folderID)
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
	if folderID.Valid {
		item.FolderID = &folderID.String
	}
	return item, true, nil
}

func (s *Store) CreateEndpoint(input EndpointInput) (Endpoint, error) {
	now, id := nowString(), uuid.NewString()
	_, err := s.db.Exec(`INSERT INTO mock_endpoints(project_id,id,name,description,enabled,method,path,folder_id,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?)`, s.projectID, id, input.Name, input.Description, input.Enabled, input.Method, input.Path, nullableID(input.FolderID), now, now)
	if err != nil {
		return Endpoint{}, err
	}
	return Endpoint{ID: id, Name: input.Name, Description: input.Description, Enabled: input.Enabled, Method: input.Method, Path: input.Path, FolderID: input.FolderID, CreatedAt: mustTime(now), UpdatedAt: mustTime(now)}, nil
}

func (s *Store) CopyEndpoint(sourceID, name string) (Endpoint, bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return Endpoint{}, false, err
	}
	defer tx.Rollback()

	var source Endpoint
	var enabled int
	var folderID sql.NullString
	if err := tx.QueryRow(`SELECT name,description,enabled,method,path,folder_id FROM mock_endpoints WHERE project_id=? AND id=?`, s.projectID, sourceID).
		Scan(&source.Name, &source.Description, &enabled, &source.Method, &source.Path, &folderID); errors.Is(err, sql.ErrNoRows) {
		return Endpoint{}, false, nil
	} else if err != nil {
		return Endpoint{}, false, err
	}
	source.Enabled = enabled != 0
	if folderID.Valid {
		source.FolderID = &folderID.String
	}

	path, err := uniqueCopiedEndpointPath(tx, s.projectID, source.Method, source.Path)
	if err != nil {
		return Endpoint{}, false, err
	}
	now, endpointID := nowString(), uuid.NewString()
	if _, err := tx.Exec(`INSERT INTO mock_endpoints(project_id,id,name,description,enabled,method,path,folder_id,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		s.projectID, endpointID, name, source.Description, source.Enabled, source.Method, path, nullableID(source.FolderID), now, now); err != nil {
		return Endpoint{}, false, err
	}

	type copiedFolder struct {
		id       string
		parentID sql.NullString
		name     string
	}
	folderRows, err := tx.Query(`WITH RECURSIVE child_folders(id,parent_id,name) AS (
		SELECT id,parent_id,name FROM mock_folders WHERE project_id=? AND parent_endpoint_id=?
		UNION ALL
		SELECT folder.id,folder.parent_id,folder.name FROM mock_folders folder
		JOIN child_folders parent ON folder.parent_id=parent.id WHERE folder.project_id=?
	) SELECT id,parent_id,name FROM child_folders`, s.projectID, sourceID, s.projectID)
	if err != nil {
		return Endpoint{}, false, err
	}
	folders := []copiedFolder{}
	for folderRows.Next() {
		var folder copiedFolder
		if err := folderRows.Scan(&folder.id, &folder.parentID, &folder.name); err != nil {
			folderRows.Close()
			return Endpoint{}, false, err
		}
		folders = append(folders, folder)
	}
	if err := folderRows.Err(); err != nil {
		folderRows.Close()
		return Endpoint{}, false, err
	}
	if err := folderRows.Close(); err != nil {
		return Endpoint{}, false, err
	}

	folderIDs := make(map[string]string, len(folders))
	pending := append([]copiedFolder(nil), folders...)
	for len(pending) > 0 {
		remaining := make([]copiedFolder, 0, len(pending))
		progress := false
		for _, folder := range pending {
			var parentID, parentEndpointID any
			if folder.parentID.Valid {
				parent, ok := folderIDs[folder.parentID.String]
				if !ok {
					remaining = append(remaining, folder)
					continue
				}
				parentID = parent
			} else {
				parentEndpointID = endpointID
			}
			id := uuid.NewString()
			if _, err := tx.Exec(`INSERT INTO mock_folders(project_id,id,parent_id,parent_endpoint_id,name,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`,
				s.projectID, id, parentID, parentEndpointID, folder.name, now, now); err != nil {
				return Endpoint{}, false, err
			}
			folderIDs[folder.id] = id
			progress = true
		}
		if !progress {
			return Endpoint{}, false, errors.New("could not copy endpoint response folders")
		}
		pending = remaining
	}

	variantRows, err := tx.Query(`SELECT name,enabled,position,data,folder_id FROM mock_variants WHERE project_id=? AND endpoint_id=? ORDER BY position ASC,rowid ASC`, s.projectID, sourceID)
	if err != nil {
		return Endpoint{}, false, err
	}
	type copiedVariant struct {
		input    VariantInput
		position int
	}
	variants := []copiedVariant{}
	for variantRows.Next() {
		var item copiedVariant
		var variantName, data string
		var variantEnabled int
		var variantFolderID sql.NullString
		if err := variantRows.Scan(&variantName, &variantEnabled, &item.position, &data, &variantFolderID); err != nil {
			variantRows.Close()
			return Endpoint{}, false, err
		}
		if err := decodeVariantData(data, &item.input); err != nil {
			variantRows.Close()
			return Endpoint{}, false, err
		}
		item.input.Name = variantName
		item.input.Enabled = variantEnabled != 0
		if variantFolderID.Valid {
			folderID, ok := folderIDs[variantFolderID.String]
			if !ok {
				variantRows.Close()
				return Endpoint{}, false, errors.New("could not copy endpoint response condition folder")
			}
			item.input.FolderID = &folderID
		}
		variants = append(variants, item)
	}
	if err := variantRows.Err(); err != nil {
		variantRows.Close()
		return Endpoint{}, false, err
	}
	if err := variantRows.Close(); err != nil {
		return Endpoint{}, false, err
	}
	for _, variant := range variants {
		if err := s.insertVariant(tx, endpointID, variant.input, variant.position, now, uuid.NewString()); err != nil {
			return Endpoint{}, false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Endpoint{}, false, err
	}
	enabledVariants := 0
	for _, variant := range variants {
		if variant.input.Enabled {
			enabledVariants++
		}
	}

	return Endpoint{
		ID: endpointID, Name: name, Description: source.Description, Enabled: source.Enabled,
		Method: source.Method, Path: path, FolderID: source.FolderID,
		VariantCount: len(variants), EnabledVariantCount: enabledVariants,
		CreatedAt: mustTime(now), UpdatedAt: mustTime(now),
	}, true, nil
}

func uniqueCopiedEndpointPath(tx *sql.Tx, projectID, method, sourcePath string) (string, error) {
	for index := 1; index <= 10000; index++ {
		suffix := "-copy"
		if index > 1 {
			suffix = fmt.Sprintf("-copy-%d", index)
		}
		base := []rune(sourcePath)
		maxBaseLength := 500 - len([]rune(suffix))
		if len(base) > maxBaseLength {
			base = base[:maxBaseLength]
		}
		path := normalizeEndpointPath(string(base) + suffix)
		var exists int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM mock_endpoints WHERE project_id=? AND method=? AND path=?`, projectID, method, path).Scan(&exists); err != nil {
			return "", err
		}
		if exists == 0 {
			return path, nil
		}
	}
	return "", errors.New("could not generate a unique endpoint path")
}

func (s *Store) UpdateEndpoint(id string, input EndpointInput) (Endpoint, bool, error) {
	var created string
	var currentFolderID sql.NullString
	if err := s.db.QueryRow(`SELECT created_at,folder_id FROM mock_endpoints WHERE project_id=? AND id=?`, s.projectID, id).Scan(&created, &currentFolderID); errors.Is(err, sql.ErrNoRows) {
		return Endpoint{}, false, nil
	} else if err != nil {
		return Endpoint{}, false, err
	}
	folderID := input.FolderID
	if folderID == nil && currentFolderID.Valid {
		folderID = &currentFolderID.String
	}
	now := nowString()
	if _, err := s.db.Exec(`UPDATE mock_endpoints SET name=?,description=?,enabled=?,method=?,path=?,folder_id=?,updated_at=? WHERE id=? AND project_id=?`, input.Name, input.Description, input.Enabled, input.Method, input.Path, nullableID(folderID), now, id, s.projectID); err != nil {
		return Endpoint{}, true, err
	}
	var total, enabled int
	_ = s.db.QueryRow(`SELECT COUNT(*),COALESCE(SUM(enabled),0) FROM mock_variants WHERE project_id=? AND endpoint_id=?`, s.projectID, id).Scan(&total, &enabled)
	return Endpoint{ID: id, Name: input.Name, Description: input.Description, Enabled: input.Enabled, Method: input.Method, Path: input.Path, FolderID: folderID, VariantCount: total, EnabledVariantCount: enabled, CreatedAt: mustTime(created), UpdatedAt: mustTime(now)}, true, nil
}

func nullableID(id *string) any {
	if id == nil || *id == "" || *id == "root" {
		return nil
	}
	return *id
}

func (s *Store) SetEndpointEnabled(id string, enabled bool) (bool, error) {
	result, err := s.db.Exec(`UPDATE mock_endpoints SET enabled=?,updated_at=? WHERE id=? AND project_id=?`, enabled, nowString(), id, s.projectID)
	return affected(result, err)
}

func (s *Store) DeleteEndpoint(id string) (bool, error) {
	result, err := s.db.Exec(`DELETE FROM mock_endpoints WHERE project_id=? AND id=?`, s.projectID, id)
	return affected(result, err)
}

func (s *Store) DeleteEndpoints(ids []string) (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		if _, err := tx.Exec(`DELETE FROM mock_endpoints WHERE project_id=? AND id=?`, s.projectID, id); err != nil {
			tx.Rollback()
			return 0, err
		}
	}
	return len(ids), tx.Commit()
}

func (s *Store) CreateVariant(endpointID string, input VariantInput) (Variant, bool, error) {
	var exists int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM mock_endpoints WHERE project_id=? AND id=?`, s.projectID, endpointID).Scan(&exists); err != nil || exists == 0 {
		return Variant{}, false, err
	}
	var position int
	if err := s.db.QueryRow(`SELECT COALESCE(MAX(position),-1)+1 FROM mock_variants WHERE project_id=? AND endpoint_id=?`, s.projectID, endpointID).Scan(&position); err != nil {
		return Variant{}, true, err
	}
	now, id := nowString(), uuid.NewString()
	if err := s.insertVariant(s.db, endpointID, input, position, now, id); err != nil {
		return Variant{}, true, err
	}
	return Variant{VariantInput: input, ID: id, EndpointID: endpointID, Position: position, CreatedAt: mustTime(now), UpdatedAt: mustTime(now)}, true, nil
}

func (s *Store) CopyVariant(endpointID, sourceID, name string) (Variant, bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return Variant{}, false, err
	}
	defer tx.Rollback()

	var source Variant
	var data string
	var enabled int
	var folderID sql.NullString
	if err := tx.QueryRow(`SELECT enabled,position,data,folder_id FROM mock_variants WHERE project_id=? AND endpoint_id=? AND id=?`, s.projectID, endpointID, sourceID).
		Scan(&enabled, &source.Position, &data, &folderID); errors.Is(err, sql.ErrNoRows) {
		return Variant{}, false, nil
	} else if err != nil {
		return Variant{}, false, err
	}
	if err := decodeVariantData(data, &source.VariantInput); err != nil {
		return Variant{}, false, err
	}
	source.VariantInput.Name = name
	source.Enabled = enabled != 0
	source.EndpointID = endpointID
	if folderID.Valid {
		source.FolderID = &folderID.String
	}

	position := source.Position + 1
	if _, err := tx.Exec(`UPDATE mock_variants SET position=position+1 WHERE project_id=? AND endpoint_id=? AND position>?`, s.projectID, endpointID, source.Position); err != nil {
		return Variant{}, false, err
	}
	now, id := nowString(), uuid.NewString()
	if err := s.insertVariant(tx, endpointID, source.VariantInput, position, now, id); err != nil {
		return Variant{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return Variant{}, false, err
	}
	return Variant{VariantInput: source.VariantInput, ID: id, EndpointID: endpointID, Position: position, CreatedAt: mustTime(now), UpdatedAt: mustTime(now)}, true, nil
}

func (s *Store) UpdateVariant(endpointID, variantID string, input VariantInput) (Variant, bool, error) {
	old, ok, err := s.GetVariant(endpointID, variantID)
	if err != nil || !ok {
		return old, ok, err
	}
	if input.FolderID == nil {
		input.FolderID = old.FolderID
	}
	data, err := encodeVariantData(input)
	if err != nil {
		return old, true, err
	}
	now := nowString()
	_, err = s.db.Exec(`UPDATE mock_variants SET name=?,enabled=?,data=?,folder_id=?,updated_at=? WHERE endpoint_id=? AND id=? AND project_id=?`, input.Name, input.Enabled, data, nullableID(input.FolderID), now, endpointID, variantID, s.projectID)
	if err != nil {
		return old, true, err
	}
	old.VariantInput, old.UpdatedAt = input, mustTime(now)
	return old, true, nil
}

func (s *Store) SetVariantEnabled(endpointID, variantID string, enabled bool) (bool, error) {
	result, err := s.db.Exec(`UPDATE mock_variants SET enabled=?,updated_at=? WHERE endpoint_id=? AND id=? AND project_id=?`, enabled, nowString(), endpointID, variantID, s.projectID)
	return affected(result, err)
}

func (s *Store) DeleteVariant(endpointID, variantID string) (bool, error) {
	result, err := s.db.Exec(`DELETE FROM mock_variants WHERE project_id=? AND endpoint_id=? AND id=?`, s.projectID, endpointID, variantID)
	return affected(result, err)
}

func (s *Store) ReorderVariants(endpointID string, ids []string) (bool, error) {
	rows, err := s.db.Query(`SELECT id FROM mock_variants WHERE project_id=? AND endpoint_id=? ORDER BY position,rowid`, s.projectID, endpointID)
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
		if _, err := tx.Exec(`UPDATE mock_variants SET position=? WHERE endpoint_id=? AND id=? AND project_id=?`, i, endpointID, id, s.projectID); err != nil {
			tx.Rollback()
			return false, err
		}
	}
	return true, tx.Commit()
}

func (s *Store) ExportEndpoints() ([]EndpointBundle, error) {
	folders, err := s.ListFolders()
	if err != nil {
		return nil, err
	}
	folderByID := make(map[string]Folder, len(folders))
	for _, folder := range folders {
		folderByID[folder.ID] = folder
	}
	rows, err := s.db.Query(`SELECT id,name,description,enabled,method,path,folder_id FROM mock_endpoints WHERE project_id=? ORDER BY rowid`, s.projectID)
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
		var folderID sql.NullString
		if err := rows.Scan(&id, &bundle.Name, &bundle.Description, &enabled, &bundle.Method, &bundle.Path, &folderID); err != nil {
			rows.Close()
			return nil, err
		}
		bundle.Enabled = enabled != 0
		if folderID.Valid {
			bundle.FolderPath = folderPath(folderID.String, folderByID)
		}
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
			input := variant.VariantInput
			input.FolderID = nil
			bundle.Variants = append(bundle.Variants, input)
		}
		result = append(result, bundle)
	}
	return result, rows.Err()
}

func (s *Store) ImportEndpoints(bundles []EndpointBundle) error {
	return s.ImportEndpointsInFolder(bundles, nil)
}

func (s *Store) ImportEndpointsInFolder(bundles []EndpointBundle, folderID *string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	now := nowString()
	for _, bundle := range bundles {
		id := uuid.NewString()
		assignedFolderID := nullableID(folderID)
		if len(bundle.FolderPath) > 0 {
			pathID, err := s.ensureFolderPath(tx, bundle.FolderPath, now)
			if err != nil {
				tx.Rollback()
				return err
			}
			assignedFolderID = pathID
		}
		if _, err := tx.Exec(`INSERT INTO mock_endpoints(project_id,id,name,description,enabled,method,path,folder_id,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?)`, s.projectID, id, bundle.Name, bundle.Description, bundle.Enabled, bundle.Method, bundle.Path, assignedFolderID, now, now); err != nil {
			tx.Rollback()
			return err
		}
		for position, input := range bundle.Variants {
			input.FolderID = nil
			if err := s.insertVariant(tx, id, input, position, now, uuid.NewString()); err != nil {
				tx.Rollback()
				return err
			}
		}
	}
	return tx.Commit()
}

func folderPath(id string, folders map[string]Folder) []string {
	path := []string{}
	for id != "" {
		folder, ok := folders[id]
		if !ok {
			break
		}
		path = append(path, folder.Name)
		if folder.ParentID == nil {
			break
		}
		id = *folder.ParentID
	}
	for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
		path[left], path[right] = path[right], path[left]
	}
	return path
}

func (s *Store) ensureFolderPath(tx *sql.Tx, names []string, now string) (string, error) {
	var parentID *string
	for _, name := range names {
		var id string
		var err error
		if parentID == nil {
			err = tx.QueryRow(`SELECT id FROM mock_folders WHERE project_id=? AND parent_id IS NULL AND name=? ORDER BY rowid LIMIT 1`, s.projectID, name).Scan(&id)
		} else {
			err = tx.QueryRow(`SELECT id FROM mock_folders WHERE project_id=? AND parent_id=? AND name=? ORDER BY rowid LIMIT 1`, s.projectID, *parentID, name).Scan(&id)
		}
		if errors.Is(err, sql.ErrNoRows) {
			id = uuid.NewString()
			if _, err := tx.Exec(`INSERT INTO mock_folders(project_id,id,parent_id,name,created_at,updated_at) VALUES(?,?,?,?,?,?)`, s.projectID, id, parentID, name, now, now); err != nil {
				return "", err
			}
		} else if err != nil {
			return "", err
		}
		parentID = &id
	}
	if parentID == nil {
		return "", nil
	}
	return *parentID, nil
}

func (s *Store) FindMatch(request MatchRequest) (*MatchResult, error) {
	rows, err := s.db.Query(`SELECT id,name,description,enabled,method,path,created_at,updated_at FROM mock_endpoints WHERE project_id=? AND enabled=1 AND method IN (?, 'ANY') ORDER BY rowid ASC`, s.projectID, strings.ToUpper(request.Method))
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

func (s *Store) AddRequestLog(log RequestLog, detailsValues ...RequestLogDetails) error {
	var details RequestLogDetails
	if len(detailsValues) > 0 {
		details = detailsValues[0]
	}
	detailJSON, err := json.Marshal(details)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO request_logs(project_id,id,method,path,status,matched_rule_id,matched_rule_name,duration_ms,created_at,details) VALUES(?,?,?,?,?,?,?,?,?,?)`, s.projectID, uuid.NewString(), log.Method, log.Path, log.Status, log.MatchedRuleID, log.MatchedRuleName, log.DurationMs, nowString(), string(detailJSON))
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`DELETE FROM request_logs WHERE project_id=?1 AND id IN (SELECT id FROM request_logs WHERE project_id=?1 ORDER BY created_at DESC LIMIT -1 OFFSET 5000)`, s.projectID)
	return err
}

func (s *Store) ListRequestLogs(search, method, status string, page, limit int) (map[string]any, error) {
	where, args := []string{"project_id=?"}, []any{s.projectID}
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

func (s *Store) GetRequestLogDetail(id string) (RequestLogDetail, error) {
	var detail RequestLogDetail
	var matchedID, matchedName sql.NullString
	var created, rawDetails string
	err := s.db.QueryRow(`SELECT id,method,path,status,matched_rule_id,matched_rule_name,duration_ms,created_at,details FROM request_logs WHERE project_id=? AND id=?`, s.projectID, id).Scan(
		&detail.ID,
		&detail.Method,
		&detail.Path,
		&detail.Status,
		&matchedID,
		&matchedName,
		&detail.DurationMs,
		&created,
		&rawDetails,
	)
	if err != nil {
		return detail, err
	}
	if matchedID.Valid {
		detail.MatchedRuleID = &matchedID.String
	}
	if matchedName.Valid {
		detail.MatchedRuleName = &matchedName.String
	}
	detail.CreatedAt = mustTime(created)
	if err := json.Unmarshal([]byte(rawDetails), &detail.Details); err != nil {
		return RequestLogDetail{}, err
	}
	if detail.Details.RequestHeaders == nil {
		detail.Details.RequestHeaders = map[string][]string{}
	}
	if detail.Details.ResponseHeaders == nil {
		detail.Details.ResponseHeaders = map[string][]string{}
	}
	return detail, nil
}

func (s *Store) ClearRequestLogs() error {
	_, err := s.db.Exec(`DELETE FROM request_logs WHERE project_id=?`, s.projectID)
	return err
}

func (s *Store) Dashboard() (Dashboard, error) {
	var result Dashboard
	if err := s.db.QueryRow(`SELECT COUNT(*),COALESCE(SUM(enabled),0) FROM mock_endpoints WHERE project_id=?`, s.projectID).Scan(&result.Endpoints, &result.EnabledEndpoints); err != nil {
		return result, err
	}
	if err := s.db.QueryRow(`SELECT COUNT(*),COALESCE(SUM(enabled),0) FROM mock_variants WHERE project_id=?`, s.projectID).Scan(&result.Variants, &result.EnabledVariants); err != nil {
		return result, err
	}
	if err := s.db.QueryRow(`SELECT COUNT(*),COALESCE(SUM(CASE WHEN status>=400 THEN 1 ELSE 0 END),0) FROM request_logs WHERE project_id=?`, s.projectID).Scan(&result.Requests, &result.Errors); err != nil {
		return result, err
	}
	data, err := s.requestLogRows(`SELECT id,method,path,status,matched_rule_id,matched_rule_name,duration_ms,created_at FROM request_logs WHERE project_id=? ORDER BY created_at DESC LIMIT 8`)
	result.Recent = data
	return result, err
}

func (s *Store) requestLogRows(query string) ([]RequestLog, error) {
	rows, err := s.db.Query(query, s.projectID)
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
	rows, err := s.db.Query(`SELECT id,endpoint_id,name,enabled,position,data,created_at,updated_at,folder_id FROM mock_variants WHERE project_id=? AND endpoint_id=? ORDER BY position ASC,rowid ASC`, s.projectID, endpointID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Variant{}
	for rows.Next() {
		var item Variant
		var enabled int
		var name, data, created, updated string
		var folderID sql.NullString
		if err := rows.Scan(&item.ID, &item.EndpointID, &name, &enabled, &item.Position, &data, &created, &updated, &folderID); err != nil {
			return nil, err
		}
		item.CreatedAt, item.UpdatedAt = mustTime(created), mustTime(updated)
		if err := decodeVariantData(data, &item.VariantInput); err != nil {
			return nil, err
		}
		item.VariantInput.Name = name
		item.Enabled = enabled != 0
		if folderID.Valid {
			item.FolderID = &folderID.String
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

type execer interface {
	Exec(string, ...any) (sql.Result, error)
}

func (s *Store) insertVariant(ex execer, endpointID string, input VariantInput, position int, now, id string) error {
	data, err := encodeVariantData(input)
	if err != nil {
		return err
	}
	_, err = ex.Exec(`INSERT INTO mock_variants(project_id,id,endpoint_id,name,enabled,position,data,created_at,updated_at,folder_id) VALUES(?,?,?,?,?,?,?,?,?,?)`, s.projectID, id, endpointID, input.Name, input.Enabled, position, data, now, now, nullableID(input.FolderID))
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
