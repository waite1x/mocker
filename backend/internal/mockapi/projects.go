package mockapi

import (
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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
 SELECT ?, 'Default project', 1 WHERE NOT EXISTS (SELECT 1 FROM mock_projects)`, uuid.NewString())
	if err != nil {
		return err
	}
	if err = s.db.QueryRow("SELECT id FROM mock_projects WHERE original=1").Scan(&s.projectID); err != nil {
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
	if _, err = tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_mock_endpoint_project_method_path ON mock_endpoints(project_id,method,path)"); err != nil {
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
	return tx.Commit()
}

func (s *Store) initHttpData() error {
	if _, err := s.db.Exec("CREATE TABLE IF NOT EXISTS http_project_data (project_id TEXT NOT NULL REFERENCES mock_projects(id) ON DELETE CASCADE,key TEXT NOT NULL,value TEXT NOT NULL,updated_at TEXT NOT NULL,PRIMARY KEY(project_id,key))"); err != nil {
		return err
	}
	_, err := s.db.Exec("CREATE TABLE IF NOT EXISTS app_settings (key TEXT PRIMARY KEY,value TEXT NOT NULL,updated_at TEXT NOT NULL)")
	return err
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

func (s *Store) listAppSettings() (map[string]string, error) {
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

func (s *Store) putAppSetting(key, value string) error {
	_, err := s.db.Exec("INSERT INTO app_settings(key,value,updated_at) VALUES(?,?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value,updated_at=excluded.updated_at", key, value, nowString())
	return err
}

func (s *Server) getAppSettings(c *gin.Context) {
	data, err := s.store.listAppSettings()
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
	if err := s.store.putAppSetting(key, body.Value); err != nil {
		c.JSON(500, gin.H{"error": "Application settings unavailable"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

func (s *Server) getProjectHttpData(c *gin.Context) {
	if _, err := s.store.projectStore(c.Param("projectId")); err != nil {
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
	if _, err := s.store.projectStore(c.Param("projectId")); err != nil {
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
	if err := s.store.putHttpData(c.Param("projectId"), key, body.Value); err != nil {
		projectError(c, err)
		return
	}
	c.JSON(200, gin.H{"success": true})
}
func (s *Store) projectStore(id string) (*Store, error) {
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
		store, err := s.store.projectStore(c.Param("projectId"))
		if err != nil {
			projectError(c, err)
			return
		}
		handler(&Server{store: store, config: s.config}, c)
	}
}

func (s *Server) listProjects(c *gin.Context) {
	rows, err := s.store.db.Query("SELECT id,name FROM mock_projects ORDER BY rowid")
	if err != nil {
		projectError(c, err)
		return
	}
	defer rows.Close()
	projects := []Project{}
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			projectError(c, err)
			return
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		projectError(c, err)
		return
	}
	c.JSON(200, gin.H{"data": projects})
}

func (s *Server) getProject(c *gin.Context) {
	p := Project{ID: c.Param("projectId")}
	if err := s.store.db.QueryRow("SELECT name FROM mock_projects WHERE id=?", p.ID).Scan(&p.Name); err != nil {
		projectError(c, err)
		return
	}
	c.JSON(200, gin.H{"data": p, "mockPrefix": s.config.MockPrefix})
}

func projectName(c *gin.Context) string {
	var input struct {
		Name string `json:"name"`
	}
	if err := decodeBody(c, 1<<20, &input); err != nil {
		writeFailure(c, err)
		return ""
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		c.JSON(422, gin.H{"error": "Project name must contain 1 to 100 characters"})
		return ""
	}
	return name
}

func (s *Server) createProject(c *gin.Context) {
	name := projectName(c)
	if name == "" {
		return
	}
	p := Project{ID: uuid.NewString(), Name: name}
	if _, err := s.store.db.Exec("INSERT INTO mock_projects(id,name) VALUES(?,?)", p.ID, name); err != nil {
		projectError(c, err)
		return
	}
	c.JSON(201, gin.H{"data": p})
}

func (s *Server) renameProject(c *gin.Context) {
	name := projectName(c)
	if name == "" {
		return
	}
	p := Project{ID: c.Param("projectId"), Name: name}
	if err := s.store.db.QueryRow("UPDATE mock_projects SET name=? WHERE id=? RETURNING id", name, p.ID).Scan(&p.ID); err != nil {
		projectError(c, err)
		return
	}
	c.JSON(200, gin.H{"data": p})
}
