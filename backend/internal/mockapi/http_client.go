package mockapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

const maxHttpRequestBody = 10 << 20
const maxHttpRequestJSONBody = maxHttpRequestBody*4/3 + 1<<20
const maxHttpResponseBody = 20 << 20

type HTTPRequest struct {
	Method          string            `json:"method"`
	URL             string            `json:"url"`
	Headers         map[string]string `json:"headers"`
	Body            string            `json:"body"`
	BodyMode        string            `json:"bodyMode"`
	BodyBase64      string            `json:"bodyBase64"`
	BodyContentType string            `json:"bodyContentType"`
	FormData        []FormField       `json:"formData"`
}

type FormField struct {
	Key             string `json:"key"`
	Value           string `json:"value"`
	IsFile          bool   `json:"isFile"`
	FileName        string `json:"fileName"`
	FileContentType string `json:"fileContentType"`
	FileBase64      string `json:"fileBase64"`
}

type HTTPResponse struct {
	Status     int               `json:"status"`
	StatusText string            `json:"statusText"`
	Headers    map[string]string `json:"headers"`
	DurationMs int64             `json:"durationMs"`
	Size       int64             `json:"size"`
	Body       string            `json:"body"`
	Truncated  bool              `json:"truncated"`
	FinalURL   string            `json:"finalUrl"`
}

