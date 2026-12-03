package service

import (
	"context"

	coreapi "github.com/e2engine/core/api"
	coremodel "github.com/e2engine/core/model"

	"github.com/e2engine/capabilities/internal/service/convert"
	"github.com/e2engine/capabilities/model"
)

type ListTestSuitesRequest struct {
	ListParams
}

func (s *Service) ListTestSuites(
	ctx context.Context,
	req *ListTestSuitesRequest,
) (*model.TestSuitesPage, error) {
	arg := &coreapi.GetTestSuitesPageParams{
		PageSize:       req.PageSize,
		Cursor:         req.Cursor,
		OrderBy:        coremodel.OrderBy(req.OrderBy),
		OrderDirection: coremodel.OrderDirection(req.OrderDirection),
	}

	page, err := s.core.GetTestSuitesPage(ctx, arg)
	if err != nil {
		return nil, err
	}

	return &model.TestSuitesPage{
		TestSuites: convert.TestSuiteSummariesFromCore(page.Items),
		Before:     page.Before,
		After:      page.After,
	}, nil
}

func (s *Service) GetTestSuite(
	ctx context.Context,
	ref string,
) (*model.TestSuite, error) {
	testSuite, err := s.core.GetTestSuite(ctx, ref)
	if err != nil {
		return nil, err
	}

	res := convert.TestSuiteFromCore(testSuite)

	return &res, nil
}

type CreateTestSuiteRequest struct {
	Name        string              `json:"name"`
	Description string              `json:"description,omitempty"`
	Selectors   model.TestSelectors `json:"selectors"`
}

func (s *Service) CreateTestSuite(
	ctx context.Context,
	req *CreateTestSuiteRequest,
) (*model.TestSuite, error) {
	arg := &coreapi.CreateTestSuiteParams{
		Name:        req.Name,
		Description: req.Description,
		Spec: coremodel.TestSuiteSpec{
			Selectors: convert.TestSelectorsToCore(req.Selectors),
		},
	}

	testSuite, err := s.core.CreateTestSuite(ctx, arg)
	if err != nil {
		return nil, err
	}

	res := convert.TestSuiteFromCore(testSuite)

	return &res, nil
}

func (s *Service) DeleteTestSuite(
	ctx context.Context,
	ref string,
) (*model.DeleteTestSuiteResult, error) {
	testSuite, err := s.core.DeleteTestSuite(ctx, ref)
	if err != nil {
		return nil, err
	}

	return &model.DeleteTestSuiteResult{
		ID:      testSuite.ID,
		Name:    testSuite.Name,
		Version: testSuite.Version,
	}, nil
}
