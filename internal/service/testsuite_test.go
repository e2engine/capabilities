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

func TestService_ListTestSuites(t *testing.T) {
	createdAt := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 11, 2, 11, 0, 0, 0, time.UTC)
	errCore := errors.New("core error")

	tests := []struct {
		name string
		req  *ListTestSuitesRequest

		corePage *coremodel.TestSuitesPage
		coreErr  error

		wantParams *coreapi.GetTestSuitesPageParams
		want       *model.TestSuitesPage
		wantErr    error
	}{
		{
			name: "returns test suites page",
			req: &ListTestSuitesRequest{ListParams: ListParams{
				PageSize:       10,
				OrderBy:        model.OrderByUpdatedAt,
				OrderDirection: model.OrderDirectionAsc,
			}},
			corePage: &coremodel.TestSuitesPage{
				Items: []coremodel.TestSuite{
					{
						ID:          "suite-1",
						Name:        "smoke",
						Version:     "1.0.0",
						Description: "Smoke tests",
						CreatedAt:   createdAt,
						UpdatedAt:   updatedAt,
					},
					{
						ID:        "suite-2",
						Name:      "regression",
						Version:   "2.0.0",
						CreatedAt: createdAt,
						UpdatedAt: updatedAt,
					},
				},
				Before: "before-cursor",
				After:  "after-cursor",
			},
			wantParams: &coreapi.GetTestSuitesPageParams{
				PageSize:       10,
				OrderBy:        coremodel.OrderByUpdatedAt,
				OrderDirection: coremodel.OrderDirectionAsc,
			},
			want: &model.TestSuitesPage{
				TestSuites: []model.TestSuiteSummary{
					{
						ID:          "suite-1",
						Name:        "smoke",
						Version:     "1.0.0",
						Description: "Smoke tests",
						CreatedAt:   createdAt,
						UpdatedAt:   updatedAt,
					},
					{
						ID:        "suite-2",
						Name:      "regression",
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
			req: &ListTestSuitesRequest{ListParams: ListParams{
				PageSize:       25,
				Cursor:         "next-page-cursor",
				OrderBy:        model.OrderByName,
				OrderDirection: model.OrderDirectionDesc,
			}},
			corePage: &coremodel.TestSuitesPage{
				Items: []coremodel.TestSuite{},
				After: "next-cursor",
			},
			wantParams: &coreapi.GetTestSuitesPageParams{
				PageSize:       25,
				Cursor:         "next-page-cursor",
				OrderBy:        coremodel.OrderByName,
				OrderDirection: coremodel.OrderDirectionDesc,
			},
			want: &model.TestSuitesPage{
				TestSuites: []model.TestSuiteSummary{},
				After:      "next-cursor",
			},
		},
		{
			name: "returns empty page",
			req: &ListTestSuitesRequest{ListParams: ListParams{
				PageSize:       10,
				OrderBy:        model.OrderByID,
				OrderDirection: model.OrderDirectionAsc,
			}},
			corePage: &coremodel.TestSuitesPage{Items: []coremodel.TestSuite{}},
			wantParams: &coreapi.GetTestSuitesPageParams{
				PageSize:       10,
				OrderBy:        coremodel.OrderByID,
				OrderDirection: coremodel.OrderDirectionAsc,
			},
			want: &model.TestSuitesPage{TestSuites: []model.TestSuiteSummary{}},
		},
		{
			name: "propagates core error",
			req: &ListTestSuitesRequest{ListParams: ListParams{
				PageSize:       10,
				OrderBy:        model.OrderByUpdatedAt,
				OrderDirection: model.OrderDirectionDesc,
			}},
			coreErr: errCore,
			wantParams: &coreapi.GetTestSuitesPageParams{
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
			coreService.EXPECT().
				GetTestSuitesPage(gomock.Any(), gomock.Eq(tt.wantParams)).
				Return(tt.corePage, tt.coreErr)

			got, err := NewService(coreService).ListTestSuites(context.Background(), tt.req)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ListTestSuites() error = %v, want %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ListTestSuites() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestService_GetTestSuite(t *testing.T) {
	errCore := errors.New("core error")

	tests := []struct {
		name string
		ref  string

		coreTestSuite *coremodel.TestSuite
		coreErr       error

		want    *model.TestSuite
		wantErr error
	}{
		{
			name: "returns test suite",
			ref:  "smoke",
			coreTestSuite: &coremodel.TestSuite{
				ID:          "suite-1",
				Name:        "smoke",
				Version:     "1.0.0",
				Description: "Smoke tests",
				Spec: coremodel.TestSuiteSpec{Selectors: coremodel.TestSelectorsSpec{
					IDs: []string{"test-1"}, Names: []string{"payment"}, Tags: []string{"smoke"},
				}},
			},
			want: &model.TestSuite{
				ID:          "suite-1",
				Name:        "smoke",
				Version:     "1.0.0",
				Description: "Smoke tests",
				Selectors: model.TestSelectors{
					IDs: []string{"test-1"}, Names: []string{"payment"}, Tags: []string{"smoke"},
				},
			},
		},
		{
			name:    "propagates core error",
			ref:     "missing",
			coreErr: errCore,
			wantErr: errCore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			coreService := NewMockCoreService(ctrl)
			coreService.EXPECT().GetTestSuite(gomock.Any(), tt.ref).
				Return(tt.coreTestSuite, tt.coreErr)

			got, err := NewService(coreService).GetTestSuite(context.Background(), tt.ref)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("GetTestSuite() error = %v, want %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetTestSuite() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestService_CreateTestSuite(t *testing.T) {
	errCore := errors.New("core error")

	tests := []struct {
		name string
		req  *CreateTestSuiteRequest

		wantParams    *coreapi.CreateTestSuiteParams
		coreTestSuite *coremodel.TestSuite
		coreErr       error

		want    *model.TestSuite
		wantErr error
	}{
		{
			name: "creates test suite",
			req: &CreateTestSuiteRequest{
				Name:        "smoke",
				Description: "Smoke tests",
				Selectors: model.TestSelectors{
					IDs: []string{"test-1"}, Names: []string{"payment"}, Tags: []string{"smoke"},
				},
			},
			wantParams: &coreapi.CreateTestSuiteParams{
				Name:        "smoke",
				Description: "Smoke tests",
				Spec: coremodel.TestSuiteSpec{Selectors: coremodel.TestSelectorsSpec{
					IDs: []string{"test-1"}, Names: []string{"payment"}, Tags: []string{"smoke"},
				}},
			},
			coreTestSuite: &coremodel.TestSuite{
				ID: "suite-1", Name: "smoke", Version: "1.0.0", Description: "Smoke tests",
				Spec: coremodel.TestSuiteSpec{Selectors: coremodel.TestSelectorsSpec{
					IDs: []string{"test-1"}, Names: []string{"payment"}, Tags: []string{"smoke"},
				}},
			},
			want: &model.TestSuite{
				ID: "suite-1", Name: "smoke", Version: "1.0.0", Description: "Smoke tests",
				Selectors: model.TestSelectors{
					IDs: []string{"test-1"}, Names: []string{"payment"}, Tags: []string{"smoke"},
				},
			},
		},
		{
			name: "passes minimal request to core",
			req:  &CreateTestSuiteRequest{Name: "smoke"},
			wantParams: &coreapi.CreateTestSuiteParams{
				Name: "smoke",
				Spec: coremodel.TestSuiteSpec{},
			},
			coreTestSuite: &coremodel.TestSuite{ID: "suite-2", Name: "smoke", Version: "1.0.0"},
			want:          &model.TestSuite{ID: "suite-2", Name: "smoke", Version: "1.0.0"},
		},
		{
			name: "propagates core error",
			req:  &CreateTestSuiteRequest{Name: "invalid"},
			wantParams: &coreapi.CreateTestSuiteParams{
				Name: "invalid",
				Spec: coremodel.TestSuiteSpec{},
			},
			coreErr: errCore,
			wantErr: errCore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			coreService := NewMockCoreService(ctrl)
			coreService.EXPECT().CreateTestSuite(gomock.Any(), gomock.Eq(tt.wantParams)).
				Return(tt.coreTestSuite, tt.coreErr)

			got, err := NewService(coreService).CreateTestSuite(context.Background(), tt.req)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("CreateTestSuite() error = %v, want %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CreateTestSuite() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestService_DeleteTestSuite(t *testing.T) {
	errCore := errors.New("core error")

	tests := []struct {
		name string
		ref  string

		coreTestSuite *coremodel.TestSuite
		coreErr       error

		want    *model.DeleteTestSuiteResult
		wantErr error
	}{
		{
			name:          "deletes test suite",
			ref:           "smoke",
			coreTestSuite: &coremodel.TestSuite{ID: "suite-1", Name: "smoke", Version: "1.0.0"},
			want:          &model.DeleteTestSuiteResult{ID: "suite-1", Name: "smoke", Version: "1.0.0"},
		},
		{
			name:    "propagates core error",
			ref:     "missing",
			coreErr: errCore,
			wantErr: errCore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			coreService := NewMockCoreService(ctrl)
			coreService.EXPECT().DeleteTestSuite(gomock.Any(), tt.ref).
				Return(tt.coreTestSuite, tt.coreErr)

			got, err := NewService(coreService).DeleteTestSuite(context.Background(), tt.ref)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("DeleteTestSuite() error = %v, want %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("DeleteTestSuite() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
