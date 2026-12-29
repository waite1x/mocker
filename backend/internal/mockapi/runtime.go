package mockapi

import (
	"encoding/base64"
	"encoding/json"
	"html"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

const (
	runtimeCORSAllowMethods = "GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS"
	runtimeCORSAllowHeaders = "Accept, Authorization, Content-Type, X-Requested-With"
	maxRequestLogBodyBytes  = 1 << 20
)

type requestLogResponseWriter struct {
	gin.ResponseWriter
	body      []byte
	truncated bool
}

func (w *requestLogResponseWriter) Write(data []byte) (int, error) {
	n, err := w.ResponseWriter.Write(data)
	if n > 0 {
		w.capture(data[:n])
	}
	return n, err
}

func (w *requestLogResponseWriter) WriteString(data string) (int, error) {
	return w.Write([]byte(data))
}

func (w *requestLogResponseWriter) capture(data []byte) {
	remaining := maxRequestLogBodyBytes - len(w.body)
	if remaining <= 0 {
		w.truncated = w.truncated || len(data) > 0
		return
	}
	if len(data) > remaining {
		w.body = append(w.body, data[:remaining]...)
		w.truncated = true
		return
	}
	w.body = append(w.body, data...)
}

func requestLogBodyText(body []byte) (string, string) {
	if utf8.Valid(body) {
		return string(body), ""
	}
	return "", base64.StdEncoding.EncodeToString(body)
}

func cloneHeaderValues(header http.Header) map[string][]string {
	cloned := make(map[string][]string, len(header))
	for key, values := range header {
		cloned[key] = append([]string(nil), values...)
	}
	return cloned
}

func runtimeCORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" {
			c.Header("Access-Control-Allow-Origin", "*")
		} else {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		c.Header("Access-Control-Allow-Methods", runtimeCORSAllowMethods)
		allowHeaders := strings.TrimSpace(c.GetHeader("Access-Control-Request-Headers"))
		if allowHeaders == "" {
			allowHeaders = runtimeCORSAllowHeaders
		}
		c.Header("Access-Control-Allow-Headers", allowHeaders)
		c.Header("Access-Control-Max-Age", "86400")

		vary := "Origin"
		if c.Request.Method == http.MethodOptions {
			vary += ", Access-Control-Request-Method, Access-Control-Request-Headers"
		}
		c.Writer.Header().Add("Vary", vary)
		c.Next()
	}
}

func (s *Server) runtime(c *gin.Context) {
	started := time.Now()
	responseWriter := &requestLogResponseWriter{ResponseWriter: c.Writer}
	c.Writer = responseWriter
	method := strings.ToUpper(c.Request.Method)
	mockPath := c.Param("path")
	if mockPath == "" {
		mockPath = "/"
	}
	requestHeaders := cloneHeaderValues(c.Request.Header)
	if c.Request.Host != "" {
		requestHeaders["Host"] = []string{c.Request.Host}
	}
	if c.Request.ContentLength >= 0 {
		requestHeaders["Content-Length"] = []string{strconv.FormatInt(c.Request.ContentLength, 10)}
	}
	if len(c.Request.TransferEncoding) > 0 {
		requestHeaders["Transfer-Encoding"] = append([]string(nil), c.Request.TransferEncoding...)
	}
	var requestBody []byte
	requestBodyTruncated := false
	recordLog := func(status int, matchedID, matchedName, endpointID *string, responseType string, conditions RequestMatchConditions) {
		requestText, requestBase64 := requestLogBodyText(requestBody)
		responseText, responseBase64 := requestLogBodyText(responseWriter.body)
		details := RequestLogDetails{
			RequestHeaders:        requestHeaders,
			RequestBody:           requestText,
			RequestBodyBase64:     requestBase64,
			RequestBodyTruncated:  requestBodyTruncated,
			ResponseHeaders:       cloneHeaderValues(responseWriter.Header()),
			ResponseBody:          responseText,
			ResponseBodyBase64:    responseBase64,
			ResponseBodyTruncated: responseWriter.truncated,
			MatchedEndpointID:     endpointID,
			ResponseType:          responseType,
			MatchConditions:       conditions,
		}
		log := RequestLog{
			Method:          method,
			Path:            mockPath + queryString(c),
			Status:          status,
			MatchedRuleID:   matchedID,
			MatchedRuleName: matchedName,
			DurationMs:      int(time.Since(started).Milliseconds()),
		}
		_ = s.store.AddRequestLog(log, details)
	}
	if method != http.MethodHead && c.Request.Body != nil {
		body, err := io.ReadAll(io.LimitReader(c.Request.Body, maxRequestLogBodyBytes+1))
		if len(body) > maxRequestLogBodyBytes {
			requestBody = body[:maxRequestLogBodyBytes]
			requestBodyTruncated = true
		} else {
			requestBody = body
		}
		if err != nil {
			status := http.StatusBadRequest
			message := "Could not read request body"
			if len(body) > maxRequestLogBodyBytes {
				status, message = http.StatusRequestEntityTooLarge, "Request body exceeds 1 MB"
			}
			c.String(status, message)
			recordLog(status, nil, nil, nil, "", RequestMatchConditions{})
			return
		}
		if len(body) > maxRequestLogBodyBytes {
			status := http.StatusRequestEntityTooLarge
			c.String(status, "Request body exceeds 1 MB")
			recordLog(status, nil, nil, nil, "", RequestMatchConditions{})
			return
		}
	}
	request := MatchRequest{Method: method, Path: mockPath, Query: c.Request.URL.Query(), Headers: c.Request.Header, BodyText: string(requestBody)}
	matched, err := s.store.FindMatch(request)
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not match mock response"})
		recordLog(http.StatusInternalServerError, nil, nil, nil, "", RequestMatchConditions{})
		return
	}
	status := http.StatusNotFound
	var variant *Variant
	var matchedID, matchedName *string
	var matchedEndpointID *string
	conditions := RequestMatchConditions{Query: []MatchCondition{}, Headers: []MatchCondition{}, Body: []MatchCondition{}}
	responseType := ""
	if matched != nil {
		status = matched.Variant.Status
		variant = &matched.Variant
		matchedID = &matched.Variant.ID
		matchedEndpointID = &matched.Endpoint.ID
		conditions = RequestMatchConditions{
			Query:      variant.Query,
			Headers:    variant.Headers,
			BodyFormat: variant.BodyFormat,
			Body:       variant.Body,
		}
		responseType = variant.ResponseType
		name := matched.Endpoint.Name + " · " + matched.Variant.Name
		matchedName = &name
	}
	if variant == nil && method == http.MethodOptions {
		status = http.StatusNoContent
		c.Status(status)
	} else if variant == nil {
		c.JSON(status, gin.H{"error": "No mock API matched this request", "method": method, "path": mockPath})
	} else {
		if variant.DelayMs > 0 {
			time.Sleep(time.Duration(variant.DelayMs) * time.Millisecond)
		}
		responseBody := []byte(renderResponseTemplate(variant.ResponseBody, request))
		for key, value := range variant.ResponseHeaders {
			c.Header(key, value)
		}
		normalizeRuntimeCORS(c)
		exposeRuntimeResponseHeaders(c, variant.ResponseHeaders)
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
	recordLog(status, matchedID, matchedName, matchedEndpointID, responseType, conditions)
}

