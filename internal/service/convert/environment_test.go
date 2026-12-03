package convert

import (
	"reflect"
	"testing"
	"time"

	coremodel "github.com/e2engine/core/model"

	"github.com/e2engine/capabilities/model"
)

func TestEnvironmentSummaryFromCore(t *testing.T) {
	createdAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 10, 2, 11, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		src  *coremodel.Environment
		want model.EnvironmentSummary
	}{
		{
			name: "all fields",
			src: &coremodel.Environment{
				ID:          "env-1",
				Name:        "payment",
				Version:     "1.2.3",
				Description: "Payment environment",
				CreatedAt:   createdAt,
				UpdatedAt:   updatedAt,
			},
			want: model.EnvironmentSummary{
				ID:          "env-1",
				Name:        "payment",
				Version:     "1.2.3",
				Description: "Payment environment",
				CreatedAt:   createdAt,
				UpdatedAt:   updatedAt,
			},
		},
		{
			name: "zero values",
			src:  &coremodel.Environment{},
			want: model.EnvironmentSummary{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EnvironmentSummaryFromCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"EnvironmentSummaryFromCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestEnvironmentSummariesFromCore(t *testing.T) {
	tests := []struct {
		name string
		src  []coremodel.Environment
		want []model.EnvironmentSummary
	}{
		{
			name: "multiple environments",
			src: []coremodel.Environment{
				{
					ID:      "env-1",
					Name:    "payment",
					Version: "1.0.0",
				},
				{
					ID:      "env-2",
					Name:    "account",
					Version: "2.0.0",
				},
			},
			want: []model.EnvironmentSummary{
				{
					ID:      "env-1",
					Name:    "payment",
					Version: "1.0.0",
				},
				{
					ID:      "env-2",
					Name:    "account",
					Version: "2.0.0",
				},
			},
		},
		{
			name: "empty",
			src:  []coremodel.Environment{},
			want: []model.EnvironmentSummary{},
		},
		{
			name: "nil",
			src:  nil,
			want: []model.EnvironmentSummary{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EnvironmentSummariesFromCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"EnvironmentSummariesFromCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestEnvironmentFromCore(t *testing.T) {
	createdAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 10, 2, 11, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		src  *coremodel.Environment
		want model.Environment
	}{
		{
			name: "environment with services",
			src: &coremodel.Environment{
				ID:          "env-1",
				Name:        "payment",
				Version:     "1.0.0",
				Description: "Payment environment",
				CreatedAt:   createdAt,
				UpdatedAt:   updatedAt,
				Spec: coremodel.EnvironmentSpec{
					Services: []coremodel.ServiceSpec{
						{
							ID:           "payment-api",
							Kind:         coremodel.ServiceKindHTTP,
							Mode:         coremodel.ServiceModeReal,
							E2EnginePort: 8080,
							Target:       "http://localhost:8080",
						},
					},
				},
			},
			want: model.Environment{
				ID:          "env-1",
				Name:        "payment",
				Version:     "1.0.0",
				Description: "Payment environment",
				CreatedAt:   createdAt,
				UpdatedAt:   updatedAt,
				Services: []model.EnvironmentService{
					{
						ID:           "payment-api",
						Kind:         model.ServiceKindHTTP,
						Mode:         model.ServiceModeReal,
						E2EnginePort: 8080,
						Target:       "http://localhost:8080",
						Fixtures:     []model.Fixture{},
					},
				},
			},
		},
		{
			name: "environment without services",
			src: &coremodel.Environment{
				ID:   "env-1",
				Spec: coremodel.EnvironmentSpec{},
			},
			want: model.Environment{
				ID:       "env-1",
				Services: []model.EnvironmentService{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EnvironmentFromCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"EnvironmentFromCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestServiceFromCore(t *testing.T) {
	tests := []struct {
		name string
		src  *coremodel.ServiceSpec
		want model.EnvironmentService
	}{
		{
			name: "real HTTP service",
			src: &coremodel.ServiceSpec{
				ID:           "payment-api",
				Kind:         coremodel.ServiceKindHTTP,
				Mode:         coremodel.ServiceModeReal,
				E2EnginePort: 8080,
				Target:       "http://localhost:8080",
				RequestDefaults: &coremodel.RequestDefaults{
					Headers: map[string][]string{
						"Authorization": {"Bearer token"},
					},
					Metadata: map[string][]string{
						"authorization": {"Bearer token"},
					},
				},
			},
			want: model.EnvironmentService{
				ID:           "payment-api",
				Kind:         model.ServiceKindHTTP,
				Mode:         model.ServiceModeReal,
				E2EnginePort: 8080,
				Target:       "http://localhost:8080",
				RequestDefaults: &model.RequestDefaults{
					Headers: map[string][]string{
						"Authorization": {"Bearer token"},
					},
					Metadata: map[string][]string{
						"authorization": {"Bearer token"},
					},
				},
				Fixtures: []model.Fixture{},
			},
		},
		{
			name: "real GRPC service",
			src: &coremodel.ServiceSpec{
				ID:           "account",
				Kind:         coremodel.ServiceKindGRPC,
				Mode:         coremodel.ServiceModeReal,
				E2EnginePort: 50051,
				Target:       "localhost:50051",
				Proto: &coremodel.GRPCProtoSpec{
					External: &coremodel.GRPCExternalProtoSpec{
						File:    "account.proto",
						Service: "account.AccountService",
					},
				},
			},
			want: model.EnvironmentService{
				ID:           "account",
				Kind:         model.ServiceKindGRPC,
				Mode:         model.ServiceModeReal,
				E2EnginePort: 50051,
				Target:       "localhost:50051",
				Fixtures:     []model.Fixture{},
				Proto: &model.GRPCProto{
					External: &model.GRPCExternalProto{
						File:    "account.proto",
						Service: "account.AccountService",
					},
				},
			},
		},
		{
			name: "mocked HTTP service with fixture",
			src: &coremodel.ServiceSpec{
				ID:           "fraud",
				Kind:         coremodel.ServiceKindHTTP,
				Mode:         coremodel.ServiceModeMocked,
				E2EnginePort: 8081,
				Fixtures: []coremodel.FixtureSpec{
					{
						When: coremodel.FixtureWhen{
							HTTP: &coremodel.HTTPRequestPattern{
								Method: "POST",
								Path:   "/check",
								Body:   coreStringMatcher(`{"amount":100}`),
							},
						},
						Then: coremodel.FixtureThen{
							HTTP: &coremodel.HTTPResponse{
								StatusCode: 200,
								Body:       `{"approved":true}`,
							},
						},
					},
				},
			},
			want: model.EnvironmentService{
				ID:           "fraud",
				Kind:         model.ServiceKindHTTP,
				Mode:         model.ServiceModeMocked,
				E2EnginePort: 8081,
				Fixtures: []model.Fixture{
					{
						When: model.FixtureWhen{
							HTTP: &model.HTTPRequestPattern{
								Method: "POST",
								Path:   "/check",
								Body:   stringMatcher(`{"amount":100}`),
							},
						},
						Then: model.FixtureThen{
							HTTP: &model.HTTPResponse{
								StatusCode: 200,
								Body:       `{"approved":true}`,
							},
						},
					},
				},
			},
		},
		{
			name: "zero values",
			src:  &coremodel.ServiceSpec{},
			want: model.EnvironmentService{
				Fixtures: []model.Fixture{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ServiceFromCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"ServiceFromCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestFixtureFromCore(t *testing.T) {
	tests := []struct {
		name string
		src  coremodel.FixtureSpec
		want model.Fixture
	}{
		{
			name: "HTTP fixture",
			src: coremodel.FixtureSpec{
				When: coremodel.FixtureWhen{
					HTTP: &coremodel.HTTPRequestPattern{
						Method:  "POST",
						Path:    "/payments",
						Headers: coreStringMatcherMap("Content-Type", "application/json"),
						Body:    coreStringMatcher(`{"amount":100}`),
					},
				},
				Then: coremodel.FixtureThen{
					HTTP: &coremodel.HTTPResponse{
						StatusCode: 201,
						Headers: map[string][]string{
							"X-Request-ID": {"123"},
						},
						BodyJSON: `{"id":"payment-1"}`,
					},
				},
			},
			want: model.Fixture{
				When: model.FixtureWhen{
					HTTP: &model.HTTPRequestPattern{
						Method: "POST",
						Path:   "/payments",
						Headers: map[string][]model.StringMatcher{
							"Content-Type": {{Operator: model.StringMatchOperatorEquals, Value: "application/json"}},
						},
						Body: stringMatcher(`{"amount":100}`),
					},
				},
				Then: model.FixtureThen{
					HTTP: &model.HTTPResponse{
						StatusCode: 201,
						Headers: map[string][]string{
							"X-Request-ID": {"123"},
						},
						BodyJSON: `{"id":"payment-1"}`,
					},
				},
			},
		},
		{
			name: "GRPC fixture",
			src: coremodel.FixtureSpec{
				When: coremodel.FixtureWhen{
					GRPC: &coremodel.GRPCRequestPattern{
						Method:  "GetAccount",
						Message: coreGRPCMessageMatcher(`{"id":"account-1"}`),
					},
				},
				Then: coremodel.FixtureThen{
					GRPC: &coremodel.GRPCResponse{
						Status:   "OK",
						Metadata: map[string][]string{"trailer": {"value"}},
						Message: map[string]any{
							"balance": float64(100),
						},
					},
				},
			},
			want: model.Fixture{
				When: model.FixtureWhen{
					GRPC: &model.GRPCRequestPattern{
						Method:  "GetAccount",
						Message: grpcMessageMatcher(`{"id":"account-1"}`),
					},
				},
				Then: model.FixtureThen{
					GRPC: &model.GRPCResponse{
						Status:   "OK",
						Metadata: map[string][]string{"trailer": {"value"}},
						Message: map[string]any{
							"balance": float64(100),
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FixtureFromCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"FixtureFromCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestGRPCProtoFromCore(t *testing.T) {
	tests := []struct {
		name string
		src  *coremodel.GRPCProtoSpec
		want *model.GRPCProto
	}{
		{
			name: "nil",
			src:  nil,
			want: nil,
		},
		{
			name: "external file",
			src: &coremodel.GRPCProtoSpec{
				External: &coremodel.GRPCExternalProtoSpec{
					File:    "account.proto",
					Service: "account.AccountService",
				},
			},
			want: &model.GRPCProto{
				External: &model.GRPCExternalProto{
					File:    "account.proto",
					Service: "account.AccountService",
				},
			},
		},
		{
			name: "external buf module",
			src: &coremodel.GRPCProtoSpec{
				External: &coremodel.GRPCExternalProtoSpec{
					BufModule: "buf.build/e2engine/account",
					Service:   "account.AccountService",
				},
			},
			want: &model.GRPCProto{
				External: &model.GRPCExternalProto{
					BufModule: "buf.build/e2engine/account",
					Service:   "account.AccountService",
				},
			},
		},
		{
			name: "internal",
			src: &coremodel.GRPCProtoSpec{
				Internal: &coremodel.GRPCInternalProtoSpec{
					Package: "account",
					Service: "AccountService",
					Methods: []coremodel.GRPCMethodSpec{
						{
							Name: "GetAccount",
							Request: coremodel.GRPCMessageSpec{
								Fields: []coremodel.GRPCFieldSpec{
									{
										Name: "id",
										Type: coremodel.GRPCFieldTypeString,
									},
								},
							},
							Response: coremodel.GRPCMessageSpec{
								Fields: []coremodel.GRPCFieldSpec{
									{
										Name: "balance",
										Type: coremodel.GRPCFieldTypeInt64,
									},
									{
										Name:     "tags",
										Type:     coremodel.GRPCFieldTypeString,
										Repeated: true,
									},
								},
							},
						},
					},
				},
			},
			want: &model.GRPCProto{
				Internal: &model.GRPCInternalProto{
					Package: "account",
					Service: "AccountService",
					Methods: []model.GRPCMethod{
						{
							Name: "GetAccount",
							Request: model.GRPCMessage{
								Fields: []model.GRPCField{
									{
										Name: "id",
										Type: model.GRPCFieldTypeString,
									},
								},
							},
							Response: model.GRPCMessage{
								Fields: []model.GRPCField{
									{
										Name: "balance",
										Type: model.GRPCFieldTypeInt64,
									},
									{
										Name:     "tags",
										Type:     model.GRPCFieldTypeString,
										Repeated: true,
									},
								},
							},
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GRPCProtoFromCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"GRPCProtoFromCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestPointerConvertersFromCore_Nil(t *testing.T) {
	tests := []struct {
		name string
		run  func() any
	}{
		{
			name: "service defaults",
			run: func() any {
				return RequestDefaultsFromCore(nil)
			},
		},
		{
			name: "HTTP fixture when",
			run: func() any {
				return HTTPRequestPatternFromCore(nil)
			},
		},
		{
			name: "HTTP fixture then",
			run: func() any {
				return HTTPResponseFromCore(nil)
			},
		},
		{
			name: "GRPC fixture when",
			run: func() any {
				return GRPCRequestPatternFromCore(nil)
			},
		},
		{
			name: "GRPC fixture then",
			run: func() any {
				return GRPCResponseFromCore(nil)
			},
		},
		{
			name: "GRPC proto",
			run: func() any {
				return GRPCProtoFromCore(nil)
			},
		},
		{
			name: "GRPC external proto",
			run: func() any {
				return GRPCExternalProtoFromCore(nil)
			},
		},
		{
			name: "GRPC internal proto",
			run: func() any {
				return GRPCInternalProtoFromCore(nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.run()

			if !isNil(got) {
				t.Errorf("converter returned %#v, want nil", got)
			}
		})
	}
}

func TestServicesToCore(t *testing.T) {
	tests := []struct {
		name string
		src  []model.EnvironmentService
		want []coremodel.ServiceSpec
	}{
		{
			name: "multiple services",
			src: []model.EnvironmentService{
				{
					ID:           "payment-api",
					Kind:         model.ServiceKindHTTP,
					Mode:         model.ServiceModeReal,
					E2EnginePort: 8080,
					Target:       "http://localhost:8080",
				},
				{
					ID:           "account",
					Kind:         model.ServiceKindGRPC,
					Mode:         model.ServiceModeReal,
					E2EnginePort: 50051,
					Target:       "localhost:50051",
				},
			},
			want: []coremodel.ServiceSpec{
				{
					ID:           "payment-api",
					Kind:         coremodel.ServiceKindHTTP,
					Mode:         coremodel.ServiceModeReal,
					E2EnginePort: 8080,
					Target:       "http://localhost:8080",
					Fixtures:     []coremodel.FixtureSpec{},
				},
				{
					ID:           "account",
					Kind:         coremodel.ServiceKindGRPC,
					Mode:         coremodel.ServiceModeReal,
					E2EnginePort: 50051,
					Target:       "localhost:50051",
					Fixtures:     []coremodel.FixtureSpec{},
				},
			},
		},
		{
			name: "empty",
			src:  []model.EnvironmentService{},
			want: []coremodel.ServiceSpec{},
		},
		{
			name: "nil",
			src:  nil,
			want: []coremodel.ServiceSpec{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ServicesToCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"ServicesToCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestServiceToCore(t *testing.T) {
	tests := []struct {
		name string
		src  *model.EnvironmentService
		want coremodel.ServiceSpec
	}{
		{
			name: "real HTTP service",
			src: &model.EnvironmentService{
				ID:           "payment-api",
				Kind:         model.ServiceKindHTTP,
				Mode:         model.ServiceModeReal,
				E2EnginePort: 8080,
				Target:       "http://localhost:8080",
				RequestDefaults: &model.RequestDefaults{
					Headers: map[string][]string{
						"Authorization": {"Bearer token"},
					},
					Metadata: map[string][]string{
						"authorization": {"Bearer token"},
					},
				},
			},
			want: coremodel.ServiceSpec{
				ID:           "payment-api",
				Kind:         coremodel.ServiceKindHTTP,
				Mode:         coremodel.ServiceModeReal,
				E2EnginePort: 8080,
				Target:       "http://localhost:8080",
				RequestDefaults: &coremodel.RequestDefaults{
					Headers: map[string][]string{
						"Authorization": {"Bearer token"},
					},
					Metadata: map[string][]string{
						"authorization": {"Bearer token"},
					},
				},
				Fixtures: []coremodel.FixtureSpec{},
			},
		},
		{
			name: "real GRPC service",
			src: &model.EnvironmentService{
				ID:           "account",
				Kind:         model.ServiceKindGRPC,
				Mode:         model.ServiceModeReal,
				E2EnginePort: 50051,
				Target:       "localhost:50051",
				Proto: &model.GRPCProto{
					External: &model.GRPCExternalProto{
						File:    "account.proto",
						Service: "account.AccountService",
					},
				},
			},
			want: coremodel.ServiceSpec{
				ID:           "account",
				Kind:         coremodel.ServiceKindGRPC,
				Mode:         coremodel.ServiceModeReal,
				E2EnginePort: 50051,
				Target:       "localhost:50051",
				Fixtures:     []coremodel.FixtureSpec{},
				Proto: &coremodel.GRPCProtoSpec{
					External: &coremodel.GRPCExternalProtoSpec{
						File:    "account.proto",
						Service: "account.AccountService",
					},
				},
			},
		},
		{
			name: "mocked HTTP service with fixture",
			src: &model.EnvironmentService{
				ID:           "fraud",
				Kind:         model.ServiceKindHTTP,
				Mode:         model.ServiceModeMocked,
				E2EnginePort: 8081,
				Fixtures: []model.Fixture{
					{
						When: model.FixtureWhen{
							HTTP: &model.HTTPRequestPattern{
								Method: "POST",
								Path:   "/check",
								Body:   stringMatcher(`{"amount":100}`),
							},
						},
						Then: model.FixtureThen{
							HTTP: &model.HTTPResponse{
								StatusCode: 200,
								Body:       `{"approved":true}`,
							},
						},
					},
				},
			},
			want: coremodel.ServiceSpec{
				ID:           "fraud",
				Kind:         coremodel.ServiceKindHTTP,
				Mode:         coremodel.ServiceModeMocked,
				E2EnginePort: 8081,
				Fixtures: []coremodel.FixtureSpec{
					{
						When: coremodel.FixtureWhen{
							HTTP: &coremodel.HTTPRequestPattern{
								Method: "POST",
								Path:   "/check",
								Body:   coreStringMatcher(`{"amount":100}`),
							},
						},
						Then: coremodel.FixtureThen{
							HTTP: &coremodel.HTTPResponse{
								StatusCode: 200,
								Body:       `{"approved":true}`,
							},
						},
					},
				},
			},
		},
		{
			name: "zero values",
			src:  &model.EnvironmentService{},
			want: coremodel.ServiceSpec{
				Fixtures: []coremodel.FixtureSpec{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ServiceToCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"ServiceToCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestFixtureToCore(t *testing.T) {
	tests := []struct {
		name string
		src  model.Fixture
		want coremodel.FixtureSpec
	}{
		{
			name: "HTTP fixture",
			src: model.Fixture{
				When: model.FixtureWhen{
					HTTP: &model.HTTPRequestPattern{
						Method: "POST",
						Path:   "/payments",
						Headers: map[string][]model.StringMatcher{
							"Content-Type": {{Operator: model.StringMatchOperatorEquals, Value: "application/json"}},
						},
						Body: stringMatcher(`{"amount":100}`),
					},
				},
				Then: model.FixtureThen{
					HTTP: &model.HTTPResponse{
						StatusCode: 201,
						Headers: map[string][]string{
							"X-Request-ID": {"123"},
						},
						BodyJSON: `{"id":"payment-1"}`,
					},
				},
			},
			want: coremodel.FixtureSpec{
				When: coremodel.FixtureWhen{
					HTTP: &coremodel.HTTPRequestPattern{
						Method:  "POST",
						Path:    "/payments",
						Headers: coreStringMatcherMap("Content-Type", "application/json"),
						Body:    coreStringMatcher(`{"amount":100}`),
					},
				},
				Then: coremodel.FixtureThen{
					HTTP: &coremodel.HTTPResponse{
						StatusCode: 201,
						Headers: map[string][]string{
							"X-Request-ID": {"123"},
						},
						BodyJSON: `{"id":"payment-1"}`,
					},
				},
			},
		},
		{
			name: "GRPC fixture",
			src: model.Fixture{
				When: model.FixtureWhen{
					GRPC: &model.GRPCRequestPattern{
						Method:  "GetAccount",
						Message: grpcMessageMatcher(`{"id":"account-1"}`),
					},
				},
				Then: model.FixtureThen{
					GRPC: &model.GRPCResponse{
						Status:   "OK",
						Metadata: map[string][]string{"trailer": {"value"}},
						Message: map[string]any{
							"balance": float64(100),
						},
					},
				},
			},
			want: coremodel.FixtureSpec{
				When: coremodel.FixtureWhen{
					GRPC: &coremodel.GRPCRequestPattern{
						Method:  "GetAccount",
						Message: coreGRPCMessageMatcher(`{"id":"account-1"}`),
					},
				},
				Then: coremodel.FixtureThen{
					GRPC: &coremodel.GRPCResponse{
						Status:   "OK",
						Metadata: map[string][]string{"trailer": {"value"}},
						Message: map[string]any{
							"balance": float64(100),
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FixtureToCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"FixtureToCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestGRPCProtoToCore(t *testing.T) {
	tests := []struct {
		name string
		src  *model.GRPCProto
		want *coremodel.GRPCProtoSpec
	}{
		{
			name: "nil",
			src:  nil,
			want: nil,
		},
		{
			name: "external file",
			src: &model.GRPCProto{
				External: &model.GRPCExternalProto{
					File:    "account.proto",
					Service: "account.AccountService",
				},
			},
			want: &coremodel.GRPCProtoSpec{
				External: &coremodel.GRPCExternalProtoSpec{
					File:    "account.proto",
					Service: "account.AccountService",
				},
			},
		},
		{
			name: "external buf module",
			src: &model.GRPCProto{
				External: &model.GRPCExternalProto{
					BufModule: "buf.build/e2engine/account",
					Service:   "account.AccountService",
				},
			},
			want: &coremodel.GRPCProtoSpec{
				External: &coremodel.GRPCExternalProtoSpec{
					BufModule: "buf.build/e2engine/account",
					Service:   "account.AccountService",
				},
			},
		},
		{
			name: "internal",
			src: &model.GRPCProto{
				Internal: &model.GRPCInternalProto{
					Package: "account",
					Service: "AccountService",
					Methods: []model.GRPCMethod{
						{
							Name: "GetAccount",
							Request: model.GRPCMessage{
								Fields: []model.GRPCField{
									{
										Name: "id",
										Type: model.GRPCFieldTypeString,
									},
								},
							},
							Response: model.GRPCMessage{
								Fields: []model.GRPCField{
									{
										Name: "balance",
										Type: model.GRPCFieldTypeInt64,
									},
									{
										Name:     "tags",
										Type:     model.GRPCFieldTypeString,
										Repeated: true,
									},
								},
							},
						},
					},
				},
			},
			want: &coremodel.GRPCProtoSpec{
				Internal: &coremodel.GRPCInternalProtoSpec{
					Package: "account",
					Service: "AccountService",
					Methods: []coremodel.GRPCMethodSpec{
						{
							Name: "GetAccount",
							Request: coremodel.GRPCMessageSpec{
								Fields: []coremodel.GRPCFieldSpec{
									{
										Name: "id",
										Type: coremodel.GRPCFieldTypeString,
									},
								},
							},
							Response: coremodel.GRPCMessageSpec{
								Fields: []coremodel.GRPCFieldSpec{
									{
										Name: "balance",
										Type: coremodel.GRPCFieldTypeInt64,
									},
									{
										Name:     "tags",
										Type:     coremodel.GRPCFieldTypeString,
										Repeated: true,
									},
								},
							},
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GRPCProtoToCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"GRPCProtoToCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestPointerConvertersToCore_Nil(t *testing.T) {
	tests := []struct {
		name string
		run  func() any
	}{
		{
			name: "service defaults",
			run: func() any {
				return RequestDefaultsToCore(nil)
			},
		},
		{
			name: "HTTP fixture when",
			run: func() any {
				return HTTPRequestPatternToCore(nil)
			},
		},
		{
			name: "HTTP fixture then",
			run: func() any {
				return HTTPResponseToCore(nil)
			},
		},
		{
			name: "GRPC fixture when",
			run: func() any {
				return GRPCRequestPatternToCore(nil)
			},
		},
		{
			name: "GRPC fixture then",
			run: func() any {
				return GRPCResponseToCore(nil)
			},
		},
		{
			name: "GRPC proto",
			run: func() any {
				return GRPCProtoToCore(nil)
			},
		},
		{
			name: "GRPC external proto",
			run: func() any {
				return GRPCExternalProtoToCore(nil)
			},
		},
		{
			name: "GRPC internal proto",
			run: func() any {
				return GRPCInternalProtoToCore(nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.run()

			if !isNil(got) {
				t.Errorf("converter returned %#v, want nil", got)
			}
		})
	}
}

func isNil(v any) bool {
	if v == nil {
		return true
	}

	value := reflect.ValueOf(v)

	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map,
		reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
