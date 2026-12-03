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

func TestService_ListEnvironments(t *testing.T) {
	createdAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 10, 2, 11, 0, 0, 0, time.UTC)

	errCore := stderrors.New("core error")

	tests := []struct {
		name string
		req  *ListEnvironmentsRequest

		wantParams *coreapi.GetEnvironmentsPageParams
		corePage   *coremodel.EnvironmentsPage
		coreErr    error

		want    *model.EnvironmentsPage
		wantErr error
	}{
		{
			name: "nil request applies defaults",
			req:  nil,
			wantParams: &coreapi.GetEnvironmentsPageParams{
				PageSize:       10,
				OrderBy:        coremodel.OrderByUpdatedAt,
				OrderDirection: coremodel.OrderDirectionAsc,
			},
			corePage: &coremodel.EnvironmentsPage{
				Items: []coremodel.Environment{},
			},
			want: &model.EnvironmentsPage{
				Environments: []model.EnvironmentSummary{},
			},
		},
		{
			name: "empty request applies defaults",
			req:  &ListEnvironmentsRequest{},
			wantParams: &coreapi.GetEnvironmentsPageParams{
				PageSize:       10,
				OrderBy:        coremodel.OrderByUpdatedAt,
				OrderDirection: coremodel.OrderDirectionAsc,
			},
			corePage: &coremodel.EnvironmentsPage{
				Items: []coremodel.Environment{},
			},
			want: &model.EnvironmentsPage{
				Environments: []model.EnvironmentSummary{},
			},
		},
		{
			name: "explicit parameters",
			req: &ListEnvironmentsRequest{
				PageSize:       25,
				Cursor:         "cursor",
				OrderBy:        model.OrderByName,
				OrderDirection: model.OrderDirectionDesc,
			},
			wantParams: &coreapi.GetEnvironmentsPageParams{
				PageSize:       25,
				Cursor:         "cursor",
				OrderBy:        coremodel.OrderByName,
				OrderDirection: coremodel.OrderDirectionDesc,
			},
			corePage: &coremodel.EnvironmentsPage{
				Items: []coremodel.Environment{
					{
						ID:          "env-1",
						Name:        "payment",
						Version:     "1.0.0",
						Description: "Payment environment",
						CreatedAt:   createdAt,
						UpdatedAt:   updatedAt,
					},
				},
				Before: "before",
				After:  "after",
			},
			want: &model.EnvironmentsPage{
				Environments: []model.EnvironmentSummary{
					{
						ID:          "env-1",
						Name:        "payment",
						Version:     "1.0.0",
						Description: "Payment environment",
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
			req: &ListEnvironmentsRequest{
				PageSize:       1,
				OrderBy:        model.OrderByID,
				OrderDirection: model.OrderDirectionAsc,
			},
			wantParams: &coreapi.GetEnvironmentsPageParams{
				PageSize:       1,
				OrderBy:        coremodel.OrderByID,
				OrderDirection: coremodel.OrderDirectionAsc,
			},
			corePage: &coremodel.EnvironmentsPage{
				Items: []coremodel.Environment{},
			},
			want: &model.EnvironmentsPage{
				Environments: []model.EnvironmentSummary{},
			},
		},
		{
			name: "maximum page size",
			req: &ListEnvironmentsRequest{
				PageSize:       100,
				OrderBy:        model.OrderByVersion,
				OrderDirection: model.OrderDirectionDesc,
			},
			wantParams: &coreapi.GetEnvironmentsPageParams{
				PageSize:       100,
				OrderBy:        coremodel.OrderByVersion,
				OrderDirection: coremodel.OrderDirectionDesc,
			},
			corePage: &coremodel.EnvironmentsPage{
				Items: []coremodel.Environment{},
			},
			want: &model.EnvironmentsPage{
				Environments: []model.EnvironmentSummary{},
			},
		},
		{
			name: "page size below minimum",
			req: &ListEnvironmentsRequest{
				PageSize: -1,
			},
			wantErr: coreerrors.ErrInvalidRequestParameters,
		},
		{
			name: "page size above maximum",
			req: &ListEnvironmentsRequest{
				PageSize: 101,
			},
			wantErr: coreerrors.ErrInvalidRequestParameters,
		},
		{
			name: "invalid order by",
			req: &ListEnvironmentsRequest{
				PageSize: 10,
				OrderBy:  model.OrderBy("invalid"),
			},
			wantErr: coreerrors.ErrInvalidRequestParameters,
		},
		{
			name: "unsupported environment order by",
			req: &ListEnvironmentsRequest{
				PageSize: 10,
				OrderBy:  model.OrderByStartedAt,
			},
			wantErr: coreerrors.ErrInvalidRequestParameters,
		},
		{
			name: "invalid order direction",
			req: &ListEnvironmentsRequest{
				PageSize:       10,
				OrderDirection: model.OrderDirection("invalid"),
			},
			wantErr: coreerrors.ErrInvalidRequestParameters,
		},
		{
			name: "propagates core error",
			req: &ListEnvironmentsRequest{
				PageSize:       10,
				OrderBy:        model.OrderByName,
				OrderDirection: model.OrderDirectionAsc,
			},
			wantParams: &coreapi.GetEnvironmentsPageParams{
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
					GetEnvironmentsPage(
						gomock.Any(),
						gomock.Eq(tt.wantParams),
					).
					Return(tt.corePage, tt.coreErr)
			}

			service := NewCapabilities(coreService)

			got, err := service.ListEnvironments(
				context.Background(),
				tt.req,
			)

			if !stderrors.Is(err, tt.wantErr) {
				t.Errorf(
					"ListEnvironments() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"ListEnvironments() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestService_GetEnvironment(t *testing.T) {
	errCore := stderrors.New("core error")

	validEnvironment := &coremodel.Environment{
		ID:          "env-1",
		Name:        "payment",
		Version:     "1.0.0",
		Description: "Payment environment",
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
	}

	wantEnvironment := &model.Environment{
		ID:          "env-1",
		Name:        "payment",
		Version:     "1.0.0",
		Description: "Payment environment",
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
	}

	tests := []struct {
		name string
		ref  string

		coreEnvironment *coremodel.Environment
		coreErr         error
		expectCoreCall  bool

		want    *model.Environment
		wantErr error
	}{
		{
			name:            "returns environment",
			ref:             "env-1",
			coreEnvironment: validEnvironment,
			expectCoreCall:  true,
			want:            wantEnvironment,
		},
		{
			name:            "minimum reference length",
			ref:             "env",
			coreEnvironment: validEnvironment,
			expectCoreCall:  true,
			want:            wantEnvironment,
		},
		{
			name:            "maximum reference length",
			ref:             strings.Repeat("a", 200),
			coreEnvironment: validEnvironment,
			expectCoreCall:  true,
			want:            wantEnvironment,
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
			ref:            "env-1",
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
					GetEnvironment(
						gomock.Any(),
						tt.ref,
					).
					Return(tt.coreEnvironment, tt.coreErr)
			}

			service := NewCapabilities(coreService)

			got, err := service.GetEnvironment(
				context.Background(),
				tt.ref,
			)

			if !stderrors.Is(err, tt.wantErr) {
				t.Errorf(
					"GetEnvironment() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"GetEnvironment() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestService_CreateEnvironment(t *testing.T) {
	errCore := stderrors.New("core error")

	createdAt := time.Date(2026, 10, 6, 8, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 10, 6, 8, 1, 0, 0, time.UTC)

	tests := []struct {
		name string
		req  *CreateEnvironmentRequest

		expectCoreCall bool
		wantParams     *coreapi.CreateEnvironmentParams

		coreEnvironment *coremodel.Environment
		coreErr         error

		want    *model.Environment
		wantErr error
	}{
		{
			name: "creates environment",
			req: &CreateEnvironmentRequest{
				Name:        "payment",
				Description: "Payment environment",
				Services: []model.EnvironmentService{
					{
						ID:           "payment-api",
						Kind:         model.ServiceKindHTTP,
						Mode:         model.ServiceModeReal,
						E2EnginePort: 8080,
						Target:       "http://localhost:8080",
					},
					{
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
			},
			expectCoreCall: true,
			wantParams: &coreapi.CreateEnvironmentParams{
				Name:        "payment",
				Description: "Payment environment",
				Spec: coremodel.EnvironmentSpec{
					Services: []coremodel.ServiceSpec{
						{
							ID:           "payment-api",
							Kind:         coremodel.ServiceKindHTTP,
							Mode:         coremodel.ServiceModeReal,
							E2EnginePort: 8080,
							Target:       "http://localhost:8080",
							Fixtures:     []coremodel.FixtureSpec{},
						},
						{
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
				},
			},
			coreEnvironment: &coremodel.Environment{
				ID:          "env-1",
				Name:        "payment",
				Version:     "1.0.0",
				Description: "Payment environment",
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
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
			want: &model.Environment{
				ID:          "env-1",
				Name:        "payment",
				Version:     "1.0.0",
				Description: "Payment environment",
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
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
		},
		{
			name:           "passes empty values to core",
			req:            &CreateEnvironmentRequest{},
			expectCoreCall: true,
			wantParams: &coreapi.CreateEnvironmentParams{
				Spec: coremodel.EnvironmentSpec{
					Services: []coremodel.ServiceSpec{},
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
			req: &CreateEnvironmentRequest{
				Name: "payment",
			},
			expectCoreCall: true,
			wantParams: &coreapi.CreateEnvironmentParams{
				Name: "payment",
				Spec: coremodel.EnvironmentSpec{
					Services: []coremodel.ServiceSpec{},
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
					CreateEnvironment(
						gomock.Any(),
						gomock.Eq(tt.wantParams),
					).
					Return(tt.coreEnvironment, tt.coreErr)
			}

			service := NewCapabilities(coreService)

			got, err := service.CreateEnvironment(
				context.Background(),
				tt.req,
			)

			if !stderrors.Is(err, tt.wantErr) {
				t.Errorf(
					"CreateEnvironment() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"CreateEnvironment() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestService_DeleteEnvironment(t *testing.T) {
	errCore := stderrors.New("core error")

	tests := []struct {
		name string
		ref  string

		expectCoreCall  bool
		coreEnvironment *coremodel.Environment
		coreErr         error

		want    *model.DeleteEnvironmentResult
		wantErr error
	}{
		{
			name:           "deletes environment",
			ref:            "env-1",
			expectCoreCall: true,
			coreEnvironment: &coremodel.Environment{
				ID:          "env-1",
				Name:        "payment",
				Version:     "1.0.0",
				Description: "Payment environment",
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
			want: &model.DeleteEnvironmentResult{
				ID:      "env-1",
				Name:    "payment",
				Version: "1.0.0",
			},
		},
		{
			name:           "minimum reference length",
			ref:            "env",
			expectCoreCall: true,
			coreEnvironment: &coremodel.Environment{
				ID:      "env-1",
				Name:    "payment",
				Version: "1.0.0",
			},
			want: &model.DeleteEnvironmentResult{
				ID:      "env-1",
				Name:    "payment",
				Version: "1.0.0",
			},
		},
		{
			name:           "maximum reference length",
			ref:            strings.Repeat("a", 200),
			expectCoreCall: true,
			coreEnvironment: &coremodel.Environment{
				ID:      "env-1",
				Name:    "payment",
				Version: "1.0.0",
			},
			want: &model.DeleteEnvironmentResult{
				ID:      "env-1",
				Name:    "payment",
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
			ref:            "env-1",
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
					DeleteEnvironment(
						gomock.Any(),
						tt.ref,
					).
					Return(tt.coreEnvironment, tt.coreErr)
			}

			service := NewCapabilities(coreService)

			got, err := service.DeleteEnvironment(
				context.Background(),
				tt.ref,
			)

			if !stderrors.Is(err, tt.wantErr) {
				t.Errorf(
					"DeleteEnvironment() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"DeleteEnvironment() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}
