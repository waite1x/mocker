package mockapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

type Project struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (s *Store) initProjects() error {
	if _, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS mock_projects (
 id TEXT PRIMARY KEY, name TEXT NOT NULL, original INTEGER NOT NULL DEFAULT 0)`); err != nil {
		return err
	}
	_, err := s.db.Exec(`INSERT INTO mock_projects(id,name,original)
 SELECT ?, 'Default project', 1 WHERE NOT EXISTS (SELECT 1 FROM mock_projects)`, newProjectID())
	if err != nil {
		return err
	}
	if err = s.db.QueryRow("SELECT id FROM mock_projects WHERE original=1 ORDER BY rowid LIMIT 1").Scan(&s.projectID); errors.Is(err, sql.ErrNoRows) {
		if err = s.db.QueryRow("SELECT id FROM mock_projects ORDER BY rowid LIMIT 1").Scan(&s.projectID); err != nil {
			return err
		}
		if _, err = s.db.Exec("UPDATE mock_projects SET original=CASE WHEN id=? THEN 1 ELSE 0 END", s.projectID); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if err := s.migrateProjectColumns(); err != nil {
		return err
	}
	return s.initHttpData()
}

func (s *Store) migrateProjectColumns() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, table := range []string{"mock_endpoints", "mock_folders", "mock_variants", "request_logs"} {
		var count int
		if err = tx.QueryRow("SELECT COUNT(*) FROM pragma_table_info(?) WHERE name='project_id'", table).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			if _, err = tx.Exec("ALTER TABLE " + table + " ADD COLUMN project_id TEXT NOT NULL DEFAULT ''"); err != nil {
				return err
			}
		}
		if _, err = tx.Exec("UPDATE "+table+" SET project_id=? WHERE project_id=''", s.projectID); err != nil {
			return err
		}
	}
	if _, err = tx.Exec("DROP INDEX IF EXISTS idx_mock_endpoint_project_method_path"); err != nil {
		return err
	}
	if _, err = tx.Exec("CREATE INDEX IF NOT EXISTS idx_mock_endpoints_project ON mock_endpoints(project_id,created_at)"); err != nil {
		return err
	}
	if _, err = tx.Exec("CREATE INDEX IF NOT EXISTS idx_mock_folders_project ON mock_folders(project_id,parent_id,name)"); err != nil {
		return err
	}
	if _, err = tx.Exec("CREATE INDEX IF NOT EXISTS idx_mock_variants_project ON mock_variants(project_id,endpoint_id,position)"); err != nil {
		return err
	}
	if _, err = tx.Exec("CREATE INDEX IF NOT EXISTS idx_request_logs_project ON request_logs(project_id,created_at DESC)"); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if err := s.migrateDuplicateEndpointPaths(); err != nil {
		return err
	}
	_, err = s.db.Exec("CREATE INDEX IF NOT EXISTS idx_mock_endpoints_method_path ON mock_endpoints(project_id,method,path)")
	return err
}

func (s *Store) migrateDuplicateEndpointPaths() error {
	var migrated int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version=6`).Scan(&migrated); err != nil {
		return err
	}
	if migrated > 0 {
		return nil
	}

	indexes, err := s.db.Query(`PRAGMA index_list(mock_endpoints)`)
	if err != nil {
		return err
	}
	hasTableUnique := false
	for indexes.Next() {
		var sequence, unique, partial int
		var name, origin string
		if err := indexes.Scan(&sequence, &name, &unique, &origin, &partial); err != nil {
			indexes.Close()
			return err
		}
		if unique != 0 && origin == "u" {
			hasTableUnique = true
		}
	}
	if err := indexes.Err(); err != nil {
		indexes.Close()
		return err
	}
	if err := indexes.Close(); err != nil {
		return err
	}

	if hasTableUnique {
		if _, err := s.db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
			return err
		}
		defer func() { _, _ = s.db.Exec(`PRAGMA foreign_keys=ON`) }()

		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		statements := []string{
			`CREATE TABLE mock_endpoints_new (id TEXT PRIMARY KEY, project_id TEXT NOT NULL DEFAULT '', name TEXT NOT NULL, description TEXT NOT NULL DEFAULT '', enabled INTEGER NOT NULL DEFAULT 1, method TEXT NOT NULL, path TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL, folder_id TEXT REFERENCES mock_folders(id) ON DELETE SET NULL)`,
			`INSERT INTO mock_endpoints_new(rowid,id,project_id,name,description,enabled,method,path,created_at,updated_at,folder_id) SELECT rowid,id,project_id,name,description,enabled,method,path,created_at,updated_at,folder_id FROM mock_endpoints`,
			`DROP TABLE mock_endpoints`,
			`ALTER TABLE mock_endpoints_new RENAME TO mock_endpoints`,
			`CREATE INDEX IF NOT EXISTS idx_mock_endpoints_order ON mock_endpoints(created_at ASC)`,
			`CREATE INDEX IF NOT EXISTS idx_mock_endpoints_folder ON mock_endpoints(folder_id,created_at)`,
			`CREATE INDEX IF NOT EXISTS idx_mock_endpoints_project ON mock_endpoints(project_id,created_at)`,
		}
		for _, statement := range statements {
			if _, err := tx.Exec(statement); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations(version,applied_at) VALUES(6,?)`, nowString()); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		return nil
	}

	_, err = s.db.Exec(`INSERT INTO schema_migrations(version,applied_at) VALUES(6,?)`, nowString())
	return err
}

func (s *Store) initHttpData() error {
	if _, err := s.db.Exec("CREATE TABLE IF NOT EXISTS http_project_data (project_id TEXT NOT NULL REFERENCES mock_projects(id) ON DELETE CASCADE,key TEXT NOT NULL,value TEXT NOT NULL,updated_at TEXT NOT NULL,PRIMARY KEY(project_id,key))"); err != nil {
		return err
	}
	_, err := s.db.Exec("CREATE TABLE IF NOT EXISTS app_settings (key TEXT PRIMARY KEY,value TEXT NOT NULL,updated_at TEXT NOT NULL)")
	return err
}
func (s *Store) ReadWorkspace(key string, destination any) error {
	_, err := s.LoadWorkspace(key, destination)
	return err
}

// WorkspaceSnapshot remembers the exact JSON read by an editor, including
// fields owned by another client and the distinction between absent and null.
type WorkspaceSnapshot struct {
	project, key, raw string
	found             bool
}

func (s *Store) LoadWorkspace(key string, destination any) (*WorkspaceSnapshot, error) {
	value, found, err := s.getHttpData(s.projectID, key)
	if err != nil {
		return nil, err
	}
	if found {
		if err := json.Unmarshal([]byte(value), destination); err != nil {
			return nil, err
		}
	}
	return &WorkspaceSnapshot{s.projectID, key, value, found}, nil
}

type WorkspaceEdit struct {
	Before *WorkspaceSnapshot
	After  any
}

var ErrWorkspaceChanged = errors.New("workspace changed in another client, refresh before saving")

// CommitWorkspace applies linked edits together or leaves all records intact.
func (s *Store) CommitWorkspace(edits ...WorkspaceEdit) error {
	values := make([]string, len(edits))
	for i, edit := range edits {
		if edit.Before == nil || edit.Before.project != s.projectID {
			return ErrWorkspaceChanged
		}
		raw, err := json.Marshal(edit.After)
		if err != nil {
			return err
		}
		if err := validateWorkspaceValue(edit.Before.key, string(raw)); err != nil {
			return err
		}
		values[i] = string(raw)
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, edit := range edits {
		prev := edit.Before
		var result sql.Result
		if prev.found {
			result, err = tx.Exec("UPDATE http_project_data SET value=?, updated_at=? WHERE project_id=? AND key=? AND value=?", values[i], nowString(), s.projectID, prev.key, prev.raw)
		} else {
			result, err = tx.Exec("INSERT INTO http_project_data(project_id,key,value,updated_at) VALUES(?,?,?,?) ON CONFLICT(project_id,key) DO NOTHING", s.projectID, prev.key, values[i], nowString())
		}
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrWorkspaceChanged
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	for i, edit := range edits {
		edit.Before.raw, edit.Before.found = values[i], true
	}
	return nil
}

func (s *Store) WriteWorkspace(key string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if err := validateWorkspaceValue(key, string(raw)); err != nil {
		return err
	}
	return s.putHttpData(s.projectID, key, string(raw))
}

func validateWorkspaceValue(key, raw string) error {
	if key != "environments" {
		return nil
	}
	var environments []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal([]byte(raw), &environments); err != nil {
		return failure{422, "Invalid environment data", nil}
	}
	seen := make(map[string]struct{}, len(environments))
	for _, environment := range environments {
		name := strings.ToLower(strings.TrimSpace(environment.Name))
		if name == "" {
			continue
		}
		if _, exists := seen[name]; exists {
			return failure{409, "An environment with this name already exists", nil}
		}
		seen[name] = struct{}{}
	}
	return nil
}

func (s *Store) getHttpData(projectID, key string) (string, bool, error) {
	var v string
	err := s.db.QueryRow("SELECT value FROM http_project_data WHERE project_id=? AND key=?", projectID, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return v, err == nil, err
}
func (s *Store) putHttpData(projectID, key, value string) error {
	_, err := s.db.Exec("INSERT INTO http_project_data(project_id,key,value,updated_at) VALUES(?,?,?,?) ON CONFLICT(project_id,key) DO UPDATE SET value=excluded.value,updated_at=excluded.updated_at", projectID, key, value, nowString())
	return err
}
func (s *Store) listHttpData(projectID string) (map[string]string, error) {
	rows, err := s.db.Query("SELECT key,value FROM http_project_data WHERE project_id=?", projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		result[k] = v
	}
	return result, rows.Err()
}

func (s *Store) ListAppSettings() (map[string]string, error) {
	rows, err := s.db.Query("SELECT key,value FROM app_settings")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]string{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		result[key] = value
	}
	return result, rows.Err()
}

func (s *Store) PutAppSetting(key, value string) error {
	_, err := s.db.Exec("INSERT INTO app_settings(key,value,updated_at) VALUES(?,?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value,updated_at=excluded.updated_at", key, value, nowString())
	return err
}

func (s *Server) getAppSettings(c *gin.Context) {
	data, err := s.store.ListAppSettings()
	if err != nil {
		c.JSON(500, gin.H{"error": "Application settings unavailable"})
		return
	}
	c.JSON(200, gin.H{"data": data})
}

func (s *Server) putAppSetting(c *gin.Context) {
	key := c.Param("key")
	if key == "" || len(key) > 100 {
		c.JSON(422, gin.H{"error": "Invalid setting key"})
		return
	}
	var body struct {
		Value string `json:"value"`
	}
	if err := decodeBody(c, 64<<20, &body); err != nil {
		writeFailure(c, err)
		return
	}
	if err := s.store.PutAppSetting(key, body.Value); err != nil {
		c.JSON(500, gin.H{"error": "Application settings unavailable"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

func (s *Server) getProjectHttpData(c *gin.Context) {
	if _, err := s.store.ProjectStore(c.Param("projectId")); err != nil {
		projectError(c, err)
		return
	}
	data, err := s.store.listHttpData(c.Param("projectId"))
	if err != nil {
		projectError(c, err)
		return
	}
	c.JSON(200, gin.H{"data": data})
}
func (s *Server) putProjectHttpData(c *gin.Context) {
	if _, err := s.store.ProjectStore(c.Param("projectId")); err != nil {
		projectError(c, err)
		return
	}
	key := c.Param("key")
	if key == "" || len(key) > 100 {
		c.JSON(422, gin.H{"error": "Invalid data key"})
		return
	}
	var body struct {
		Value string `json:"value"`
	}
	if err := decodeBody(c, 64<<20, &body); err != nil {
		writeFailure(c, err)
		return
	}
	if err := validateWorkspaceValue(key, body.Value); err != nil {
		writeFailure(c, err)
		return
	}
	if err := s.store.putHttpData(c.Param("projectId"), key, body.Value); err != nil {
		projectError(c, err)
		return
	}
	c.JSON(200, gin.H{"success": true})
}
func (s *Store) ProjectStore(id string) (*Store, error) {
	var found string
	if err := s.db.QueryRow("SELECT id FROM mock_projects WHERE id=?", id).Scan(&found); err != nil {
		return nil, err
	}
	return &Store{db: s.db, projectID: found}, nil
}

func projectError(c *gin.Context, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(404, gin.H{"error": "Project not found"})
		return
	}
	c.JSON(500, gin.H{"error": "Project storage unavailable"})
}

func (s *Server) inProject(handler func(*Server, *gin.Context)) gin.HandlerFunc {
	return func(c *gin.Context) {
		store, err := s.store.ProjectStore(c.Param("projectId"))
		if err != nil {
			projectError(c, err)
			return
		}
		handler(&Server{store: store, config: s.config}, c)
	}
}

func (s *Store) ListProjects() ([]Project, error) {
	rows, err := s.db.Query("SELECT id,name FROM mock_projects ORDER BY rowid")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	projects := []Project{}
	for rows.Next() {
		var project Project
		if err := rows.Scan(&project.ID, &project.Name); err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}
	return projects, rows.Err()
}

func (s *Server) listProjects(c *gin.Context) {
	projects, err := s.store.ListProjects()
	if err != nil {
		projectError(c, err)
		return
	}
	c.JSON(200, gin.H{"data": projects, "mockPrefix": s.config.MockPrefix})
}

func (s *Server) getProject(c *gin.Context) {
	p := Project{ID: c.Param("projectId")}
	if err := s.store.db.QueryRow("SELECT name FROM mock_projects WHERE id=?", p.ID).Scan(&p.Name); err != nil {
		projectError(c, err)
		return
	}
	c.JSON(200, gin.H{"data": p, "mockPrefix": s.config.MockPrefix})
}

func (s *Store) SaveProject(id, name string) (Project, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return Project{}, failure{422, "Project name must contain 1 to 100 characters", nil}
	}
	rows, err := s.db.Query("SELECT name FROM mock_projects WHERE id<>?", id)
	if err != nil {
		return Project{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var existing string
		if err := rows.Scan(&existing); err != nil {
			return Project{}, err
		}
		if strings.EqualFold(strings.TrimSpace(existing), name) {
			return Project{}, failure{409, "A project with this name already exists", nil}
		}
	}
	if err := rows.Err(); err != nil {
		return Project{}, err
	}
	if err := rows.Close(); err != nil {
		return Project{}, err
	}
	project := Project{ID: id, Name: name}
	if id == "" {
		project.ID = newProjectID()
		_, err := s.db.Exec("INSERT INTO mock_projects(id,name) VALUES(?,?)", project.ID, name)
		return project, err
	}
	err = s.db.QueryRow("UPDATE mock_projects SET name=? WHERE id=? RETURNING id", name, id).Scan(&project.ID)
	return project, err
}

func (s *Server) saveProject(c *gin.Context) {
	var input struct {
		Name string `json:"name"`
	}
	if err := decodeBody(c, 1<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	id := c.Param("projectId")
	project, err := s.store.SaveProject(id, input.Name)
	if err != nil {
		var invalid failure
		if errors.As(err, &invalid) {
			writeFailure(c, invalid)
		} else {
			projectError(c, err)
		}
		return
	}
	status := 200
	if id == "" {
		status = 201
	}
	c.JSON(status, gin.H{"data": project})
}

func (s *Server) deleteProject(c *gin.Context) {
	id := c.Param("projectId")
	tx, err := s.store.db.Begin()
	if err != nil {
		projectError(c, err)
		return
	}
	defer tx.Rollback()
	var count int
	if err = tx.QueryRow("SELECT COUNT(*) FROM mock_projects").Scan(&count); err != nil {
		projectError(c, err)
		return
	}
	if count <= 1 {
		c.JSON(409, gin.H{"error": "At least one project must remain"})
		return
	}
	var original int
	if err = tx.QueryRow("SELECT original FROM mock_projects WHERE id=?", id).Scan(&original); errors.Is(err, sql.ErrNoRows) {
		c.JSON(404, gin.H{"error": "Project not found"})
		return
	} else if err != nil {
		projectError(c, err)
		return
	}
	if _, err = tx.Exec("DELETE FROM mock_endpoints WHERE project_id=?", id); err != nil {
		projectError(c, err)
		return
	}
	if _, err = tx.Exec("DELETE FROM mock_folders WHERE project_id=?", id); err != nil {
		projectError(c, err)
		return
	}
	if _, err = tx.Exec("DELETE FROM request_logs WHERE project_id=?", id); err != nil {
		projectError(c, err)
		return
	}
	if _, err = tx.Exec("DELETE FROM http_project_data WHERE project_id=?", id); err != nil {
		projectError(c, err)
		return
	}
	if _, err = tx.Exec("DELETE FROM mock_projects WHERE id=?", id); err != nil {
		projectError(c, err)
		return
	}
	if original != 0 {
		var replacementID string
		if err = tx.QueryRow("SELECT id FROM mock_projects ORDER BY rowid LIMIT 1").Scan(&replacementID); err != nil {
			projectError(c, err)
			return
		}
		if _, err = tx.Exec("UPDATE mock_projects SET original=1 WHERE id=?", replacementID); err != nil {
			projectError(c, err)
			return
		}
	}
	if err = tx.Commit(); err != nil {
		projectError(c, err)
		return
	}
	c.Status(204)
}
