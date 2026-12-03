package model

import "time"

type EnvironmentsPage struct {
	Environments []EnvironmentSummary `json:"environments"`
	Before       string               `json:"before,omitempty"`
	After        string               `json:"after,omitempty"`
}

type EnvironmentSummary struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
	// ServicesCount int       `json:"services_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type DeleteEnvironmentResult struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

type Environment struct {
	ID          string               `json:"id"`
	Name        string               `json:"name"`
	Version     string               `json:"version"`
	Description string               `json:"description,omitempty"`
	Services    []EnvironmentService `json:"services"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
}

type EnvironmentService struct {
	ID              string           `json:"id"`
	Kind            ServiceKind      `json:"kind"`
	Mode            ServiceMode      `json:"mode"`
	E2EnginePort    int              `json:"e2engine_port"`
	Target          string           `json:"target,omitempty"`
	RequestDefaults *RequestDefaults `json:"request_defaults,omitempty"`
	Fixtures        []Fixture        `json:"fixtures,omitempty"`
	Proto           *GRPCProto       `json:"proto,omitempty"`
}

type ServiceKind string

const (
	ServiceKindHTTP ServiceKind = "http"
	ServiceKindGRPC ServiceKind = "grpc"
)

type ServiceMode string

const (
	ServiceModeReal   ServiceMode = "real"
	ServiceModeMocked ServiceMode = "mocked"
)

type RequestDefaults struct {
	Headers  map[string][]string `json:"headers,omitempty"`
	Metadata map[string][]string `json:"metadata,omitempty"`
}

type Fixture struct {
	When FixtureWhen `json:"when"`
	Then FixtureThen `json:"then"`
}

type FixtureWhen struct {
	HTTP *HTTPRequestPattern `json:"http,omitempty"`
	GRPC *GRPCRequestPattern `json:"grpc,omitempty"`
}

type FixtureThen struct {
	HTTP *HTTPResponse `json:"http,omitempty"`
	GRPC *GRPCResponse `json:"grpc,omitempty"`
}

type HTTPResponse struct {
	StatusCode int                 `json:"status_code"`
	Headers    map[string][]string `json:"headers,omitempty"`
	Body       string              `json:"body,omitempty"`
	BodyJSON   string              `json:"body_json,omitempty"`
}

type GRPCResponse struct {
	Status   string              `json:"status"`
	Metadata map[string][]string `json:"metadata,omitempty"`
	Message  map[string]any      `json:"message,omitempty"`
}

type GRPCProto struct {
	External *GRPCExternalProto `json:"external,omitempty"`
	Internal *GRPCInternalProto `json:"internal,omitempty"`
}

type GRPCExternalProto struct {
	File      string `json:"file,omitempty"`
	BufModule string `json:"buf_module,omitempty"`
	Service   string `json:"service"`
}

type GRPCInternalProto struct {
	Package string       `json:"package"`
	Service string       `json:"service"`
	Methods []GRPCMethod `json:"methods"`
}

type GRPCMethod struct {
	Name     string      `json:"name"`
	Request  GRPCMessage `json:"request"`
	Response GRPCMessage `json:"response"`
}

type GRPCMessage struct {
	Fields []GRPCField `json:"fields,omitempty"`
}

type GRPCField struct {
	Name     string        `json:"name"`
	Type     GRPCFieldType `json:"type"`
	Repeated bool          `json:"repeated,omitempty"`
}

type GRPCFieldType string

const (
	GRPCFieldTypeString GRPCFieldType = "string"
	GRPCFieldTypeBool   GRPCFieldType = "bool"
	GRPCFieldTypeInt32  GRPCFieldType = "int32"
	GRPCFieldTypeInt64  GRPCFieldType = "int64"
	GRPCFieldTypeUint32 GRPCFieldType = "uint32"
	GRPCFieldTypeUint64 GRPCFieldType = "uint64"
	GRPCFieldTypeFloat  GRPCFieldType = "float"
	GRPCFieldTypeDouble GRPCFieldType = "double"
	GRPCFieldTypeBytes  GRPCFieldType = "bytes"
)
