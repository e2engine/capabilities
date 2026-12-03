package convert

import (
	"reflect"
	"testing"
	"time"

	coremodel "github.com/e2engine/core/model"
	corematcher "github.com/e2engine/core/model/matcher"

	"github.com/e2engine/capabilities/model"
)

func TestTestSummaryFromCore(t *testing.T) {
	createdAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 10, 2, 11, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		src  *coremodel.Test
		want model.TestSummary
	}{
		{
			name: "all fields",
			src: &coremodel.Test{
				ID:          "test-1",
				Name:        "create-payment",
				Version:     "1.2.3",
				Description: "Creates a payment",
				Spec: coremodel.TestSpec{
					Tags: []string{"payment", "smoke"},
				},
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
			want: model.TestSummary{
				ID:          "test-1",
				Name:        "create-payment",
				Version:     "1.2.3",
				Description: "Creates a payment",
				Tags:        []string{"payment", "smoke"},
				CreatedAt:   createdAt,
				UpdatedAt:   updatedAt,
			},
		},
		{
			name: "zero values",
			src:  &coremodel.Test{},
			want: model.TestSummary{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TestSummaryFromCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"TestSummaryFromCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestTestSummariesFromCore(t *testing.T) {
	tests := []struct {
		name string
		src  []coremodel.Test
		want []model.TestSummary
	}{
		{
			name: "multiple tests",
			src: []coremodel.Test{
				{
					ID:      "test-1",
					Name:    "create-payment",
					Version: "1.0.0",
					Spec: coremodel.TestSpec{
						Tags: []string{"payment"},
					},
				},
				{
					ID:      "test-2",
					Name:    "get-account",
					Version: "2.0.0",
					Spec: coremodel.TestSpec{
						Tags: []string{"account"},
					},
				},
			},
			want: []model.TestSummary{
				{
					ID:      "test-1",
					Name:    "create-payment",
					Version: "1.0.0",
					Tags:    []string{"payment"},
				},
				{
					ID:      "test-2",
					Name:    "get-account",
					Version: "2.0.0",
					Tags:    []string{"account"},
				},
			},
		},
		{
			name: "empty",
			src:  []coremodel.Test{},
			want: []model.TestSummary{},
		},
		{
			name: "nil",
			src:  nil,
			want: []model.TestSummary{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TestSummariesFromCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"TestSummariesFromCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestTestFromCore(t *testing.T) {
	createdAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 10, 2, 11, 0, 0, 0, time.UTC)

	httpCount := 1
	grpcCount := 2

	tests := []struct {
		name string
		src  *coremodel.Test
		want model.Test
	}{
		{
			name: "HTTP test",
			src: &coremodel.Test{
				ID:          "test-1",
				Name:        "create-payment",
				Version:     "1.0.0",
				Description: "Creates a payment",
				Spec: coremodel.TestSpec{
					Tags: []string{"payment", "smoke"},
					Request: coremodel.RequestSpec{
						HTTP: &coremodel.HTTPRequest{
							Method: "POST",
							URL:    "http://payment-api:8080/payments",
							Query: map[string][]string{
								"source": {"test"},
							},
							Headers: map[string][]string{
								"Content-Type":  {"application/json"},
								"Authorization": {"Bearer token"},
							},
							Body: `{"amount":100}`,
						},
					},
					Expect: coremodel.ExpectSpec{
						HTTP: &coremodel.HTTPResponsePattern{
							StatusCode: 201,
							Body:       coreStringMatcher(`{"status":"created"}`),
						},
						Calls: []coremodel.ServiceExpectedCalls{
							{
								ServiceID: "fraud-api",
								Count:     &httpCount,
								HTTP: &coremodel.HTTPRequestPattern{
									Method: "POST",
									Path:   "/check",
									Query: map[string][]string{
										"source": {"payment"},
									},
									Headers: coreStringMatcherMap("Content-Type", "application/json"),
									Body:    coreStringMatcher(`{"amount":100}`),
								},
							},
						},
					},
				},
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
			want: model.Test{
				ID:          "test-1",
				Name:        "create-payment",
				Version:     "1.0.0",
				Description: "Creates a payment",
				Tags:        []string{"payment", "smoke"},
				Request: model.TestRequest{
					HTTP: &model.HTTPRequest{
						Method: "POST",
						URL:    "http://payment-api:8080/payments",
						Query: map[string][]string{
							"source": {"test"},
						},
						Headers: map[string][]string{
							"Content-Type":  {"application/json"},
							"Authorization": {"Bearer token"},
						},
						Body: `{"amount":100}`,
					},
				},
				Expect: model.TestExpect{
					HTTP: &model.HTTPResponsePattern{
						StatusCode: 201,
						Body:       stringMatcher(`{"status":"created"}`),
					},
					Calls: []model.ServiceExpectedCalls{
						{
							ServiceID: "fraud-api",
							Count:     &httpCount,
							HTTP: &model.HTTPRequestPattern{
								Method: "POST",
								Path:   "/check",
								Query: map[string][]string{
									"source": {"payment"},
								},
								Headers: map[string][]model.StringMatcher{
									"Content-Type": {{Operator: model.StringMatchOperatorEquals, Value: "application/json"}},
								},
								Body: stringMatcher(`{"amount":100}`),
							},
						},
					},
				},
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
		},
		{
			name: "GRPC test",
			src: &coremodel.Test{
				ID:          "test-2",
				Name:        "get-account",
				Version:     "2.0.0",
				Description: "Gets an account",
				Spec: coremodel.TestSpec{
					Tags: []string{"account", "grpc"},
					Request: coremodel.RequestSpec{
						GRPC: &coremodel.GRPCRequest{
							Target:  "account:50051",
							Service: "account.AccountService",
							Method:  "GetAccount",
							Metadata: map[string][]string{
								"authorization": {"Bearer token"},
							},
							Message: map[string]any{
								"id": "account-1",
							},
						},
					},
					Expect: coremodel.ExpectSpec{
						GRPC: &coremodel.GRPCResponsePattern{
							Status:  "OK",
							Message: coreGRPCMessageMatcher(`{"id":"account-1","balance":100}`),
						},
						Calls: []coremodel.ServiceExpectedCalls{
							{
								ServiceID: "ledger",
								Count:     &grpcCount,
								GRPC: &coremodel.GRPCRequestPattern{
									Service:  "ledger.LedgerService",
									Method:   "GetEntries",
									Metadata: coreStringMatcherMap("x-request-id", "request-1"),
									Message:  coreGRPCMessageMatcher(`{"account_id":"account-1"}`),
								},
							},
						},
					},
				},
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
			want: model.Test{
				ID:          "test-2",
				Name:        "get-account",
				Version:     "2.0.0",
				Description: "Gets an account",
				Tags:        []string{"account", "grpc"},
				Request: model.TestRequest{
					GRPC: &model.GRPCRequest{
						Target:  "account:50051",
						Service: "account.AccountService",
						Method:  "GetAccount",
						Metadata: map[string][]string{
							"authorization": {"Bearer token"},
						},
						Message: map[string]any{
							"id": "account-1",
						},
					},
				},
				Expect: model.TestExpect{
					GRPC: &model.GRPCResponsePattern{
						Status:  "OK",
						Message: grpcMessageMatcher(`{"id":"account-1","balance":100}`),
					},
					Calls: []model.ServiceExpectedCalls{
						{
							ServiceID: "ledger",
							Count:     &grpcCount,
							GRPC: &model.GRPCRequestPattern{
								Service: "ledger.LedgerService",
								Method:  "GetEntries",
								Metadata: map[string][]model.StringMatcher{
									"x-request-id": {{Operator: model.StringMatchOperatorEquals, Value: "request-1"}},
								},
								Message: grpcMessageMatcher(`{"account_id":"account-1"}`),
							},
						},
					},
				},
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
		},
		{
			name: "zero values",
			src:  &coremodel.Test{},
			want: model.Test{
				Expect: model.TestExpect{
					Calls: []model.ServiceExpectedCalls{},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TestFromCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"TestFromCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestTestRequestFromCore(t *testing.T) {
	tests := []struct {
		name string
		src  coremodel.RequestSpec
		want model.TestRequest
	}{
		{
			name: "HTTP",
			src: coremodel.RequestSpec{
				HTTP: &coremodel.HTTPRequest{
					Method: "PUT",
					URL:    "https://example.com/resource",
					Query: map[string][]string{
						"version": {"1"},
					},
					Headers: map[string][]string{
						"Content-Type": {"application/json"},
					},
					BodyJSON: `{"value":"updated"}`,
				},
			},
			want: model.TestRequest{
				HTTP: &model.HTTPRequest{
					Method: "PUT",
					URL:    "https://example.com/resource",
					Query: map[string][]string{
						"version": {"1"},
					},
					Headers: map[string][]string{
						"Content-Type": {"application/json"},
					},
					BodyJSON: `{"value":"updated"}`,
				},
			},
		},
		{
			name: "GRPC",
			src: coremodel.RequestSpec{
				GRPC: &coremodel.GRPCRequest{
					Target: "localhost:50051",
					Proto: &coremodel.GRPCProtoSpec{
						External: &coremodel.GRPCExternalProtoSpec{
							File: "service.proto", Service: "example.Service",
						},
					},
					Service: "example.Service",
					Method:  "Get",
					Metadata: map[string][]string{
						"authorization": {"Bearer token"},
					},
					Message: map[string]any{
						"id": "123",
					},
				},
			},
			want: model.TestRequest{
				GRPC: &model.GRPCRequest{
					Target: "localhost:50051",
					Proto: &model.GRPCProto{
						External: &model.GRPCExternalProto{
							File: "service.proto", Service: "example.Service",
						},
					},
					Service: "example.Service",
					Method:  "Get",
					Metadata: map[string][]string{
						"authorization": {"Bearer token"},
					},
					Message: map[string]any{
						"id": "123",
					},
				},
			},
		},
		{
			name: "zero values",
			src:  coremodel.RequestSpec{},
			want: model.TestRequest{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TestRequestFromCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"TestRequestFromCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestTestRequestToCore(t *testing.T) {
	tests := []struct {
		name string
		src  model.TestRequest
		want coremodel.RequestSpec
	}{
		{
			name: "HTTP",
			src: model.TestRequest{
				HTTP: &model.HTTPRequest{
					Method: "PUT",
					URL:    "https://example.com/resource",
					Query: map[string][]string{
						"version": {"1"},
					},
					Headers: map[string][]string{
						"Content-Type": {"application/json"},
					},
					BodyJSON: `{"value":"updated"}`,
				},
			},
			want: coremodel.RequestSpec{
				HTTP: &coremodel.HTTPRequest{
					Method: "PUT",
					URL:    "https://example.com/resource",
					Query: map[string][]string{
						"version": {"1"},
					},
					Headers: map[string][]string{
						"Content-Type": {"application/json"},
					},
					BodyJSON: `{"value":"updated"}`,
				},
			},
		},
		{
			name: "GRPC",
			src: model.TestRequest{
				GRPC: &model.GRPCRequest{
					Target: "localhost:50051",
					Proto: &model.GRPCProto{
						External: &model.GRPCExternalProto{
							File: "service.proto", Service: "example.Service",
						},
					},
					Service: "example.Service",
					Method:  "Get",
					Metadata: map[string][]string{
						"authorization": {"Bearer token"},
					},
					Message: map[string]any{
						"id": "123",
					},
				},
			},
			want: coremodel.RequestSpec{
				GRPC: &coremodel.GRPCRequest{
					Target: "localhost:50051",
					Proto: &coremodel.GRPCProtoSpec{
						External: &coremodel.GRPCExternalProtoSpec{
							File: "service.proto", Service: "example.Service",
						},
					},
					Service: "example.Service",
					Method:  "Get",
					Metadata: map[string][]string{
						"authorization": {"Bearer token"},
					},
					Message: map[string]any{
						"id": "123",
					},
				},
			},
		},
		{
			name: "zero values",
			src:  model.TestRequest{},
			want: coremodel.RequestSpec{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TestRequestToCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"TestRequestToCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestTestExpectFromCore(t *testing.T) {
	httpCount := 1
	grpcCount := 2

	tests := []struct {
		name string
		src  coremodel.ExpectSpec
		want model.TestExpect
	}{
		{
			name: "HTTP with call",
			src: coremodel.ExpectSpec{
				HTTP: &coremodel.HTTPResponsePattern{
					StatusCode: 200,
					BodyJSON:   coreStringMatcher(`{"ok":true}`),
				},
				Calls: []coremodel.ServiceExpectedCalls{
					{
						ServiceID: "audit",
						Count:     &httpCount,
						HTTP: &coremodel.HTTPRequestPattern{
							Method: "POST",
							Path:   "/events",
							Query: map[string][]string{
								"type": {"payment"},
							},
							Headers: coreStringMatcherMap("Content-Type", "application/json"),
							Body:    coreStringMatcher(`{"event":"created"}`),
						},
					},
				},
			},
			want: model.TestExpect{
				HTTP: &model.HTTPResponsePattern{
					StatusCode: 200,
					BodyJSON:   stringMatcher(`{"ok":true}`),
				},
				Calls: []model.ServiceExpectedCalls{
					{
						ServiceID: "audit",
						Count:     &httpCount,
						HTTP: &model.HTTPRequestPattern{
							Method: "POST",
							Path:   "/events",
							Query: map[string][]string{
								"type": {"payment"},
							},
							Headers: map[string][]model.StringMatcher{
								"Content-Type": {{Operator: model.StringMatchOperatorEquals, Value: "application/json"}},
							},
							Body: stringMatcher(`{"event":"created"}`),
						},
					},
				},
			},
		},
		{
			name: "GRPC with call",
			src: coremodel.ExpectSpec{
				GRPC: &coremodel.GRPCResponsePattern{
					Status: "NotFound",
					Metadata: map[string][]corematcher.String{
						"trailer": {{Operator: corematcher.StringMatchOperatorExists}},
					},
					Message: coreGRPCMessageMatcher(`{"message":"account not found"}`),
				},
				Calls: []coremodel.ServiceExpectedCalls{
					{
						ServiceID: "directory",
						Count:     &grpcCount,
						GRPC: &coremodel.GRPCRequestPattern{
							Service:  "directory.DirectoryService",
							Method:   "Find",
							Metadata: coreStringMatcherMap("x-request-id", "123"),
							Message:  coreGRPCMessageMatcher(`{"id":"account-1"}`),
						},
					},
				},
			},
			want: model.TestExpect{
				GRPC: &model.GRPCResponsePattern{
					Status: "NotFound",
					Metadata: map[string][]model.StringMatcher{
						"trailer": {{Operator: model.StringMatchOperatorExists}},
					},
					Message: grpcMessageMatcher(`{"message":"account not found"}`),
				},
				Calls: []model.ServiceExpectedCalls{
					{
						ServiceID: "directory",
						Count:     &grpcCount,
						GRPC: &model.GRPCRequestPattern{
							Service: "directory.DirectoryService",
							Method:  "Find",
							Metadata: map[string][]model.StringMatcher{
								"x-request-id": {{Operator: model.StringMatchOperatorEquals, Value: "123"}},
							},
							Message: grpcMessageMatcher(`{"id":"account-1"}`),
						},
					},
				},
			},
		},
		{
			name: "zero values",
			src:  coremodel.ExpectSpec{},
			want: model.TestExpect{
				Calls: []model.ServiceExpectedCalls{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TestExpectFromCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"TestExpectFromCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestTestExpectToCore(t *testing.T) {
	httpCount := 1
	grpcCount := 2

	tests := []struct {
		name string
		src  model.TestExpect
		want coremodel.ExpectSpec
	}{
		{
			name: "HTTP with call",
			src: model.TestExpect{
				HTTP: &model.HTTPResponsePattern{
					StatusCode: 200,
					BodyJSON:   stringMatcher(`{"ok":true}`),
				},
				Calls: []model.ServiceExpectedCalls{
					{
						ServiceID: "audit",
						Count:     &httpCount,
						HTTP: &model.HTTPRequestPattern{
							Method: "POST",
							Path:   "/events",
							Query: map[string][]string{
								"type": {"payment"},
							},
							Headers: map[string][]model.StringMatcher{
								"Content-Type": {{Operator: model.StringMatchOperatorEquals, Value: "application/json"}},
							},
							Body: stringMatcher(`{"event":"created"}`),
						},
					},
				},
			},
			want: coremodel.ExpectSpec{
				HTTP: &coremodel.HTTPResponsePattern{
					StatusCode: 200,
					BodyJSON:   coreStringMatcher(`{"ok":true}`),
				},
				Calls: []coremodel.ServiceExpectedCalls{
					{
						ServiceID: "audit",
						Count:     &httpCount,
						HTTP: &coremodel.HTTPRequestPattern{
							Method: "POST",
							Path:   "/events",
							Query: map[string][]string{
								"type": {"payment"},
							},
							Headers: coreStringMatcherMap("Content-Type", "application/json"),
							Body:    coreStringMatcher(`{"event":"created"}`),
						},
					},
				},
			},
		},
		{
			name: "GRPC with call",
			src: model.TestExpect{
				GRPC: &model.GRPCResponsePattern{
					Status: "NotFound",
					Metadata: map[string][]model.StringMatcher{
						"trailer": {{Operator: model.StringMatchOperatorExists}},
					},
					Message: grpcMessageMatcher(`{"message":"account not found"}`),
				},
				Calls: []model.ServiceExpectedCalls{
					{
						ServiceID: "directory",
						Count:     &grpcCount,
						GRPC: &model.GRPCRequestPattern{
							Service: "directory.DirectoryService",
							Method:  "Find",
							Metadata: map[string][]model.StringMatcher{
								"x-request-id": {{Operator: model.StringMatchOperatorEquals, Value: "123"}},
							},
							Message: grpcMessageMatcher(`{"id":"account-1"}`),
						},
					},
				},
			},
			want: coremodel.ExpectSpec{
				GRPC: &coremodel.GRPCResponsePattern{
					Status: "NotFound",
					Metadata: map[string][]corematcher.String{
						"trailer": {{Operator: corematcher.StringMatchOperatorExists}},
					},
					Message: coreGRPCMessageMatcher(`{"message":"account not found"}`),
				},
				Calls: []coremodel.ServiceExpectedCalls{
					{
						ServiceID: "directory",
						Count:     &grpcCount,
						GRPC: &coremodel.GRPCRequestPattern{
							Service:  "directory.DirectoryService",
							Method:   "Find",
							Metadata: coreStringMatcherMap("x-request-id", "123"),
							Message:  coreGRPCMessageMatcher(`{"id":"account-1"}`),
						},
					},
				},
			},
		},
		{
			name: "zero values",
			src:  model.TestExpect{},
			want: coremodel.ExpectSpec{
				Calls: []coremodel.ServiceExpectedCalls{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TestExpectToCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"TestExpectToCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestServiceExpectedCallsListFromCore(t *testing.T) {
	httpCount := 0
	grpcCount := 3

	tests := []struct {
		name string
		src  []coremodel.ServiceExpectedCalls
		want []model.ServiceExpectedCalls
	}{
		{
			name: "multiple expectations",
			src: []coremodel.ServiceExpectedCalls{
				{
					ServiceID: "http-service",
					Count:     &httpCount,
					HTTP: &coremodel.HTTPRequestPattern{
						Method: "GET",
						Path:   "/health",
						Query: map[string][]string{
							"verbose": {"true"},
						},
						Headers: coreStringMatcherMap("Accept", "application/json"),
						Body:    coreStringMatcher(`{"check":true}`),
					},
				},
				{
					ServiceID: "grpc-service",
					Count:     &grpcCount,
					GRPC: &coremodel.GRPCRequestPattern{
						Service:  "health.HealthService",
						Method:   "Check",
						Metadata: coreStringMatcherMap("x-request-id", "request-1"),
						Message:  coreGRPCMessageMatcher(`{"service":"payment"}`),
					},
				},
			},
			want: []model.ServiceExpectedCalls{
				{
					ServiceID: "http-service",
					Count:     &httpCount,
					HTTP: &model.HTTPRequestPattern{
						Method: "GET",
						Path:   "/health",
						Query: map[string][]string{
							"verbose": {"true"},
						},
						Headers: map[string][]model.StringMatcher{
							"Accept": {{Operator: model.StringMatchOperatorEquals, Value: "application/json"}},
						},
						Body: stringMatcher(`{"check":true}`),
					},
				},
				{
					ServiceID: "grpc-service",
					Count:     &grpcCount,
					GRPC: &model.GRPCRequestPattern{
						Service: "health.HealthService",
						Method:  "Check",
						Metadata: map[string][]model.StringMatcher{
							"x-request-id": {{Operator: model.StringMatchOperatorEquals, Value: "request-1"}},
						},
						Message: grpcMessageMatcher(`{"service":"payment"}`),
					},
				},
			},
		},
		{
			name: "empty",
			src:  []coremodel.ServiceExpectedCalls{},
			want: []model.ServiceExpectedCalls{},
		},
		{
			name: "nil",
			src:  nil,
			want: []model.ServiceExpectedCalls{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ServiceExpectedCallsListFromCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"ServiceExpectedCallsListFromCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestServiceExpectedCallsListToCore(t *testing.T) {
	httpCount := 0
	grpcCount := 3

	tests := []struct {
		name string
		src  []model.ServiceExpectedCalls
		want []coremodel.ServiceExpectedCalls
	}{
		{
			name: "multiple expectations",
			src: []model.ServiceExpectedCalls{
				{
					ServiceID: "http-service",
					Count:     &httpCount,
					HTTP: &model.HTTPRequestPattern{
						Method: "GET",
						Path:   "/health",
						Query: map[string][]string{
							"verbose": {"true"},
						},
						Headers: map[string][]model.StringMatcher{
							"Accept": {{Operator: model.StringMatchOperatorEquals, Value: "application/json"}},
						},
						Body: stringMatcher(`{"check":true}`),
					},
				},
				{
					ServiceID: "grpc-service",
					Count:     &grpcCount,
					GRPC: &model.GRPCRequestPattern{
						Service: "health.HealthService",
						Method:  "Check",
						Metadata: map[string][]model.StringMatcher{
							"x-request-id": {{Operator: model.StringMatchOperatorEquals, Value: "request-1"}},
						},
						Message: grpcMessageMatcher(`{"service":"payment"}`),
					},
				},
			},
			want: []coremodel.ServiceExpectedCalls{
				{
					ServiceID: "http-service",
					Count:     &httpCount,
					HTTP: &coremodel.HTTPRequestPattern{
						Method: "GET",
						Path:   "/health",
						Query: map[string][]string{
							"verbose": {"true"},
						},
						Headers: coreStringMatcherMap("Accept", "application/json"),
						Body:    coreStringMatcher(`{"check":true}`),
					},
				},
				{
					ServiceID: "grpc-service",
					Count:     &grpcCount,
					GRPC: &coremodel.GRPCRequestPattern{
						Service:  "health.HealthService",
						Method:   "Check",
						Metadata: coreStringMatcherMap("x-request-id", "request-1"),
						Message:  coreGRPCMessageMatcher(`{"service":"payment"}`),
					},
				},
			},
		},
		{
			name: "empty",
			src:  []model.ServiceExpectedCalls{},
			want: []coremodel.ServiceExpectedCalls{},
		},
		{
			name: "nil",
			src:  nil,
			want: []coremodel.ServiceExpectedCalls{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ServiceExpectedCallsListToCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"ServiceExpectedCallsListToCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestTestPointerConvertersFromCore_Nil(t *testing.T) {
	tests := []struct {
		name string
		run  func() any
	}{
		{
			name: "HTTP request",
			run: func() any {
				return HTTPRequestFromCore(nil)
			},
		},
		{
			name: "HTTP expect",
			run: func() any {
				return HTTPResponsePatternFromCore(nil)
			},
		},
		{
			name: "GRPC request",
			run: func() any {
				return GRPCRequestFromCore(nil)
			},
		},
		{
			name: "GRPC expect",
			run: func() any {
				return GRPCResponsePatternFromCore(nil)
			},
		},
		{
			name: "HTTP call expectation",
			run: func() any {
				return HTTPRequestPatternFromCore(nil)
			},
		},
		{
			name: "GRPC call expectation",
			run: func() any {
				return GRPCRequestPatternFromCore(nil)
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

func TestTestPointerConvertersToCore_Nil(t *testing.T) {
	tests := []struct {
		name string
		run  func() any
	}{
		{
			name: "HTTP request",
			run: func() any {
				return HTTPRequestToCore(nil)
			},
		},
		{
			name: "HTTP expect",
			run: func() any {
				return HTTPResponsePatternToCore(nil)
			},
		},
		{
			name: "GRPC request",
			run: func() any {
				return GRPCRequestToCore(nil)
			},
		},
		{
			name: "GRPC expect",
			run: func() any {
				return GRPCResponsePatternToCore(nil)
			},
		},
		{
			name: "HTTP call expectation",
			run: func() any {
				return HTTPRequestPatternToCore(nil)
			},
		},
		{
			name: "GRPC call expectation",
			run: func() any {
				return GRPCRequestPatternToCore(nil)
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

func TestServiceExpectedCallsFromCore_PreservesCountPointer(t *testing.T) {
	count := 0

	src := coremodel.ServiceExpectedCalls{
		ServiceID: "service",
		Count:     &count,
	}

	got := ServiceExpectedCallsFromCore(src)

	if got.Count == nil {
		t.Fatal("ServiceExpectedCallsFromCore() Count = nil, want non-nil")
	}

	if *got.Count != count {
		t.Errorf(
			"ServiceExpectedCallsFromCore() Count = %d, want %d",
			*got.Count,
			count,
		)
	}

	if got.Count != src.Count {
		t.Error("ServiceExpectedCallsFromCore() did not preserve Count pointer")
	}
}

func TestServiceExpectedCallsToCore_PreservesCountPointer(t *testing.T) {
	count := 0

	src := model.ServiceExpectedCalls{
		ServiceID: "service",
		Count:     &count,
	}

	got := ServiceExpectedCallsToCore(src)

	if got.Count == nil {
		t.Fatal("ServiceExpectedCallsToCore() Count = nil, want non-nil")
	}

	if *got.Count != count {
		t.Errorf(
			"ServiceExpectedCallsToCore() Count = %d, want %d",
			*got.Count,
			count,
		)
	}

	if got.Count != src.Count {
		t.Error("ServiceExpectedCallsToCore() did not preserve Count pointer")
	}
}
