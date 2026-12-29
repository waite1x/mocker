package mockapi

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/textproto"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

type Config struct {
	Frontend     fs.FS
	Port         string
	Hostname     string
	MockPrefix   string
	BasePath     string
	DatabasePath string
	DownloadsDir string
}

type Server struct {
	store  *Store
	config Config
}

type failure struct {
	status  int
	message string
	details any
}

func (f failure) Error() string { return f.message }

func NewRouter(config Config, store *Store) *gin.Engine {
	config.BasePath = normalizePrefix(config.BasePath)
	config.MockPrefix = normalizePrefix(config.MockPrefix)
	if config.MockPrefix == "" {
		config.MockPrefix = "/mock"
	}
	s := &Server{store: store, config: config}
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	api := router.Group(config.BasePath + "/api")
	api.GET("/health", s.health)
	api.GET("/downloads", s.listDownloads)
	api.GET("/downloads/:filename", s.download)
	api.GET("/config", s.getConfig)
	api.GET("/settings", s.getAppSettings)
	api.PUT("/settings/:key", s.putAppSetting)
	api.POST("/http/execute", s.executeHttpRequest)
	api.POST("/http/openapi/import", s.importOpenAPI)
	api.POST("/http/openapi/parse", s.parseOpenAPI)
	api.GET("/projects", s.listProjects)
	api.POST("/projects", s.saveProject)
	api.DELETE("/projects/:projectId", s.deleteProject)
	project := api.Group("/projects/:projectId")
	project.GET("", s.getProject)
	project.PUT("", s.saveProject)
	project.GET("/http-data", s.getProjectHttpData)
	project.PUT("/http-data/:key", s.putProjectHttpData)
	project.GET("/dashboard", s.inProject((*Server).dashboard))
	project.GET("/tree", s.inProject((*Server).managementTree))
	project.POST("/tree/move", s.inProject((*Server).moveTreeNode))
	project.GET("/folders", s.inProject((*Server).listFolders))
	project.POST("/folders", s.inProject((*Server).createFolder))
	project.PUT("/folders/:id", s.inProject((*Server).updateFolder))
	project.DELETE("/folders/:id", s.inProject((*Server).deleteFolder))
	project.GET("/endpoints", s.inProject((*Server).listEndpoints))
	project.POST("/endpoints", s.inProject((*Server).createEndpoint))
	project.GET("/endpoints/export", s.inProject((*Server).exportEndpoints))
	project.POST("/endpoints/import", s.inProject((*Server).importEndpoints))
	project.POST("/endpoints/bulk", s.inProject((*Server).deleteEndpoints))
	project.POST("/endpoints/:id/copy", s.inProject((*Server).copyEndpoint))
	project.GET("/endpoints/:id", s.inProject((*Server).getEndpoint))
	project.PUT("/endpoints/:id", s.inProject((*Server).updateEndpoint))
	project.DELETE("/endpoints/:id", s.inProject((*Server).deleteEndpoint))
	project.PATCH("/endpoints/:id/toggle", s.inProject((*Server).toggleEndpoint))
	project.POST("/endpoints/:id/variants", s.inProject((*Server).createVariant))
	project.POST("/endpoints/:id/variants/:variantId/copy", s.inProject((*Server).copyVariant))
	project.POST("/endpoints/:id/variants/reorder", s.inProject((*Server).reorderVariants))
	project.GET("/endpoints/:id/variants/:variantId", s.inProject((*Server).getVariant))
	project.PUT("/endpoints/:id/variants/:variantId", s.inProject((*Server).updateVariant))
	project.DELETE("/endpoints/:id/variants/:variantId", s.inProject((*Server).deleteVariant))
	project.PATCH("/endpoints/:id/variants/:variantId/toggle", s.inProject((*Server).toggleVariant))
	project.GET("/requests", s.inProject((*Server).listRequests))
	project.GET("/requests/:id", s.inProject((*Server).getRequestLog))
	project.DELETE("/requests", s.inProject((*Server).clearRequests))

	mockPath := config.BasePath + config.MockPrefix + "/:projectId"
	router.Any(mockPath, runtimeCORSMiddleware(), s.inProject((*Server).runtime))
	router.Any(mockPath+"/*path", runtimeCORSMiddleware(), s.inProject((*Server).runtime))

	if config.Frontend == nil {
		router.NoRoute(func(c *gin.Context) { c.JSON(http.StatusNotFound, gin.H{"error": "Not found"}) })
		return router
	}
	staticFS := http.FS(config.Frontend)
	staticPrefix := config.BasePath + "/assets"
	router.GET(staticPrefix+"/*filepath", func(c *gin.Context) {
		serveEmbedded(c, staticFS, strings.TrimPrefix(c.Request.URL.Path, config.BasePath))
	})
	router.GET(config.BasePath+"/favicon.ico", func(c *gin.Context) { serveEmbedded(c, staticFS, "/favicon.ico") })
	router.GET(config.BasePath+"/reqmocker-icon.png", func(c *gin.Context) {
		serveEmbedded(c, staticFS, "/reqmocker-icon.png")
	})
	if config.BasePath != "" {
		router.GET(config.BasePath, func(c *gin.Context) { c.Redirect(http.StatusTemporaryRedirect, config.BasePath+"/") })
	}
	router.GET(config.BasePath+"/", func(c *gin.Context) { serveIndex(c, staticFS, config.BasePath, config.MockPrefix) })
	router.NoRoute(func(c *gin.Context) {
		requestPath := c.Request.URL.Path
		base := config.BasePath
		if base != "" {
			if requestPath != base && !strings.HasPrefix(requestPath, base+"/") {
				c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
				return
			}
			requestPath = strings.TrimPrefix(requestPath, base)
		}
		if strings.HasPrefix(requestPath, "/api/") || requestPath == "/api" || requestPath == config.MockPrefix || strings.HasPrefix(requestPath, config.MockPrefix+"/") || strings.HasPrefix(requestPath, "/assets/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
			return
		}
		serveIndex(c, staticFS, config.BasePath, config.MockPrefix)
	})
	return router
}

