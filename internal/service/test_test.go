package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	coreapi "github.com/e2engine/core/api"
	coremodel "github.com/e2engine/core/model"
	"go.uber.org/mock/gomock"

	"github.com/e2engine/capabilities/model"
)

func TestService_ListTests(t *testing.T) {
	createdAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 10, 2, 11, 0, 0, 0, time.UTC)

	errCore := errors.New("core error")

	tests := []struct {
		name string
		req  *ListTestsRequest

		corePage *coremodel.TestsPage
		coreErr  error

		wantParams *coreapi.GetTestsPageParams
		want       *model.TestsPage
		wantErr    error
	}{
		{
			name: "returns tests page",
			req: &ListTestsRequest{
				ListParams: ListParams{
					PageSize:       10,
					OrderBy:        model.OrderByUpdatedAt,
					OrderDirection: model.OrderDirectionAsc,
				},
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
					{
						ID:      "test-2",
						Name:    "get-account",
						Version: "2.0.0",
						Spec: coremodel.TestSpec{
							Tags: []string{"account", "grpc"},
						},
						CreatedAt: createdAt,
						UpdatedAt: updatedAt,
					},
				},
				Before: "before-cursor",
				After:  "after-cursor",
			},
			wantParams: &coreapi.GetTestsPageParams{
				PageSize:       10,
				OrderBy:        coremodel.OrderByUpdatedAt,
				OrderDirection: coremodel.OrderDirectionAsc,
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
					{
						ID:        "test-2",
						Name:      "get-account",
						Version:   "2.0.0",
						Tags:      []string{"account", "grpc"},
						CreatedAt: createdAt,
						UpdatedAt: updatedAt,
					},
				},
				Before: "before-cursor",
				After:  "after-cursor",
			},
		},
		{
			name: "passes cursor",
			req: &ListTestsRequest{
				ListParams: ListParams{
					PageSize:       25,
					Cursor:         "next-page-cursor",
					OrderBy:        model.OrderByName,
					OrderDirection: model.OrderDirectionDesc,
				},
			},
			corePage: &coremodel.TestsPage{
				Items: []coremodel.Test{},
				After: "next-cursor",
			},
			wantParams: &coreapi.GetTestsPageParams{
				PageSize:       25,
				Cursor:         "next-page-cursor",
				OrderBy:        coremodel.OrderByName,
				OrderDirection: coremodel.OrderDirectionDesc,
			},
			want: &model.TestsPage{
				Tests: []model.TestSummary{},
				After: "next-cursor",
			},
		},
		{
			name: "returns empty page",
			req: &ListTestsRequest{
				ListParams: ListParams{
					PageSize:       10,
					OrderBy:        model.OrderByID,
					OrderDirection: model.OrderDirectionAsc,
				},
			},
			corePage: &coremodel.TestsPage{
				Items: []coremodel.Test{},
			},
			wantParams: &coreapi.GetTestsPageParams{
				PageSize:       10,
				OrderBy:        coremodel.OrderByID,
				OrderDirection: coremodel.OrderDirectionAsc,
			},
			want: &model.TestsPage{
				Tests: []model.TestSummary{},
			},
		},
		{
			name: "propagates core error",
			req: &ListTestsRequest{
				ListParams: ListParams{
					PageSize:       10,
					OrderBy:        model.OrderByUpdatedAt,
					OrderDirection: model.OrderDirectionDesc,
				},
			},
			coreErr: errCore,
			wantParams: &coreapi.GetTestsPageParams{
				PageSize:       10,
				OrderBy:        coremodel.OrderByUpdatedAt,
				OrderDirection: coremodel.OrderDirectionDesc,
			},
			wantErr: errCore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			coreService := NewMockCoreService(ctrl)

			coreService.
				EXPECT().
				GetTestsPage(
					gomock.Any(),
					gomock.Eq(tt.wantParams),
				).
				Return(tt.corePage, tt.coreErr)

			service := NewService(coreService)

			got, err := service.ListTests(
				context.Background(),
				tt.req,
			)

			if !errors.Is(err, tt.wantErr) {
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
	errCore := errors.New("core error")

	tests := []struct {
		name string
		ref  string

		coreTest *coremodel.Test
		coreErr  error

		want    *model.Test
		wantErr error
	}{
		{
			name: "returns test",
			ref:  "test-1",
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
							Query: map[string][]string{
								"source": {"test"},
							},
							Headers: map[string][]string{
								"Content-Type": {"application/json"},
							},
							Body: `{"amount":100}`,
						},
					},
					Expect: coremodel.ExpectSpec{
						HTTP: &coremodel.HTTPResponsePattern{
							StatusCode: 201,
							Body:       coreStringMatcher(`{"status":"created"}`),
						},
					},
				},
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
						Query: map[string][]string{
							"source": {"test"},
						},
						Headers: map[string][]string{
							"Content-Type": {"application/json"},
						},
						Body: `{"amount":100}`,
					},
				},
				Expect: model.TestExpect{
					HTTP: &model.HTTPResponsePattern{
						StatusCode: 201,
						Body:       stringMatcher(`{"status":"created"}`),
					},
					Calls: []model.ServiceExpectedCalls{},
				},
			},
		},
		{
			name:    "propagates core error",
			ref:     "test-1",
			coreErr: errCore,
			wantErr: errCore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			coreService := NewMockCoreService(ctrl)

			coreService.
				EXPECT().
				GetTest(
					gomock.Any(),
					tt.ref,
				).
				Return(tt.coreTest, tt.coreErr)

			service := NewService(coreService)

			got, err := service.GetTest(
				context.Background(),
				tt.ref,
			)

			if !errors.Is(err, tt.wantErr) {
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
	errCore := errors.New("core error")

	createdAt := time.Date(2026, 10, 6, 8, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 10, 6, 8, 1, 0, 0, time.UTC)

	count := 1

	tests := []struct {
		name string
		req  *CreateTestRequest

		wantParams *coreapi.CreateTestParams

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
			name: "passes minimal request to core",
			req: &CreateTestRequest{
				Name: "test",
			},
			wantParams: &coreapi.CreateTestParams{
				Name: "test",
				Spec: coremodel.TestSpec{
					Request: coremodel.RequestSpec{},
					Expect: coremodel.ExpectSpec{
						Calls: []coremodel.ServiceExpectedCalls{},
					},
				},
			},
			coreTest: &coremodel.Test{
				ID:      "test-2",
				Name:    "test",
				Version: "1.0.0",
			},
			want: &model.Test{
				ID:      "test-2",
				Name:    "test",
				Version: "1.0.0",
				Expect: model.TestExpect{
					Calls: []model.ServiceExpectedCalls{},
				},
			},
		},
		{
			name: "propagates core error",
			req: &CreateTestRequest{
				Name: "invalid-test",
			},
			wantParams: &coreapi.CreateTestParams{
				Name: "invalid-test",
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			coreService := NewMockCoreService(ctrl)

			coreService.
				EXPECT().
				CreateTest(
					gomock.Any(),
					gomock.Eq(tt.wantParams),
				).
				Return(tt.coreTest, tt.coreErr)

			service := NewService(coreService)

			got, err := service.CreateTest(
				context.Background(),
				tt.req,
			)

			if !errors.Is(err, tt.wantErr) {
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
	errCore := errors.New("core error")

	tests := []struct {
		name string
		ref  string

		coreTest *coremodel.Test
		coreErr  error

		want    *model.DeleteTestResult
		wantErr error
	}{
		{
			name: "deletes test",
			ref:  "test-1",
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
						},
					},
					Expect: coremodel.ExpectSpec{
						HTTP: &coremodel.HTTPResponsePattern{
							StatusCode: 201,
						},
					},
				},
			},
			want: &model.DeleteTestResult{
				ID:      "test-1",
				Name:    "create-payment",
				Version: "1.0.0",
			},
		},
		{
			name:    "propagates core error",
			ref:     "test-1",
			coreErr: errCore,
			wantErr: errCore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			coreService := NewMockCoreService(ctrl)

			coreService.
				EXPECT().
				DeleteTest(
					gomock.Any(),
					tt.ref,
				).
				Return(tt.coreTest, tt.coreErr)

			service := NewService(coreService)

			got, err := service.DeleteTest(
				context.Background(),
				tt.ref,
			)

			if !errors.Is(err, tt.wantErr) {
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
