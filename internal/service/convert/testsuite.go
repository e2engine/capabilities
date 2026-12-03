package convert

import (
	coremodel "github.com/e2engine/core/model"

	"github.com/e2engine/capabilities/model"
)

func TestSuiteSummariesFromCore(src []coremodel.TestSuite) []model.TestSuiteSummary {
	result := make([]model.TestSuiteSummary, len(src))

	for i := range src {
		result[i] = TestSuiteSummaryFromCore(&src[i])
	}

	return result
}

func TestSuiteSummaryFromCore(src *coremodel.TestSuite) model.TestSuiteSummary {
	return model.TestSuiteSummary{
		ID:          src.ID,
		Name:        src.Name,
		Version:     src.Version,
		Description: src.Description,
		CreatedAt:   src.CreatedAt,
		UpdatedAt:   src.UpdatedAt,
	}
}

func TestSuiteFromCore(src *coremodel.TestSuite) model.TestSuite {
	return model.TestSuite{
		ID:          src.ID,
		Name:        src.Name,
		Version:     src.Version,
		Description: src.Description,
		Selectors:   TestSelectorsFromCore(src.Spec.Selectors),
		CreatedAt:   src.CreatedAt,
		UpdatedAt:   src.UpdatedAt,
	}
}

func TestSelectorsFromCore(src coremodel.TestSelectorsSpec) model.TestSelectors {
	return model.TestSelectors{
		IDs:   src.IDs,
		Names: src.Names,
		Tags:  src.Tags,
	}
}

func TestSelectorsToCore(src model.TestSelectors) coremodel.TestSelectorsSpec {
	return coremodel.TestSelectorsSpec{
		IDs:   src.IDs,
		Names: src.Names,
		Tags:  src.Tags,
	}
}