func normalizeRuntimeCORS(c *gin.Context) {
	if c.Writer.Header().Get("Access-Control-Allow-Origin") == "*" {
		c.Writer.Header().Del("Access-Control-Allow-Credentials")
	}
}

func exposeRuntimeResponseHeaders(c *gin.Context, responseHeaders map[string]string) {
	if c.Writer.Header().Get("Access-Control-Expose-Headers") != "" {
		return
	}

	seen := map[string]struct{}{"content-disposition": {}}
	exposed := []string{"Content-Disposition"}
	for name := range responseHeaders {
		canonical := http.CanonicalHeaderKey(strings.TrimSpace(name))
		key := strings.ToLower(canonical)
		if canonical == "" || strings.HasPrefix(key, "access-control-") {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		exposed = append(exposed, canonical)
	}
	sort.Strings(exposed)
	c.Header("Access-Control-Expose-Headers", strings.Join(exposed, ", "))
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

func serveIndex(c *gin.Context, files http.FileSystem, basePath, mockPrefix string) {
	file, err := files.Open("index.html")
	if err != nil {
		c.String(http.StatusServiceUnavailable, "Frontend build is missing; run pnpm build:web first")
		return
	}
	defer file.Close()
	content, err := io.ReadAll(file)
	if err != nil {
		c.String(http.StatusInternalServerError, "Could not read frontend index")
		return
	}
	index := string(content)
	baseHref := html.EscapeString((&url.URL{Path: basePath + "/"}).EscapedPath())
	mockPrefix = html.EscapeString((&url.URL{Path: mockPrefix}).EscapedPath())
	index = replaceIndexAttribute(index, "data-web-sub-path", "href", baseHref)
	index = replaceIndexAttribute(index, "data-mock-api-prefix", "content", mockPrefix)
	content = []byte(index)
	c.Header("Cache-Control", "no-cache")
	c.Data(http.StatusOK, "text/html; charset=utf-8", content)
}

func replaceIndexAttribute(index, marker, attribute, value string) string {
	markerIndex := strings.Index(index, marker)
	if markerIndex < 0 {
		return index
	}
	tagStart := strings.LastIndex(index[:markerIndex], "<")
	if tagStart < 0 {
		return index
	}
	tagEndOffset := strings.IndexByte(index[markerIndex:], '>')
	if tagEndOffset < 0 {
		return index
	}
	tagEnd := markerIndex + tagEndOffset + 1
	tag := index[tagStart:tagEnd]
	attributeStart := strings.Index(tag, attribute+`="`)
	if attributeStart < 0 {
		return index
	}
	valueStart := attributeStart + len(attribute) + 2
	valueEndOffset := strings.IndexByte(tag[valueStart:], '"')
	if valueEndOffset < 0 {
		return index
	}
	valueEnd := valueStart + valueEndOffset
	tag = tag[:valueStart] + value + tag[valueEnd:]
	return index[:tagStart] + tag + index[tagEnd:]
}