func (s *Server) health(c *gin.Context) {
	if err := s.store.db.Ping(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "timestamp": nowString()})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"status": "ok", "timestamp": nowString()})
}

func (s *Server) getConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"PORT": s.config.Port, "HOSTNAME": s.config.Hostname, "MOCK_API_PREFIX": s.config.MockPrefix, "WEB_SUB_PATH": s.config.BasePath, "DATABASE_PATH": s.config.DatabasePath})
}

func (s *Server) dashboard(c *gin.Context) {
	result, err := s.store.Dashboard()
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not load dashboard"})
		return
	}
	c.JSON(200, result)
}

func (s *Server) managementTree(c *gin.Context) {
	tree, err := s.store.ManagementTree()
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not load API tree"})
		return
	}
	c.JSON(200, gin.H{"data": tree})
}

func (s *Server) moveTreeNode(c *gin.Context) {
	var input TreeMoveInput
	if err := decodeBody(c, 1<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	moved, err := s.store.MoveTreeNode(input)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(404, gin.H{"error": "Tree node or destination not found"})
		return
	}
	if err != nil {
		if err.Error() == "invalid tree move" {
			writeFailure(c, failure{422, "This tree move is not allowed", nil})
			return
		}
		c.JSON(500, gin.H{"error": "Could not move tree node"})
		return
	}
	if !moved {
		c.JSON(422, gin.H{"error": "This tree move is not allowed"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

func (s *Server) listEndpoints(c *gin.Context) {
	var data []Endpoint
	var err error
	if c.Request.URL.Query().Has("folderId") {
		data, err = s.store.ListEndpointsInFolder(c.Query("search"), c.Query("method"), c.Query("enabled"), c.Query("folderId"))
	} else {
		data, err = s.store.ListEndpoints(c.Query("search"), c.Query("method"), c.Query("enabled"))
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not load endpoints"})
		return
	}
	c.JSON(200, gin.H{"data": data})
}

func (s *Server) listFolders(c *gin.Context) {
	folders, err := s.store.ListFolders()
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not load folders"})
		return
	}
	c.JSON(200, gin.H{"data": folders})
}

func (s *Server) createFolder(c *gin.Context) {
	var input FolderInput
	if err := decodeBody(c, 1<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 100 {
		writeFailure(c, failure{422, "Folder name must contain 1 to 100 characters", nil})
		return
	}
	folder, err := s.store.CreateFolder(input)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(404, gin.H{"error": "Parent folder or API not found"})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not create folder"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": folder})
}

func (s *Server) updateFolder(c *gin.Context) {
	var input FolderInput
	if err := decodeBody(c, 1<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 100 {
		writeFailure(c, failure{422, "Folder name must contain 1 to 100 characters", nil})
		return
	}
	updated, err := s.store.RenameFolder(c.Param("id"), input.Name)
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not rename folder"})
		return
	}
	if !updated {
		c.JSON(404, gin.H{"error": "Folder not found"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

func (s *Server) deleteFolder(c *gin.Context) {
	deleted, err := s.store.DeleteFolder(c.Param("id"))
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not delete folder"})
		return
	}
	if !deleted {
		c.JSON(404, gin.H{"error": "Folder not found"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

func (s *Server) createEndpoint(c *gin.Context) {
	input := EndpointInput{Enabled: true}
	if err := decodeBody(c, 1<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	if err := validateEndpoint(&input); err != nil {
		writeFailure(c, err)
		return
	}
	if input.FolderID != nil && *input.FolderID != "" && *input.FolderID != "root" {
		canContain, err := s.store.FolderCanContainEndpoints(*input.FolderID)
		if err != nil {
			c.JSON(500, gin.H{"error": "Could not validate folder"})
			return
		}
		if !canContain {
			c.JSON(422, gin.H{"error": "API-owned folders only accept response conditions"})
			return
		}
	}
	item, err := s.store.CreateEndpoint(input)
	if err != nil {
		writeStoreError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item})
}

func (s *Server) copyEndpoint(c *gin.Context) {
	var input struct {
		Name string `json:"name"`
	}
	if err := decodeBody(c, 1<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 100 {
		writeFailure(c, failure{422, "Name must contain 1 to 100 characters", nil})
		return
	}
	item, found, err := s.store.CopyEndpoint(c.Param("id"), input.Name)
	if err != nil {
		writeStoreError(c, err)
		return
	}
	if !found {
		c.JSON(404, gin.H{"error": "Endpoint not found"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item})
}

func (s *Server) getEndpoint(c *gin.Context) {
	item, found, err := s.store.GetEndpoint(c.Param("id"))
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not load endpoint"})
		return
	}
	if !found {
		c.JSON(404, gin.H{"error": "Endpoint not found"})
		return
	}
	c.JSON(200, gin.H{"data": item})
}

func (s *Server) updateEndpoint(c *gin.Context) {
	input := EndpointInput{Enabled: true}
	if err := decodeBody(c, 1<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	if err := validateEndpoint(&input); err != nil {
		writeFailure(c, err)
		return
	}
	if input.FolderID != nil && *input.FolderID != "" && *input.FolderID != "root" {
		canContain, err := s.store.FolderCanContainEndpoints(*input.FolderID)
		if err != nil {
			c.JSON(500, gin.H{"error": "Could not validate folder"})
			return
		}
		if !canContain {
			c.JSON(422, gin.H{"error": "API-owned folders only accept response conditions"})
			return
		}
	}
	item, found, err := s.store.UpdateEndpoint(c.Param("id"), input)
	if err != nil {
		writeStoreError(c, err)
		return
	}
	if !found {
		c.JSON(404, gin.H{"error": "Endpoint not found"})
		return
	}
	c.JSON(200, gin.H{"data": item})
}

func (s *Server) deleteEndpoint(c *gin.Context) {
	deleted, err := s.store.DeleteEndpoint(c.Param("id"))
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not delete endpoint"})
		return
	}
	if !deleted {
		c.JSON(404, gin.H{"error": "Endpoint not found"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

func (s *Server) toggleEndpoint(c *gin.Context) {
	var input struct {
		Enabled *bool `json:"enabled"`
	}
	if err := decodeBody(c, 1<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	if input.Enabled == nil {
		writeFailure(c, failure{400, "enabled must be a boolean", nil})
		return
	}
	updated, err := s.store.SetEndpointEnabled(c.Param("id"), *input.Enabled)
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not update endpoint"})
		return
	}
	if !updated {
		c.JSON(404, gin.H{"error": "Endpoint not found"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

func (s *Server) deleteEndpoints(c *gin.Context) {
	var input struct {
		IDs []string `json:"ids"`
	}
	if err := decodeBody(c, 1<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	if len(input.IDs) > 500 || input.IDs == nil {
		c.JSON(400, gin.H{"error": "ids must be an array of at most 500 strings"})
		return
	}
	deleted, err := s.store.DeleteEndpoints(input.IDs)
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not delete endpoints"})
		return
	}
	c.JSON(200, gin.H{"deleted": deleted})
}

func (s *Server) createVariant(c *gin.Context) {
	input := VariantInput{Enabled: true, BodyFormat: "json", Query: []MatchCondition{}, Headers: []MatchCondition{}, Body: []MatchCondition{}, ResponseHeaders: map[string]string{}}
	if err := decodeBody(c, 1<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	if err := validateVariant(&input); err != nil {
		writeFailure(c, err)
		return
	}
	if input.FolderID != nil && *input.FolderID != "" {
		belongs, err := s.store.FolderBelongsToEndpoint(*input.FolderID, c.Param("id"))
		if err != nil {
			c.JSON(500, gin.H{"error": "Could not validate response folder"})
			return
		}
		if !belongs {
			c.JSON(422, gin.H{"error": "Response folder must belong to this API"})
			return
		}
	}
	item, found, err := s.store.CreateVariant(c.Param("id"), input)
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not create response variant"})
		return
	}
	if !found {
		c.JSON(404, gin.H{"error": "Endpoint not found"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item})
}

func (s *Server) copyVariant(c *gin.Context) {
	var input struct {
		Name string `json:"name"`
	}
	if err := decodeBody(c, 1<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 100 {
		writeFailure(c, failure{422, "Response condition name must contain 1 to 100 characters", nil})
		return
	}
	item, found, err := s.store.CopyVariant(c.Param("id"), c.Param("variantId"), input.Name)
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not copy response condition"})
		return
	}
	if !found {
		c.JSON(404, gin.H{"error": "Response condition not found"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item})
}

func (s *Server) getVariant(c *gin.Context) {
	item, found, err := s.store.GetVariant(c.Param("id"), c.Param("variantId"))
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not load response variant"})
		return
	}
	if !found {
		c.JSON(404, gin.H{"error": "Response variant not found"})
		return
	}
	c.JSON(200, gin.H{"data": item})
}

func (s *Server) updateVariant(c *gin.Context) {
	input := VariantInput{Enabled: true, BodyFormat: "json", Query: []MatchCondition{}, Headers: []MatchCondition{}, Body: []MatchCondition{}, ResponseHeaders: map[string]string{}}
	if err := decodeBody(c, 1<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	if err := validateVariant(&input); err != nil {
		writeFailure(c, err)
		return
	}
	if input.FolderID != nil && *input.FolderID != "" {
		belongs, err := s.store.FolderBelongsToEndpoint(*input.FolderID, c.Param("id"))
		if err != nil {
			c.JSON(500, gin.H{"error": "Could not validate response folder"})
			return
		}
		if !belongs {
			c.JSON(422, gin.H{"error": "Response folder must belong to this API"})
			return
		}
	}
	item, found, err := s.store.UpdateVariant(c.Param("id"), c.Param("variantId"), input)
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not update response variant"})
		return
	}
	if !found {
		c.JSON(404, gin.H{"error": "Response variant not found"})
		return
	}
	c.JSON(200, gin.H{"data": item})
}

func (s *Server) toggleVariant(c *gin.Context) {
	var input struct {
		Enabled *bool `json:"enabled"`
	}
	if err := decodeBody(c, 1<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	if input.Enabled == nil {
		writeFailure(c, failure{400, "enabled must be a boolean", nil})
		return
	}
	updated, err := s.store.SetVariantEnabled(c.Param("id"), c.Param("variantId"), *input.Enabled)
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not update response variant"})
		return
	}
	if !updated {
		c.JSON(404, gin.H{"error": "Response variant not found"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

func (s *Server) deleteVariant(c *gin.Context) {
	deleted, err := s.store.DeleteVariant(c.Param("id"), c.Param("variantId"))
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not delete response variant"})
		return
	}
	if !deleted {
		c.JSON(404, gin.H{"error": "Response variant not found"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

func (s *Server) reorderVariants(c *gin.Context) {
	var input struct {
		IDs []string `json:"ids"`
	}
	if err := decodeBody(c, 1<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	if input.IDs == nil || len(input.IDs) > 500 {
		c.JSON(400, gin.H{"error": "ids must be an array of strings"})
		return
	}
	valid, err := s.store.ReorderVariants(c.Param("id"), input.IDs)
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not reorder response variants"})
		return
	}
	if !valid {
		c.JSON(422, gin.H{"error": "Invalid response variant order"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

func (s *Server) exportEndpoints(c *gin.Context) {
	data, err := s.store.ExportEndpoints()
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not export endpoints"})
		return
	}
	c.Header("Content-Type", "application/json; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="mock-api-endpoints.json"`)
	c.Header("Cache-Control", "no-store")
	c.JSON(200, gin.H{"version": 2, "exportedAt": nowString(), "endpoints": data})
}

func (s *Server) importEndpoints(c *gin.Context) {
	var input struct {
		Endpoints []EndpointBundle `json:"endpoints"`
	}
	if err := decodeBody(c, 25<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	if err := ValidateImport(input.Endpoints); err != nil {
		writeFailure(c, err)
		return
	}
	var folderID *string
	if c.Request.URL.Query().Has("folderId") {
		value := c.Query("folderId")
		if value != "" && value != "root" {
			canContain, err := s.store.FolderCanContainEndpoints(value)
			if err != nil {
				c.JSON(500, gin.H{"error": "Could not validate folder"})
				return
			}
			if !canContain {
				c.JSON(422, gin.H{"error": "API-owned folders only accept response conditions"})
				return
			}
			folderID = &value
		}
	}
	if err := s.store.ImportEndpointsInFolder(input.Endpoints, folderID); err != nil {
		writeStoreError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"imported": len(input.Endpoints)})
}

func ValidateImport(endpoints []EndpointBundle) error {
	if len(endpoints) == 0 || len(endpoints) > 500 {
		return failure{422, "Import must contain 1 to 500 endpoints", nil}
	}
	for i := range endpoints {
		if err := validateEndpoint(&endpoints[i].EndpointInput); err != nil {
			return withPrefix(err, fmt.Sprintf("endpoints[%d]", i))
		}
		if len(endpoints[i].FolderPath) > 20 {
			return failure{422, "Folder paths may contain at most 20 levels", nil}
		}
		for j, name := range endpoints[i].FolderPath {
			name = strings.TrimSpace(name)
			if name == "" || utf8.RuneCountInString(name) > 100 {
				return failure{422, fmt.Sprintf("endpoints[%d].folderPath[%d] must contain 1 to 100 characters", i, j), nil}
			}
			endpoints[i].FolderPath[j] = name
		}
		if len(endpoints[i].Variants) > 500 {
			return failure{422, "Too many response variants", nil}
		}
		for j := range endpoints[i].Variants {
			if err := validateVariant(&endpoints[i].Variants[j]); err != nil {
				return withPrefix(err, fmt.Sprintf("endpoints[%d].variants[%d]", i, j))
			}
		}
	}
	return nil
}

func (s *Server) listRequests(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "25"))
	result, err := s.store.ListRequestLogs(c.Query("search"), c.Query("method"), c.Query("status"), page, limit)
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not load request logs"})
		return
	}
	c.JSON(200, result)
}

func (s *Server) getRequestLog(c *gin.Context) {
	detail, err := s.store.GetRequestLogDetail(c.Param("id"))
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Request log not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load request log details"})
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (s *Server) clearRequests(c *gin.Context) {
	if err := s.store.ClearRequestLogs(); err != nil {
		c.JSON(500, gin.H{"error": "Could not clear request logs"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

func decodeBody(c *gin.Context, limit int64, destination any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
	decoder := json.NewDecoder(c.Request.Body)
	if err := decoder.Decode(destination); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return failure{413, "Request body is too large", nil}
		}
		return failure{400, "Could not read request body", nil}
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return failure{400, "Request body must contain one JSON value", nil}
	}
	return nil
}

func validateEndpoint(input *EndpointInput) error { return input.Validate() }

func (input *EndpointInput) Validate() error {
	input.Name = strings.TrimSpace(input.Name)
	input.Path = strings.TrimSpace(input.Path)
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 100 {
		return validationFailure("name", "Name must contain 1 to 100 characters")
	}
	if utf8.RuneCountInString(input.Description) > 500 {
		return validationFailure("description", "Description must be at most 500 characters")
	}
	switch input.Method {
	case "ANY", "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
	default:
		return validationFailure("method", "Unsupported HTTP method")
	}
	if !strings.HasPrefix(input.Path, "/") || strings.ContainsAny(input.Path, "?#") || utf8.RuneCountInString(input.Path) > 500 {
		return validationFailure("path", "Path must start with /, contain no query or fragment, and be at most 500 characters")
	}
	input.Path = normalizeEndpointPath(input.Path)
	return nil
}

func validateVariant(input *VariantInput) error { return input.Validate() }

func (input *VariantInput) Validate() error {
	input.Name = strings.TrimSpace(input.Name)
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
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 100 {
		return validationFailure("name", "Name must contain 1 to 100 characters")
	}
	if len(input.Query) > 50 || len(input.Headers) > 50 || len(input.Body) > 50 {
		return validationFailure("conditions", "Each condition group may contain at most 50 entries")
	}
	if input.BodyFormat != "json" && input.BodyFormat != "xml" {
		return validationFailure("bodyFormat", "bodyFormat must be json or xml")
	}
	if input.Status < 200 || input.Status > 599 {
		return validationFailure("status", "status must be an integer from 200 to 599")
	}
	if input.DelayMs < 0 || input.DelayMs > 60000 {
		return validationFailure("delayMs", "delayMs must be an integer from 0 to 60000 milliseconds")
	}
	switch input.ResponseType {
	case "json", "xml", "text", "file", "empty":
	default:
		return validationFailure("responseType", "Unsupported response type")
	}
	if len(input.ResponseBody) > 7_000_000 {
		return validationFailure("responseBody", "Response body is too large")
	}
	for name, value := range input.ResponseHeaders {
		if textproto.CanonicalMIMEHeaderKey(name) == "" || strings.ContainsAny(name+value, "\r\n") {
			return validationFailure("responseHeaders", "Invalid response header")
		}
	}
	if input.ResponseType == "json" && input.ResponseBody != "" && !json.Valid([]byte(input.ResponseBody)) {
		return validationFailure("responseBody", "Invalid JSON response body")
	}
	if input.ResponseType == "xml" && input.ResponseBody != "" && !validXML(input.ResponseBody) {
		return validationFailure("responseBody", "Invalid XML response body")
	}
	if input.ResponseType == "file" && input.ResponseBody != "" {
		var file struct {
			Name     string `json:"name"`
			MimeType string `json:"mimeType"`
			Data     string `json:"data"`
		}
		if json.Unmarshal([]byte(input.ResponseBody), &file) != nil || file.Name == "" || len(file.Name) > 255 || strings.ContainsAny(file.Name, "\r\n") || len(file.MimeType) > 256 || len(file.Data) > 7_000_000 {
			return validationFailure("responseBody", "Invalid file response")
		}
		if _, _, err := mime.ParseMediaType(file.MimeType); err != nil {
			return validationFailure("responseBody", "Invalid file MIME type")
		}
		decoded, err := base64.StdEncoding.DecodeString(file.Data)
		if err != nil || len(decoded) > 5<<20 {
			return validationFailure("responseBody", "Invalid or oversized base64 file")
		}
	}
	for _, group := range [][]MatchCondition{input.Query, input.Headers, input.Body} {
		for _, condition := range group {
			if strings.TrimSpace(condition.Key) == "" || utf8.RuneCountInString(condition.Key) > 500 {
				return validationFailure("conditions", "Condition keys must contain 1 to 500 characters")
			}
			switch condition.Operator {
			case "equals", "not_equals", "contains", "not_contains", "regex", "exists", "not_exists":
			default:
				return validationFailure("conditions", "Unsupported condition operator")
			}
			if condition.Operator != "exists" && condition.Operator != "not_exists" && utf8.RuneCountInString(condition.Value) > 2000 {
				return validationFailure("conditions", "Condition values must be at most 2000 characters")
			}
			if condition.Operator == "regex" {
				if _, err := regexp.Compile(condition.Value); err != nil {
					return validationFailure("conditions", "Invalid regular expression")
				}
			}
		}
	}
	return nil
}

func validationFailure(field, message string) failure {
	return failure{status: 422, message: "Invalid request data", details: []map[string]any{{"path": []string{field}, "message": message}}}
}

func withPrefix(err error, prefix string) error {
	var f failure
	if errors.As(err, &f) && f.details != nil {
		if details, ok := f.details.([]map[string]any); ok && len(details) > 0 {
			if fields, ok := details[0]["path"].([]string); ok {
				details[0]["path"] = append([]string{prefix}, fields...)
			}
		}
		return f
	}
	return err
}

func writeFailure(c *gin.Context, err error) {
	var f failure
	if errors.As(err, &f) {
		payload := gin.H{"error": f.message}
		if f.details != nil {
			payload["details"] = f.details
		}
		c.JSON(f.status, payload)
		return
	}
	c.JSON(400, gin.H{"error": "Could not read request body"})
}

func writeStoreError(c *gin.Context, err error) {
	if strings.Contains(strings.ToLower(err.Error()), "unique constraint") {
		c.JSON(409, gin.H{"error": "A conflicting record already exists"})
		return
	}
	c.JSON(500, gin.H{"error": "Database operation failed"})
}

func normalizePrefix(value string) string {
	if strings.Trim(value, "/") == "" {
		return ""
	}
	return normalizeEndpointPath(value)
}

func safeFilename(name string) string {
	return strings.ReplaceAll(url.QueryEscape(strings.ReplaceAll(name, "\r", "")), "+", "%20")
}
