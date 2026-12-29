package mockapi

import (
	"encoding/json"
	"time"
)

type Endpoint struct {
	ID                  string    `json:"id"`
	Name                string    `json:"name"`
	Description         string    `json:"description"`
	Enabled             bool      `json:"enabled"`
	Method              string    `json:"method"`
	Path                string    `json:"path"`
	FolderID            *string   `json:"folderId"`
	VariantCount        int       `json:"variantCount"`
	EnabledVariantCount int       `json:"enabledVariantCount"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

type EndpointInput struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Enabled     bool    `json:"enabled"`
	Method      string  `json:"method"`
	Path        string  `json:"path"`
	FolderID    *string `json:"folderId"`
}

type Folder struct {
	ID                 string    `json:"id"`
	ParentID           *string   `json:"parentId"`
	ParentEndpointID   *string   `json:"parentEndpointId"`
	ResponseEndpointID *string   `json:"responseEndpointId"`
	Name               string    `json:"name"`
	EndpointCount      int       `json:"endpointCount"`
	VariantCount       int       `json:"variantCount"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

type FolderInput struct {
	Name             string  `json:"name"`
	ParentID         *string `json:"parentId"`
	ParentEndpointID *string `json:"parentEndpointId"`
}

type TreeMoveInput struct {
	TargetID   string `json:"targetId,omitempty"`
	Position   string `json:"position,omitempty"`
	Type       string `json:"type"`
	ID         string `json:"id"`
	EndpointID string `json:"endpointId"`
	ParentType string `json:"parentType"`
	ParentID   string `json:"parentId"`
}

type TreeVariant struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Enabled  bool    `json:"enabled"`
	Position int     `json:"position"`
	FolderID *string `json:"folderId"`
}

type TreeEndpoint struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Method   string        `json:"method"`
	Path     string        `json:"path"`
	Enabled  bool          `json:"enabled"`
	FolderID *string       `json:"folderId"`
	Variants []TreeVariant `json:"variants"`
}

type ManagementTree struct {
	Folders   []Folder       `json:"folders"`
	Endpoints []TreeEndpoint `json:"endpoints"`
}

type MatchCondition struct {
	Key      string `json:"key"`
	Operator string `json:"operator"`
	Value    string `json:"value,omitempty"`
}

type VariantInput struct {
	Name            string            `json:"name"`
	FolderID        *string           `json:"folderId"`
	Enabled         bool              `json:"enabled"`
	Query           []MatchCondition  `json:"query"`
	Headers         []MatchCondition  `json:"headers"`
	BodyFormat      string            `json:"bodyFormat"`
	Body            []MatchCondition  `json:"body"`
	Status          int               `json:"status"`
	DelayMs         int               `json:"delayMs"`
	ResponseType    string            `json:"responseType"`
	ResponseBody    string            `json:"responseBody"`
	ResponseHeaders map[string]string `json:"responseHeaders"`
}

func (input *VariantInput) UnmarshalJSON(data []byte) error {
	type plain VariantInput
	value := plain{Enabled: true, Query: []MatchCondition{}, Headers: []MatchCondition{}, BodyFormat: "json", Body: []MatchCondition{}, ResponseHeaders: map[string]string{}}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*input = VariantInput(value)
	return nil
}

type Variant struct {
	VariantInput
	ID         string    `json:"id"`
	EndpointID string    `json:"endpointId"`
	Position   int       `json:"position"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type VariantSummary struct {
	ID              string           `json:"id"`
	EndpointID      string           `json:"endpointId"`
	Name            string           `json:"name"`
	Enabled         bool             `json:"enabled"`
	Query           []MatchCondition `json:"query"`
	Headers         []MatchCondition `json:"headers"`
	BodyFormat      string           `json:"bodyFormat"`
	Body            []MatchCondition `json:"body"`
	Status          int              `json:"status"`
	DelayMs         int              `json:"delayMs"`
	ResponseType    string           `json:"responseType"`
	Position        int              `json:"position"`
	CreatedAt       time.Time        `json:"createdAt"`
	UpdatedAt       time.Time        `json:"updatedAt"`
	ResponsePreview string           `json:"responsePreview"`
}

type EndpointDetail struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Enabled     bool             `json:"enabled"`
	Method      string           `json:"method"`
	Path        string           `json:"path"`
	FolderID    *string          `json:"folderId"`
	CreatedAt   time.Time        `json:"createdAt"`
	UpdatedAt   time.Time        `json:"updatedAt"`
	Variants    []VariantSummary `json:"variants"`
}

type EndpointBundle struct {
	EndpointInput
	FolderPath []string       `json:"folderPath,omitempty"`
	Variants   []VariantInput `json:"variants"`
}

func (bundle *EndpointBundle) UnmarshalJSON(data []byte) error {
	type plain EndpointBundle
	value := plain{EndpointInput: EndpointInput{Enabled: true}, Variants: []VariantInput{}}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*bundle = EndpointBundle(value)
	return nil
}

type RequestLog struct {
	ID              string    `json:"id"`
	Method          string    `json:"method"`
	Path            string    `json:"path"`
	Status          int       `json:"status"`
	MatchedRuleID   *string   `json:"matchedRuleId"`
	MatchedRuleName *string   `json:"matchedRuleName"`
	DurationMs      int       `json:"durationMs"`
	CreatedAt       time.Time `json:"createdAt"`
}

type RequestMatchConditions struct {
	Query      []MatchCondition `json:"query"`
	Headers    []MatchCondition `json:"headers"`
	BodyFormat string           `json:"bodyFormat,omitempty"`
	Body       []MatchCondition `json:"body"`
}

type RequestLogDetails struct {
	RequestHeaders        map[string][]string    `json:"requestHeaders"`
	RequestBody           string                 `json:"requestBody"`
	RequestBodyBase64     string                 `json:"requestBodyBase64,omitempty"`
	RequestBodyTruncated  bool                   `json:"requestBodyTruncated,omitempty"`
	ResponseHeaders       map[string][]string    `json:"responseHeaders"`
	ResponseBody          string                 `json:"responseBody"`
	ResponseBodyBase64    string                 `json:"responseBodyBase64,omitempty"`
	ResponseBodyTruncated bool                   `json:"responseBodyTruncated,omitempty"`
	MatchedEndpointID     *string                `json:"matchedEndpointId,omitempty"`
	ResponseType          string                 `json:"responseType,omitempty"`
	MatchConditions       RequestMatchConditions `json:"matchConditions"`
}

type RequestLogDetail struct {
	RequestLog
	Details RequestLogDetails `json:"details"`
}

type MatchRequest struct {
	Method   string
	Path     string
	Query    map[string][]string
	Headers  map[string][]string
	BodyText string
}

type MatchResult struct {
	Endpoint Endpoint
	Variant  Variant
}

type Dashboard struct {
	Endpoints        int          `json:"endpoints"`
	EnabledEndpoints int          `json:"enabledEndpoints"`
	Variants         int          `json:"variants"`
	EnabledVariants  int          `json:"enabledVariants"`
	Requests         int          `json:"requests"`
	Errors           int          `json:"errors"`
	Recent           []RequestLog `json:"recent"`
}
