package model

import "time"

type TestsPage struct {
	Tests  []TestSummary `json:"tests"`
	Before string        `json:"before,omitempty"`
	After  string        `json:"after,omitempty"`
}

type TestSummary struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	Description string    `json:"description,omitempty"`
	Tags        []string  `json:"tags,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Test struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Version     string      `json:"version"`
	Description string      `json:"description,omitempty"`
	Tags        []string    `json:"tags,omitempty"`
	Request     TestRequest `json:"request"`
	Expect      TestExpect  `json:"expect"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type TestRequest struct {
	HTTP *HTTPRequest `json:"http,omitempty"`
	GRPC *GRPCRequest `json:"grpc,omitempty"`
}

type TestExpect struct {
	HTTP  *HTTPResponsePattern   `json:"http,omitempty"`
	GRPC  *GRPCResponsePattern   `json:"grpc,omitempty"`
	Calls []ServiceExpectedCalls `json:"calls,omitempty"`
}

type HTTPRequest struct {
	Method   string              `json:"method"`
	URL      string              `json:"url"`
	Query    map[string][]string `json:"query,omitempty"`
	Headers  map[string][]string `json:"headers,omitempty"`
	Body     string              `json:"body,omitempty"`
	BodyJSON string              `json:"body_json,omitempty"`
}

type HTTPResponsePattern struct {
	StatusCode int                        `json:"status_code"`
	Headers    map[string][]StringMatcher `json:"headers,omitempty"`
	Body       *StringMatcher             `json:"body,omitempty"`
	BodyJSON   *StringMatcher             `json:"body_json,omitempty"`
}

type GRPCRequest struct {
	Target   string              `json:"target"`
	Proto    *GRPCProto          `json:"proto,omitempty"`
	Service  string              `json:"service"`
	Method   string              `json:"method"`
	Metadata map[string][]string `json:"metadata,omitempty"`
	Message  map[string]any      `json:"message,omitempty"`
}

type GRPCResponsePattern struct {
	Status   string                     `json:"status"`
	Metadata map[string][]StringMatcher `json:"metadata,omitempty"`
	Message  *GRPCMessageMatcher        `json:"message,omitempty"`
}

type ServiceExpectedCalls struct {
	ServiceID string              `json:"service_id"`
	Count     *int                `json:"count,omitempty"`
	HTTP      *HTTPRequestPattern `json:"http,omitempty"`
	GRPC      *GRPCRequestPattern `json:"grpc,omitempty"`
}

type HTTPRequestPattern struct {
	Method   string                     `json:"method"`
	Path     string                     `json:"path"`
	Query    map[string][]string        `json:"query,omitempty"`
	Headers  map[string][]StringMatcher `json:"headers,omitempty"`
	Body     *StringMatcher             `json:"body,omitempty"`
	BodyJSON *StringMatcher             `json:"body_json,omitempty"`
}

type GRPCRequestPattern struct {
	Service  string                     `json:"service"`
	Method   string                     `json:"method"`
	Metadata map[string][]StringMatcher `json:"metadata,omitempty"`
	Message  *GRPCMessageMatcher        `json:"message,omitempty"`
}

type DeleteTestResult struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
}
