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

func TestService_ListEnvironments(t *testing.T) {
	createdAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 10, 2, 11, 0, 0, 0, time.UTC)

	errCore := errors.New("core error")

	tests := []struct {
		name string
		req  *ListEnvironmentsRequest

		corePage *coremodel.EnvironmentsPage
		coreErr  error

		wantParams *coreapi.GetEnvironmentsPageParams
		want       *model.EnvironmentsPage
		wantErr    error
	}{
		{
			name: "returns environments page",
			req: &ListEnvironmentsRequest{
				ListParams: ListParams{
					PageSize:       10,
					OrderBy:        model.OrderByUpdatedAt,
					OrderDirection: model.OrderDirectionAsc,
				},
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
						Spec: coremodel.EnvironmentSpec{
							Services: []coremodel.ServiceSpec{
								{
									ID:           "payment-api",
									Kind:         coremodel.ServiceKindHTTP,
									Mode:         coremodel.ServiceModeReal,
									E2EnginePort: 8080,
								},
							},
						},
					},
					{
						ID:        "env-2",
						Name:      "account",
						Version:   "2.0.0",
						CreatedAt: createdAt,
						UpdatedAt: updatedAt,
					},
				},
				Before: "before-cursor",
				After:  "after-cursor",
			},
			wantParams: &coreapi.GetEnvironmentsPageParams{
				PageSize:       10,
				OrderBy:        coremodel.OrderByUpdatedAt,
				OrderDirection: coremodel.OrderDirectionAsc,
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
					{
						ID:        "env-2",
						Name:      "account",
						Version:   "2.0.0",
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
			req: &ListEnvironmentsRequest{
				ListParams: ListParams{
					PageSize:       25,
					Cursor:         "next-page-cursor",
					OrderBy:        model.OrderByName,
					OrderDirection: model.OrderDirectionDesc,
				},
			},
			corePage: &coremodel.EnvironmentsPage{
				Items: []coremodel.Environment{},
				After: "next-cursor",
			},
			wantParams: &coreapi.GetEnvironmentsPageParams{
				PageSize:       25,
				Cursor:         "next-page-cursor",
				OrderBy:        coremodel.OrderByName,
				OrderDirection: coremodel.OrderDirectionDesc,
			},
			want: &model.EnvironmentsPage{
				Environments: []model.EnvironmentSummary{},
				After:        "next-cursor",
			},
		},
		{
			name: "returns empty page",
			req: &ListEnvironmentsRequest{
				ListParams: ListParams{
					PageSize:       10,
					OrderBy:        model.OrderByID,
					OrderDirection: model.OrderDirectionAsc,
				},
			},
			corePage: &coremodel.EnvironmentsPage{
				Items: []coremodel.Environment{},
			},
			wantParams: &coreapi.GetEnvironmentsPageParams{
				PageSize:       10,
				OrderBy:        coremodel.OrderByID,
				OrderDirection: coremodel.OrderDirectionAsc,
			},
			want: &model.EnvironmentsPage{
				Environments: []model.EnvironmentSummary{},
			},
		},
		{
			name: "propagates core error",
			req: &ListEnvironmentsRequest{
				ListParams: ListParams{
					PageSize:       10,
					OrderBy:        model.OrderByUpdatedAt,
					OrderDirection: model.OrderDirectionDesc,
				},
			},
			coreErr: errCore,
			wantParams: &coreapi.GetEnvironmentsPageParams{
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
				GetEnvironmentsPage(
					gomock.Any(),
					gomock.Eq(tt.wantParams),
				).
				Return(tt.corePage, tt.coreErr)

			service := NewService(coreService)

			got, err := service.ListEnvironments(
				context.Background(),
				tt.req,
			)

			if !errors.Is(err, tt.wantErr) {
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
	errCore := errors.New("core error")

	tests := []struct {
		name string
		ref  string

		coreEnvironment *coremodel.Environment
		coreErr         error

		want    *model.Environment
		wantErr error
	}{
		{
			name: "returns environment",
			ref:  "env-1",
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
			},
		},
		{
			name:    "propagates core error",
			ref:     "env-1",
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
				GetEnvironment(
					gomock.Any(),
					tt.ref,
				).
				Return(tt.coreEnvironment, tt.coreErr)

			service := NewService(coreService)

			got, err := service.GetEnvironment(
				context.Background(),
				tt.ref,
			)

			if !errors.Is(err, tt.wantErr) {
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
	errCore := errors.New("core error")

	createdAt := time.Date(2026, 10, 6, 8, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 10, 6, 8, 1, 0, 0, time.UTC)

	tests := []struct {
		name string
		req  *CreateEnvironmentRequest

		wantParams *coreapi.CreateEnvironmentParams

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
						RequestDefaults: &model.RequestDefaults{
							Headers: map[string][]string{
								"Authorization": {"Bearer token"},
							},
						},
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
							RequestDefaults: &coremodel.RequestDefaults{
								Headers: map[string][]string{
									"Authorization": {"Bearer token"},
								},
							},
							Fixtures: []coremodel.FixtureSpec{},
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
			name: "passes minimal request to core",
			req: &CreateEnvironmentRequest{
				Name: "env",
			},
			wantParams: &coreapi.CreateEnvironmentParams{
				Name: "env",
				Spec: coremodel.EnvironmentSpec{
					Services: []coremodel.ServiceSpec{},
				},
			},
			coreEnvironment: &coremodel.Environment{
				ID:      "env-2",
				Name:    "env",
				Version: "1.0.0",
			},
			want: &model.Environment{
				ID:       "env-2",
				Name:     "env",
				Version:  "1.0.0",
				Services: []model.EnvironmentService{},
			},
		},
		{
			name: "propagates core error",
			req: &CreateEnvironmentRequest{
				Name: "invalid-environment",
			},
			wantParams: &coreapi.CreateEnvironmentParams{
				Name: "invalid-environment",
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

			coreService.
				EXPECT().
				CreateEnvironment(
					gomock.Any(),
					gomock.Eq(tt.wantParams),
				).
				Return(tt.coreEnvironment, tt.coreErr)

			service := NewService(coreService)

			got, err := service.CreateEnvironment(
				context.Background(),
				tt.req,
			)

			if !errors.Is(err, tt.wantErr) {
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
	errCore := errors.New("core error")

	tests := []struct {
		name string
		ref  string

		coreEnvironment *coremodel.Environment
		coreErr         error

		want    *model.DeleteEnvironmentResult
		wantErr error
	}{
		{
			name: "deletes environment",
			ref:  "env-1",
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
			name:    "propagates core error",
			ref:     "env-1",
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
				DeleteEnvironment(
					gomock.Any(),
					tt.ref,
				).
				Return(tt.coreEnvironment, tt.coreErr)

			service := NewService(coreService)

			got, err := service.DeleteEnvironment(
				context.Background(),
				tt.ref,
			)

			if !errors.Is(err, tt.wantErr) {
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