func (s *Server) executeHttpRequest(c *gin.Context) {
	remoteHost, _, remoteErr := net.SplitHostPort(c.Request.RemoteAddr)
	remoteIP := net.ParseIP(remoteHost)
	if remoteErr != nil || remoteIP == nil || !remoteIP.IsLoopback() {
		c.JSON(http.StatusForbidden, gin.H{"error": "HTTP Request is available only from this computer"})
		return
	}
	if origin := c.GetHeader("Origin"); origin != "" {
		originURL, err := url.Parse(origin)
		if err != nil || originURL.Host != c.Request.Host {
			c.JSON(http.StatusForbidden, gin.H{"error": "Cross-origin HTTP Request is not allowed"})
			return
		}
	}
	var input HTTPRequest
	if err := decodeBody(c, maxHttpRequestJSONBody, &input); err != nil {
		writeFailure(c, err)
		return
	}
	result, err := ExecuteHTTP(c.Request.Context(), input)
	if err != nil {
		writeFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func ExecuteHTTP(ctx context.Context, input HTTPRequest) (HTTPResponse, error) {
	if len(input.Body) > maxHttpRequestBody {
		return HTTPResponse{}, failure{413, "Request body is larger than 10 MB", nil}
	}
	method := strings.ToUpper(strings.TrimSpace(input.Method))
	if method == "" || !validHttpMethod(method) {
		return HTTPResponse{}, failure{422, "Enter a valid HTTP method", nil}
	}
	parsedURL, err := url.ParseRequestURI(strings.TrimSpace(input.URL))
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" || parsedURL.User != nil {
		return HTTPResponse{}, failure{422, "Enter a valid HTTP or HTTPS URL", nil}
	}

	requestBody := []byte(input.Body)
	if input.BodyMode == "binary" {
		if len(input.BodyBase64) > base64.StdEncoding.EncodedLen(maxHttpRequestBody) {
			return HTTPResponse{}, failure{413, "Request body is larger than 10 MB", nil}
		}
		requestBody, err = base64.StdEncoding.DecodeString(input.BodyBase64)
		if err != nil {
			return HTTPResponse{}, failure{422, "Invalid base64 request body", nil}
		}
	}
	formDataContentType := ""
	if input.BodyMode == "form-data" {
		var buffer bytes.Buffer
		writer := multipart.NewWriter(&buffer)
		for _, field := range input.FormData {
			if field.Key == "" {
				continue
			}
			if field.IsFile {
				if len(field.FileBase64) > base64.StdEncoding.EncodedLen(maxHttpRequestBody) {
					return HTTPResponse{}, failure{413, "Request body is larger than 10 MB", nil}
				}
				fileBytes, decodeErr := base64.StdEncoding.DecodeString(field.FileBase64)
				if decodeErr != nil {
					return HTTPResponse{}, failure{422, "Invalid base64 multipart file data", nil}
				}
				if buffer.Len()+len(fileBytes) > maxHttpRequestBody {
					return HTTPResponse{}, failure{413, "Request body is larger than 10 MB", nil}
				}
				contentType := strings.TrimSpace(field.FileContentType)
				if contentType == "" {
					contentType = "application/octet-stream"
				}
				if strings.ContainsAny(field.FileName+contentType, "\r\n") {
					return HTTPResponse{}, failure{422, "Request contains invalid multipart file metadata", nil}
				}
				partHeader := make(textproto.MIMEHeader)
				disposition := mime.FormatMediaType("form-data", map[string]string{"name": field.Key, "filename": field.FileName})
				if disposition == "" {
					return HTTPResponse{}, failure{422, "Request contains an invalid multipart field name", nil}
				}
				partHeader.Set("Content-Disposition", disposition)
				partHeader.Set("Content-Type", contentType)
				part, createErr := writer.CreatePart(partHeader)
				if createErr != nil {
					return HTTPResponse{}, failure{422, "Could not encode form data", nil}
				}
				if _, writeErr := part.Write(fileBytes); writeErr != nil {
					return HTTPResponse{}, failure{422, "Could not encode form data", nil}
				}
			} else if err := writer.WriteField(field.Key, field.Value); err != nil {
				return HTTPResponse{}, failure{422, "Could not encode form data", nil}
			}
		}
		if err := writer.Close(); err != nil {
			return HTTPResponse{}, failure{422, "Could not encode form data", nil}
		}
		requestBody = buffer.Bytes()
		formDataContentType = writer.FormDataContentType()
	}
	if len(requestBody) > maxHttpRequestBody {
		return HTTPResponse{}, failure{413, "Request body is larger than 10 MB", nil}
	}
	request, err := http.NewRequestWithContext(ctx, method, parsedURL.String(), bytes.NewReader(requestBody))
	if err != nil {
		return HTTPResponse{}, failure{422, "Could not create HTTP request", nil}
	}
	for name, value := range input.Headers {
		name = strings.TrimSpace(name)
		if name == "" || !validHeaderName(name) || strings.ContainsAny(value, "\r\n") || !utf8.ValidString(value) {
			return HTTPResponse{}, failure{422, "Request contains an invalid header", nil}
		}
		if strings.EqualFold(name, "host") {
			request.Host = value
			continue
		}
		if formDataContentType != "" && strings.EqualFold(name, "content-type") {
			continue
		}
		request.Header.Set(textproto.CanonicalMIMEHeaderKey(name), value)
	}
	if formDataContentType != "" {
		request.Header.Set("Content-Type", formDataContentType)
	} else if input.BodyMode == "binary" && request.Header.Get("Content-Type") == "" && input.BodyContentType != "" {
		if strings.ContainsAny(input.BodyContentType, "\r\n") {
			return HTTPResponse{}, failure{422, "Request contains an invalid content type", nil}
		}
		request.Header.Set("Content-Type", input.BodyContentType)
	}

	started := time.Now()
	response, err := (&http.Client{Timeout: 45 * time.Second}).Do(request)
	duration := time.Since(started).Milliseconds()
	if err != nil {
		return HTTPResponse{}, failure{502, "HTTP request failed: " + err.Error(), nil}
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxHttpResponseBody+1))
	if err != nil {
		return HTTPResponse{}, failure{502, "Could not read HTTP response", nil}
	}
	truncated := len(body) > maxHttpResponseBody
	if truncated {
		body = body[:maxHttpResponseBody]
	}
	headers := make(map[string]string, len(response.Header))
	for name, values := range response.Header {
		headers[name] = strings.Join(values, ", ")
	}
	return HTTPResponse{
		Status: response.StatusCode, StatusText: http.StatusText(response.StatusCode),
		Headers: headers, DurationMs: duration, Size: int64(len(body)),
		Body: string(body), Truncated: truncated, FinalURL: response.Request.URL.String(),
	}, nil
}

func validHttpMethod(method string) bool {
	for _, char := range method {
		if !(char >= 'A' && char <= 'Z') && !(char >= '0' && char <= '9') && !strings.ContainsRune("!#$%&'*+-.^_`|~", char) {
			return false
		}
	}
	return true
}

func validHeaderName(name string) bool {
	for _, char := range name {
		if !(char >= 'A' && char <= 'Z') && !(char >= 'a' && char <= 'z') && !(char >= '0' && char <= '9') && !strings.ContainsRune("!#$%&'*+-.^_`|~", char) {
			return false
		}
	}
	return true
}
