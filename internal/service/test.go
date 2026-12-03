package service

import (
	"context"

	coreapi "github.com/e2engine/core/api"
	coremodel "github.com/e2engine/core/model"

	"github.com/e2engine/capabilities/internal/service/convert"
	"github.com/e2engine/capabilities/model"
)

type ListTestsRequest struct {
	ListParams
}

func (s *Service) ListTests(
	ctx context.Context,
	req *ListTestsRequest,
) (*model.TestsPage, error) {
	arg := &coreapi.GetTestsPageParams{
		PageSize:       req.PageSize,
		Cursor:         req.Cursor,
		OrderBy:        coremodel.OrderBy(req.OrderBy),
		OrderDirection: coremodel.OrderDirection(req.OrderDirection),
	}

	page, err := s.core.GetTestsPage(ctx, arg)
	if err != nil {
		return nil, err
	}

	res := &model.TestsPage{
		Tests:  convert.TestSummariesFromCore(page.Items),
		Before: page.Before,
		After:  page.After,
	}

	return res, nil
}

func (s *Service) GetTest(
	ctx context.Context,
	ref string,
) (*model.Test, error) {
	test, err := s.core.GetTest(ctx, ref)
	if err != nil {
		return nil, err
	}

	res := convert.TestFromCore(test)

	return &res, nil
}

type CreateTestRequest struct {
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
	Request     model.TestRequest `json:"request"`
	Expect      model.TestExpect  `json:"expect"`
}

func (s *Service) CreateTest(
	ctx context.Context,
	req *CreateTestRequest,
) (*model.Test, error) {
	arg := &coreapi.CreateTestParams{
		Name:        req.Name,
		Description: req.Description,
		Spec: coremodel.TestSpec{
			Tags:    req.Tags,
			Request: convert.TestRequestToCore(req.Request),
			Expect:  convert.TestExpectToCore(req.Expect),
		},
	}

	test, err := s.core.CreateTest(ctx, arg)
	if err != nil {
		return nil, err
	}

	res := convert.TestFromCore(test)

	return &res, nil
}

func (s *Service) DeleteTest(
	ctx context.Context,
	ref string,
) (*model.DeleteTestResult, error) {
	test, err := s.core.DeleteTest(ctx, ref)
	if err != nil {
		return nil, err
	}

	res := &model.DeleteTestResult{
		ID:      test.ID,
		Name:    test.Name,
		Version: test.Version,
	}

	return res, nil
}
