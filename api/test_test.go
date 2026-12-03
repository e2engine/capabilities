package api

import (
	"context"
	stderrors "errors"
	"reflect"
	"strings"
	"testing"
	"time"

	coreapi "github.com/e2engine/core/api"
	coremodel "github.com/e2engine/core/model"
	coreerrors "github.com/e2engine/core/pkg/errors"
	"go.uber.org/mock/gomock"

	"github.com/e2engine/capabilities/model"
)

func TestService_ListTests(t *testing.T) {
	createdAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 10, 2, 11, 0, 0, 0, time.UTC)

	errCore := stderrors.New("core error")

	tests := []struct {
		name string
		req  *ListTestsRequest

		wantParams *coreapi.GetTestsPageParams
		corePage   *coremodel.TestsPage
		coreErr    error

		want    *model.TestsPage
		wantErr error
	}{
		{
			name: "nil request applies defaults",
			req:  nil,
			wantParams: &coreapi.GetTestsPageParams{
				PageSize:       10,
				OrderBy:        coremodel.OrderByUpdatedAt,
				OrderDirection: coremodel.OrderDirectionAsc,
			},
			corePage: &coremodel.TestsPage{
				Items: []coremodel.Test{},
			},
			want: &model.TestsPage{
				Tests: []model.TestSummary{},
			},
		},
		{
			name: "empty request applies defaults",
			req:  &ListTestsRequest{},
			wantParams: &coreapi.GetTestsPageParams{
				PageSize:       10,
				OrderBy:        coremodel.OrderByUpdatedAt,
				OrderDirection: coremodel.OrderDirectionAsc,
			},
			corePage: &coremodel.TestsPage{
				Items: []coremodel.Test{},
			},
			want: &model.TestsPage{
				Tests: []model.TestSummary{},
			},
		},
		{
			name: "explicit parameters",
			req: &ListTestsRequest{
				PageSize:       25,
				Cursor:         "cursor",
				OrderBy:        model.OrderByName,
				OrderDirection: model.OrderDirectionDesc,
			},
			wantParams: &coreapi.GetTestsPageParams{
				PageSize:       25,
				Cursor:         "cursor",
				OrderBy:        coremodel.OrderByName,
				OrderDirection: coremodel.OrderDirectionDesc,
			},
			corePage: &coremodel.TestsPage{
				Items: []coremodel.Test{
					{
						ID:          "test-1",
						Name:        "create-payment",
						Version:     "1.0.0",
						Description: "Creates a payment",
						Spec: coremodel.TestSpec{
							Tags: []string{"payment", "smoke"},
						},
						CreatedAt: createdAt,
						UpdatedAt: updatedAt,
					},
				},
				Before: "before",
				After:  "after",
			},
			want: &model.TestsPage{
				Tests: []model.TestSummary{
					{
						ID:          "test-1",
						Name:        "create-payment",
						Version:     "1.0.0",
						Description: "Creates a payment",
						Tags:        []string{"payment", "smoke"},
						CreatedAt:   createdAt,
						UpdatedAt:   updatedAt,
					},
				},
				Before: "before",
				After:  "after",
			},
		},
		{
			name: "minimum page size",
			req: &ListTestsRequest{
				PageSize:       1,
				OrderBy:        model.OrderByID,
				OrderDirection: model.OrderDirectionAsc,
			},
			wantParams: &coreapi.GetTestsPageParams{
				PageSize:       1,
				OrderBy:        coremodel.OrderByID,
				OrderDirection: coremodel.OrderDirectionAsc,
			},
			corePage: &coremodel.TestsPage{
				Items: []coremodel.Test{},
			},
			want: &model.TestsPage{
				Tests: []model.TestSummary{},
			},
		},
		{
			name: "maximum page size",
			req: &ListTestsRequest{
				PageSize:       100,
				OrderBy:        model.OrderByVersion,
				OrderDirection: model.OrderDirectionDesc,
			},
			wantParams: &coreapi.GetTestsPageParams{
				PageSize:       100,
				OrderBy:        coremodel.OrderByVersion,
				OrderDirection: coremodel.OrderDirectionDesc,
			},
			corePage: &coremodel.TestsPage{
				Items: []coremodel.Test{},
			},
			want: &model.TestsPage{
				Tests: []model.TestSummary{},
			},
		},
		{
			name: "page size below minimum",
			req: &ListTestsRequest{
				PageSize: -1,
			},
			wantErr: coreerrors.ErrInvalidRequestParameters,
		},
		{
			name: "page size above maximum",
			req: &ListTestsRequest{
				PageSize: 101,
			},
			wantErr: coreerrors.ErrInvalidRequestParameters,
		},
		{
			name: "invalid order by",
			req: &ListTestsRequest{
				PageSize: 10,
				OrderBy:  model.OrderBy("invalid"),
			},
			wantErr: coreerrors.ErrInvalidRequestParameters,
		},
		{
			name: "unsupported test order by",
			req: &ListTestsRequest{
				PageSize: 10,
				OrderBy:  model.OrderByStartedAt,
			},
			wantErr: coreerrors.ErrInvalidRequestParameters,
		},
		{
			name: "invalid order direction",
			req: &ListTestsRequest{
				PageSize:       10,
				OrderDirection: model.OrderDirection("invalid"),
			},
			wantErr: coreerrors.ErrInvalidRequestParameters,
		},
		{
			name: "propagates core error",
			req: &ListTestsRequest{
				PageSize:       10,
				OrderBy:        model.OrderByName,
				OrderDirection: model.OrderDirectionAsc,
			},
			wantParams: &coreapi.GetTestsPageParams{
				PageSize:       10,
				OrderBy:        coremodel.OrderByName,
				OrderDirection: coremodel.OrderDirectionAsc,
			},
			coreErr: errCore,
			wantErr: errCore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			coreService := NewMockCoreService(ctrl)

			if tt.wantParams != nil {
				coreService.
					EXPECT().
					GetTestsPage(
						gomock.Any(),
						gomock.Eq(tt.wantParams),
					).
					Return(tt.corePage, tt.coreErr)
			}

			service := NewCapabilities(coreService)

			got, err := service.ListTests(
				context.Background(),
				tt.req,
			)

			if !stderrors.Is(err, tt.wantErr) {
				t.Errorf(
					"ListTests() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"ListTests() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestService_GetTest(t *testing.T) {
	errCore := stderrors.New("core error")

	validTest := &coremodel.Test{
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
					Body:   `{"amount":100}`,
				},
			},
			Expect: coremodel.ExpectSpec{
				HTTP: &coremodel.HTTPResponsePattern{
					StatusCode: 201,
					Body:       coreStringMatcher(`{"status":"created"}`),
				},
			},
		},
	}

	wantTest := &model.Test{
		ID:          "test-1",
		Name:        "create-payment",
		Version:     "1.0.0",
		Description: "Creates a payment",
		Tags:        []string{"payment", "smoke"},
		Request: model.TestRequest{
			HTTP: &model.HTTPRequest{
				Method: "POST",
				URL:    "http://payment-api:8080/payments",
				Body:   `{"amount":100}`,
			},
		},
		Expect: model.TestExpect{
			HTTP: &model.HTTPResponsePattern{
				StatusCode: 201,
				Body:       stringMatcher(`{"status":"created"}`),
			},
			Calls: []model.ServiceExpectedCalls{},
		},
	}

	tests := []struct {
		name string
		ref  string

		coreTest       *coremodel.Test
		coreErr        error
		expectCoreCall bool

		want    *model.Test
		wantErr error
	}{
		{
			name:           "returns test",
			ref:            "test-1",
			coreTest:       validTest,
			expectCoreCall: true,
			want:           wantTest,
		},
		{
			name:           "minimum reference length",
			ref:            "tst",
			coreTest:       validTest,
			expectCoreCall: true,
			want:           wantTest,
		},
		{
			name:           "maximum reference length",
			ref:            strings.Repeat("a", 200),
			coreTest:       validTest,
			expectCoreCall: true,
			want:           wantTest,
		},
		{
			name:           "empty reference",
			ref:            "",
			expectCoreCall: false,
			wantErr:        coreerrors.ErrInvalidRequestParameters,
		},
		{
			name:           "reference below minimum length",
			ref:            "ab",
			expectCoreCall: false,
			wantErr:        coreerrors.ErrInvalidRequestParameters,
		},
		{
			name:           "reference above maximum length",
			ref:            strings.Repeat("a", 201),
			expectCoreCall: false,
			wantErr:        coreerrors.ErrInvalidRequestParameters,
		},
		{
			name:           "propagates core error",
			ref:            "test-1",
			coreErr:        errCore,
			expectCoreCall: true,
			wantErr:        errCore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			coreService := NewMockCoreService(ctrl)

			if tt.expectCoreCall {
				coreService.
					EXPECT().
					GetTest(
						gomock.Any(),
						tt.ref,
					).
					Return(tt.coreTest, tt.coreErr)
			}

			service := NewCapabilities(coreService)

			got, err := service.GetTest(
				context.Background(),
				tt.ref,
			)

			if !stderrors.Is(err, tt.wantErr) {
				t.Errorf(
					"GetTest() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"GetTest() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestService_CreateTest(t *testing.T) {
	errCore := stderrors.New("core error")

	createdAt := time.Date(2026, 10, 6, 8, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 10, 6, 8, 1, 0, 0, time.UTC)

	count := 1

	tests := []struct {
		name string
		req  *CreateTestRequest

		expectCoreCall bool
		wantParams     *coreapi.CreateTestParams

		coreTest *coremodel.Test
		coreErr  error

		want    *model.Test
		wantErr error
	}{
		{
			name: "creates test",
			req: &CreateTestRequest{
				Name:        "create-payment",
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
							ServiceID: "fraud",
							Count:     &count,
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
			},
			expectCoreCall: true,
			wantParams: &coreapi.CreateTestParams{
				Name:        "create-payment",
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
								ServiceID: "fraud",
								Count:     &count,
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
			},
			coreTest: &coremodel.Test{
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
							Body:   `{"amount":100}`,
						},
					},
					Expect: coremodel.ExpectSpec{
						HTTP: &coremodel.HTTPResponsePattern{
							StatusCode: 201,
							Body:       coreStringMatcher(`{"status":"created"}`),
						},
					},
				},
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
			want: &model.Test{
				ID:          "test-1",
				Name:        "create-payment",
				Version:     "1.0.0",
				Description: "Creates a payment",
				Tags:        []string{"payment", "smoke"},
				Request: model.TestRequest{
					HTTP: &model.HTTPRequest{
						Method: "POST",
						URL:    "http://payment-api:8080/payments",
						Body:   `{"amount":100}`,
					},
				},
				Expect: model.TestExpect{
					HTTP: &model.HTTPResponsePattern{
						StatusCode: 201,
						Body:       stringMatcher(`{"status":"created"}`),
					},
					Calls: []model.ServiceExpectedCalls{},
				},
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
		},
		{
			// This is deliberately not rejected by the capabilities boundary.
			// Core owns TestSpec domain validation.
			name:           "passes empty values to core",
			req:            &CreateTestRequest{},
			expectCoreCall: true,
			wantParams: &coreapi.CreateTestParams{
				Spec: coremodel.TestSpec{
					Request: coremodel.RequestSpec{},
					Expect: coremodel.ExpectSpec{
						Calls: []coremodel.ServiceExpectedCalls{},
					},
				},
			},
			coreErr: errCore,
			wantErr: errCore,
		},
		{
			name:           "rejects nil request",
			req:            nil,
			expectCoreCall: false,
			wantErr:        coreerrors.ErrInvalidRequestParameters,
		},
		{
			name: "propagates core error",
			req: &CreateTestRequest{
				Name: "create-payment",
				Request: model.TestRequest{
					HTTP: &model.HTTPRequest{
						Method: "POST",
						URL:    "http://payment-api:8080/payments",
					},
				},
				Expect: model.TestExpect{
					HTTP: &model.HTTPResponsePattern{
						StatusCode: 201,
					},
				},
			},
			expectCoreCall: true,
			wantParams: &coreapi.CreateTestParams{
				Name: "create-payment",
				Spec: coremodel.TestSpec{
					Request: coremodel.RequestSpec{
						HTTP: &coremodel.HTTPRequest{
							Method: "POST",
							URL:    "http://payment-api:8080/payments",
						},
					},
					Expect: coremodel.ExpectSpec{
						HTTP: &coremodel.HTTPResponsePattern{
							StatusCode: 201,
						},
						Calls: []coremodel.ServiceExpectedCalls{},
					},
				},
			},
			coreErr: errCore,
			wantErr: errCore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			coreService := NewMockCoreService(ctrl)

			if tt.expectCoreCall {
				coreService.
					EXPECT().
					CreateTest(
						gomock.Any(),
						gomock.Eq(tt.wantParams),
					).
					Return(tt.coreTest, tt.coreErr)
			}

			service := NewCapabilities(coreService)

			got, err := service.CreateTest(
				context.Background(),
				tt.req,
			)

			if !stderrors.Is(err, tt.wantErr) {
				t.Errorf(
					"CreateTest() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"CreateTest() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestService_DeleteTest(t *testing.T) {
	errCore := stderrors.New("core error")

	tests := []struct {
		name string
		ref  string

		expectCoreCall bool
		coreTest       *coremodel.Test
		coreErr        error

		want    *model.DeleteTestResult
		wantErr error
	}{
		{
			name:           "deletes test",
			ref:            "test-1",
			expectCoreCall: true,
			coreTest: &coremodel.Test{
				ID:          "test-1",
				Name:        "create-payment",
				Version:     "1.0.0",
				Description: "Creates a payment",
				Spec: coremodel.TestSpec{
					Tags: []string{"payment"},
				},
			},
			want: &model.DeleteTestResult{
				ID:      "test-1",
				Name:    "create-payment",
				Version: "1.0.0",
			},
		},
		{
			name:           "minimum reference length",
			ref:            "tst",
			expectCoreCall: true,
			coreTest: &coremodel.Test{
				ID:      "test-1",
				Name:    "create-payment",
				Version: "1.0.0",
			},
			want: &model.DeleteTestResult{
				ID:      "test-1",
				Name:    "create-payment",
				Version: "1.0.0",
			},
		},
		{
			name:           "maximum reference length",
			ref:            strings.Repeat("a", 200),
			expectCoreCall: true,
			coreTest: &coremodel.Test{
				ID:      "test-1",
				Name:    "create-payment",
				Version: "1.0.0",
			},
			want: &model.DeleteTestResult{
				ID:      "test-1",
				Name:    "create-payment",
				Version: "1.0.0",
			},
		},
		{
			name:           "empty reference",
			ref:            "",
			expectCoreCall: false,
			wantErr:        coreerrors.ErrInvalidRequestParameters,
		},
		{
			name:           "reference below minimum length",
			ref:            "ab",
			expectCoreCall: false,
			wantErr:        coreerrors.ErrInvalidRequestParameters,
		},
		{
			name:           "reference above maximum length",
			ref:            strings.Repeat("a", 201),
			expectCoreCall: false,
			wantErr:        coreerrors.ErrInvalidRequestParameters,
		},
		{
			name:           "propagates core error",
			ref:            "test-1",
			expectCoreCall: true,
			coreErr:        errCore,
			wantErr:        errCore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			coreService := NewMockCoreService(ctrl)

			if tt.expectCoreCall {
				coreService.
					EXPECT().
					DeleteTest(
						gomock.Any(),
						tt.ref,
					).
					Return(tt.coreTest, tt.coreErr)
			}

			service := NewCapabilities(coreService)

			got, err := service.DeleteTest(
				context.Background(),
				tt.ref,
			)

			if !stderrors.Is(err, tt.wantErr) {
				t.Errorf(
					"DeleteTest() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"DeleteTest() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}
