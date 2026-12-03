package api

import (
	"context"
	stderrors "errors"
	"reflect"
	"testing"
	"time"

	coreapi "github.com/e2engine/core/api"
	coremodel "github.com/e2engine/core/model"
	coreerrors "github.com/e2engine/core/pkg/errors"
	"go.uber.org/mock/gomock"

	"github.com/e2engine/capabilities/model"
)

func TestCapabilities_ListTestSuites(t *testing.T) {
	createdAt := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 11, 2, 11, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		req  *ListTestSuitesRequest

		wantParams *coreapi.GetTestSuitesPageParams
		corePage   *coremodel.TestSuitesPage

		want    *model.TestSuitesPage
		wantErr error
	}{
		{
			name: "applies defaults",
			wantParams: &coreapi.GetTestSuitesPageParams{
				PageSize:       10,
				OrderBy:        coremodel.OrderByUpdatedAt,
				OrderDirection: coremodel.OrderDirectionAsc,
			},
			corePage: &coremodel.TestSuitesPage{Items: []coremodel.TestSuite{}},
			want:     &model.TestSuitesPage{TestSuites: []model.TestSuiteSummary{}},
		},
		{
			name: "maps page",
			req: &ListTestSuitesRequest{
				PageSize:       25,
				Cursor:         "cursor",
				OrderBy:        model.OrderByName,
				OrderDirection: model.OrderDirectionDesc,
			},
			wantParams: &coreapi.GetTestSuitesPageParams{
				PageSize:       25,
				Cursor:         "cursor",
				OrderBy:        coremodel.OrderByName,
				OrderDirection: coremodel.OrderDirectionDesc,
			},
			corePage: &coremodel.TestSuitesPage{
				Items: []coremodel.TestSuite{{
					ID:          "suite-1",
					Name:        "smoke",
					Version:     "1.0.0",
					Description: "Smoke tests",
					CreatedAt:   createdAt,
					UpdatedAt:   updatedAt,
				}},
				Before: "before",
				After:  "after",
			},
			want: &model.TestSuitesPage{
				TestSuites: []model.TestSuiteSummary{{
					ID:          "suite-1",
					Name:        "smoke",
					Version:     "1.0.0",
					Description: "Smoke tests",
					CreatedAt:   createdAt,
					UpdatedAt:   updatedAt,
				}},
				Before: "before",
				After:  "after",
			},
		},
		{
			name:    "rejects invalid page size",
			req:     &ListTestSuitesRequest{PageSize: 101},
			wantErr: coreerrors.ErrInvalidRequestParameters,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			coreService := NewMockCoreService(ctrl)
			if tt.wantParams != nil {
				coreService.EXPECT().
					GetTestSuitesPage(gomock.Any(), gomock.Eq(tt.wantParams)).
					Return(tt.corePage, nil)
			}

			got, err := NewCapabilities(coreService).ListTestSuites(context.Background(), tt.req)
			if !stderrors.Is(err, tt.wantErr) {
				t.Errorf("ListTestSuites() error = %v, want %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ListTestSuites() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestCapabilities_GetTestSuite(t *testing.T) {
	ctrl := gomock.NewController(t)
	coreService := NewMockCoreService(ctrl)
	coreService.EXPECT().GetTestSuite(gomock.Any(), "smoke").Return(&coremodel.TestSuite{
		ID:      "suite-1",
		Name:    "smoke",
		Version: "1.0.0",
		Spec: coremodel.TestSuiteSpec{Selectors: coremodel.TestSelectorsSpec{
			IDs: []string{"test-1"}, Names: []string{"payment"}, Tags: []string{"smoke"},
		}},
	}, nil)

	want := &model.TestSuite{
		ID:      "suite-1",
		Name:    "smoke",
		Version: "1.0.0",
		Selectors: model.TestSelectors{
			IDs: []string{"test-1"}, Names: []string{"payment"}, Tags: []string{"smoke"},
		},
	}
	got, err := NewCapabilities(coreService).GetTestSuite(context.Background(), "smoke")
	if err != nil {
		t.Fatalf("GetTestSuite() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GetTestSuite() = %#v, want %#v", got, want)
	}
}

func TestCapabilities_GetTestSuiteRejectsInvalidReference(t *testing.T) {
	ctrl := gomock.NewController(t)
	_, err := NewCapabilities(NewMockCoreService(ctrl)).GetTestSuite(context.Background(), "x")
	if !stderrors.Is(err, coreerrors.ErrInvalidRequestParameters) {
		t.Errorf("GetTestSuite() error = %v, want %v", err, coreerrors.ErrInvalidRequestParameters)
	}
}

func TestCapabilities_CreateTestSuite(t *testing.T) {
	ctrl := gomock.NewController(t)
	coreService := NewMockCoreService(ctrl)
	selectors := model.TestSelectors{Names: []string{"payment"}, Tags: []string{"smoke"}}
	coreService.EXPECT().CreateTestSuite(gomock.Any(), gomock.Eq(&coreapi.CreateTestSuiteParams{
		Name:        "smoke",
		Description: "Smoke tests",
		Spec: coremodel.TestSuiteSpec{Selectors: coremodel.TestSelectorsSpec{
			Names: []string{"payment"}, Tags: []string{"smoke"},
		}},
	})).Return(&coremodel.TestSuite{
		ID: "suite-1", Name: "smoke", Version: "1.0.0",
		Description: "Smoke tests",
		Spec: coremodel.TestSuiteSpec{Selectors: coremodel.TestSelectorsSpec{
			Names: []string{"payment"}, Tags: []string{"smoke"},
		}},
	}, nil)

	got, err := NewCapabilities(coreService).CreateTestSuite(context.Background(), &CreateTestSuiteRequest{
		Name: "smoke", Description: "Smoke tests", Selectors: selectors,
	})
	if err != nil {
		t.Fatalf("CreateTestSuite() error = %v", err)
	}
	want := &model.TestSuite{
		ID: "suite-1", Name: "smoke", Version: "1.0.0",
		Description: "Smoke tests", Selectors: selectors,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("CreateTestSuite() = %#v, want %#v", got, want)
	}
}

func TestCapabilities_CreateTestSuiteRejectsNilRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	_, err := NewCapabilities(NewMockCoreService(ctrl)).CreateTestSuite(context.Background(), nil)
	if !stderrors.Is(err, coreerrors.ErrInvalidRequestParameters) {
		t.Errorf("CreateTestSuite() error = %v, want %v", err, coreerrors.ErrInvalidRequestParameters)
	}
}

func TestCapabilities_DeleteTestSuite(t *testing.T) {
	ctrl := gomock.NewController(t)
	coreService := NewMockCoreService(ctrl)
	coreService.EXPECT().DeleteTestSuite(gomock.Any(), "smoke").Return(&coremodel.TestSuite{
		ID: "suite-1", Name: "smoke", Version: "1.0.0",
	}, nil)

	got, err := NewCapabilities(coreService).DeleteTestSuite(context.Background(), "smoke")
	if err != nil {
		t.Fatalf("DeleteTestSuite() error = %v", err)
	}
	want := &model.DeleteTestSuiteResult{ID: "suite-1", Name: "smoke", Version: "1.0.0"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DeleteTestSuite() = %#v, want %#v", got, want)
	}
}
