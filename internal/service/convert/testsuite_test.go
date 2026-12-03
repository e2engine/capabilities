package convert

import (
	"reflect"
	"testing"
	"time"

	coremodel "github.com/e2engine/core/model"

	"github.com/e2engine/capabilities/model"
)

func TestTestSuiteSummaryFromCore(t *testing.T) {
	createdAt := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 11, 2, 11, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		src  *coremodel.TestSuite
		want model.TestSuiteSummary
	}{
		{
			name: "all fields",
			src: &coremodel.TestSuite{
				ID:          "suite-1",
				Name:        "smoke",
				Version:     "1.2.3",
				Description: "Smoke tests",
				CreatedAt:   createdAt,
				UpdatedAt:   updatedAt,
			},
			want: model.TestSuiteSummary{
				ID:          "suite-1",
				Name:        "smoke",
				Version:     "1.2.3",
				Description: "Smoke tests",
				CreatedAt:   createdAt,
				UpdatedAt:   updatedAt,
			},
		},
		{
			name: "zero values",
			src:  &coremodel.TestSuite{},
			want: model.TestSuiteSummary{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TestSuiteSummaryFromCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"TestSuiteSummaryFromCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestTestSuiteSummariesFromCore(t *testing.T) {
	tests := []struct {
		name string
		src  []coremodel.TestSuite
		want []model.TestSuiteSummary
	}{
		{
			name: "multiple test suites",
			src: []coremodel.TestSuite{
				{ID: "suite-1", Name: "smoke", Version: "1.0.0"},
				{ID: "suite-2", Name: "regression", Version: "2.0.0"},
			},
			want: []model.TestSuiteSummary{
				{ID: "suite-1", Name: "smoke", Version: "1.0.0"},
				{ID: "suite-2", Name: "regression", Version: "2.0.0"},
			},
		},
		{
			name: "empty",
			src:  []coremodel.TestSuite{},
			want: []model.TestSuiteSummary{},
		},
		{
			name: "nil",
			src:  nil,
			want: []model.TestSuiteSummary{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TestSuiteSummariesFromCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"TestSuiteSummariesFromCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestTestSuiteFromCore(t *testing.T) {
	createdAt := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 11, 2, 11, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		src  *coremodel.TestSuite
		want model.TestSuite
	}{
		{
			name: "all fields",
			src: &coremodel.TestSuite{
				ID:          "suite-1",
				Name:        "smoke",
				Version:     "1.0.0",
				Description: "Smoke tests",
				Spec: coremodel.TestSuiteSpec{
					Selectors: coremodel.TestSelectorsSpec{
						IDs:   []string{"test-1"},
						Names: []string{"create-payment"},
						Tags:  []string{"smoke"},
					},
				},
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
			want: model.TestSuite{
				ID:          "suite-1",
				Name:        "smoke",
				Version:     "1.0.0",
				Description: "Smoke tests",
				Selectors: model.TestSelectors{
					IDs:   []string{"test-1"},
					Names: []string{"create-payment"},
					Tags:  []string{"smoke"},
				},
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
		},
		{
			name: "zero values",
			src:  &coremodel.TestSuite{},
			want: model.TestSuite{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TestSuiteFromCore(tt.src)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"TestSuiteFromCore() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestTestSelectorsFromCore(t *testing.T) {
	src := coremodel.TestSelectorsSpec{
		IDs:   []string{"test-1"},
		Names: []string{"create-payment"},
		Tags:  []string{"smoke"},
	}
	want := model.TestSelectors{
		IDs:   []string{"test-1"},
		Names: []string{"create-payment"},
		Tags:  []string{"smoke"},
	}

	got := TestSelectorsFromCore(src)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TestSelectorsFromCore() = %#v, want %#v", got, want)
	}
}

func TestTestSelectorsToCore(t *testing.T) {
	src := model.TestSelectors{
		IDs:   []string{"test-1"},
		Names: []string{"create-payment"},
		Tags:  []string{"smoke"},
	}
	want := coremodel.TestSelectorsSpec{
		IDs:   []string{"test-1"},
		Names: []string{"create-payment"},
		Tags:  []string{"smoke"},
	}

	got := TestSelectorsToCore(src)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TestSelectorsToCore() = %#v, want %#v", got, want)
	}
}
