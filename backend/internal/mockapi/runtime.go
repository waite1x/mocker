package mockapi

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/waite1x/mocker/web"
)

var runtimeCORS = map[string]string{
	"Access-Control-Allow-Origin":  "*",
	"Access-Control-Allow-Methods": "GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS",
	"Access-Control-Allow-Headers": "*",
	"Access-Control-Max-Age":       "86400",
}

func (s *Server) runtime(c *gin.Context) {
	started := time.Now()
	for key, value := range runtimeCORS {
		c.Header(key, value)
	}
	method := strings.ToUpper(c.Request.Method)
	requestPath := strings.TrimPrefix(c.Request.URL.Path, s.config.BasePath)
	mockPath := strings.TrimPrefix(requestPath, s.config.MockPrefix)
	if mockPath == "" {
		mockPath = "/"
	}
	bodyText := ""
	if method != http.MethodHead && c.Request.Body != nil {
		body, err := io.ReadAll(io.LimitReader(c.Request.Body, (1<<20)+1))
		if err != nil {
			status := http.StatusBadRequest
			message := "Could not read request body"
			if len(body) > 1<<20 {
				status, message = http.StatusRequestEntityTooLarge, "Request body exceeds 1 MB"
			}
			_ = s.store.AddRequestLog(RequestLog{Method: method, Path: mockPath + queryString(c), Status: status, DurationMs: int(time.Since(started).Milliseconds())})
			c.String(status, message)
			return
		}
		if len(body) > 1<<20 {
			status := http.StatusRequestEntityTooLarge
			_ = s.store.AddRequestLog(RequestLog{Method: method, Path: mockPath + queryString(c), Status: status, DurationMs: int(time.Since(started).Milliseconds())})
			c.String(status, "Request body exceeds 1 MB")
			return
		}
		bodyText = string(body)
	}
	request := MatchRequest{Method: method, Path: mockPath, Query: c.Request.URL.Query(), Headers: c.Request.Header, BodyText: bodyText}
	matched, err := s.store.FindMatch(request)
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not match mock response"})
		return
	}
	status := http.StatusNotFound
	var variant *Variant
	var matchedID, matchedName *string
	if matched != nil {
		status = matched.Variant.Status
		variant = &matched.Variant
		matchedID = &matched.Variant.ID
		name := matched.Endpoint.Name + " · " + matched.Variant.Name
		matchedName = &name
	}
	if variant == nil && method == http.MethodOptions {
		status = http.StatusNoContent
		c.Status(status)
	} else if variant == nil {
		c.JSON(status, gin.H{"error": "No mock API matched this request", "method": method, "path": mockPath})
	} else {
		responseBody := []byte(variant.ResponseBody)
		for key, value := range variant.ResponseHeaders {
			c.Header(key, value)
		}
		if c.Writer.Header().Get("Content-Type") == "" {
			c.Header("Content-Type", responseContentType(variant))
		}
		if variant.ResponseType == "file" {
			var file struct {
				Name     string `json:"name"`
				MimeType string `json:"mimeType"`
				Data     string `json:"data"`
			}
			if err := json.Unmarshal(responseBody, &file); err != nil {
				status = http.StatusInternalServerError
				c.String(status, "Invalid stored file response")
			} else if decoded, err := base64.StdEncoding.DecodeString(file.Data); err != nil {
				status = http.StatusInternalServerError
				c.String(status, "Invalid stored file response")
			} else {
				responseBody = decoded
				if c.Writer.Header().Get("Content-Type") == "" {
					c.Header("Content-Type", file.MimeType)
				}
				if c.Writer.Header().Get("Content-Disposition") == "" {
					c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+safeFilename(file.Name))
				}
			}
		}
		if status == variant.Status {
			if variant.ResponseType == "empty" || status == 204 || status == 205 || status == 304 || method == http.MethodHead {
				c.Status(status)
			} else {
				c.Data(status, c.Writer.Header().Get("Content-Type"), responseBody)
			}
		}
	}
	log := RequestLog{Method: method, Path: mockPath + queryString(c), Status: status, MatchedRuleID: matchedID, MatchedRuleName: matchedName, DurationMs: int(time.Since(started).Milliseconds())}
	_ = s.store.AddRequestLog(log)
}

func responseContentType(variant *Variant) string {
	switch variant.ResponseType {
	case "json":
		return "application/json; charset=utf-8"
	case "xml":
		return "application/xml; charset=utf-8"
	case "text", "empty":
		return "text/plain; charset=utf-8"
	case "file":
		var file struct {
			MimeType string `json:"mimeType"`
		}
		if json.Unmarshal([]byte(variant.ResponseBody), &file) == nil && file.MimeType != "" {
			return file.MimeType
		}
		return "application/octet-stream"
	default:
		return "application/octet-stream"
	}
}

func queryString(c *gin.Context) string {
	query := c.Request.URL.RawQuery
	if query == "" {
		return ""
	}
	return "?" + query
}

func staticFiles() http.FileSystem {
	root, err := fs.Sub(web.Files, "dist")
	if err != nil {
		panic(err)
	}
	return http.FS(root)
}

func serveEmbedded(c *gin.Context, files http.FileSystem, requestPath string) {
	name := strings.TrimPrefix(path.Clean("/"+requestPath), "/")
	file, err := files.Open(name)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || info.IsDir() {
		c.Status(http.StatusNotFound)
		return
	}
	contentType := mime.TypeByExtension(path.Ext(name))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.DataFromReader(http.StatusOK, info.Size(), contentType, file, nil)
}

func serveIndex(c *gin.Context, files http.FileSystem) {
	file, err := files.Open("index.html")
	if err != nil {
		c.String(http.StatusServiceUnavailable, "Frontend build is missing; run pnpm build:web first")
		return
	}
	defer file.Close()
	c.Header("Cache-Control", "no-cache")
	c.DataFromReader(http.StatusOK, -1, "text/html; charset=utf-8", file, nil)
}
