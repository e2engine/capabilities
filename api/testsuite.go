package api

import (
	"context"

	"github.com/e2engine/core/pkg/errors"
	"github.com/e2engine/core/pkg/keys"
	"github.com/ygrebnov/errorc"
	modellib "github.com/ygrebnov/model"

	"github.com/e2engine/capabilities/internal/service"
	"github.com/e2engine/capabilities/model"
)

const (
	requestKindTestSuiteList   = "testsuite.list"
	requestKindTestSuiteGet    = "testsuite.get"
	requestKindTestSuiteCreate = "testsuite.create"
	requestKindTestSuiteDelete = "testsuite.delete"
)

type ListTestSuitesRequest struct {
	PageSize int `json:"page_size" default:"10" validate:"min(1),max(100)"`
	// Cursor takes precedence over OrderBy+OrderDirection
	Cursor         string               `json:"cursor,omitempty"`
	OrderBy        model.OrderBy        `json:"order_by,omitempty" default:"updatedAt" validate:"omitempty,oneof(id,name,version,createdAt,updatedAt)"`
	OrderDirection model.OrderDirection `json:"order_direction,omitempty" default:"asc" validate:"omitempty,oneof(asc,desc)"`
}

func (s *Capabilities) ListTestSuites(
	ctx context.Context,
	req *ListTestSuitesRequest,
) (*model.TestSuitesPage, error) {
	if req == nil {
		req = &ListTestSuitesRequest{}
	}

	if err := modellib.ValidateWithDefaults(ctx, req); err != nil {
		return nil, errorc.With(
			errors.ErrInvalidRequestParameters,
			errorc.String(keys.RequestKind, requestKindTestSuiteList),
			errorc.Error(keys.Validation, err),
		)
	}

	return s.internalService.ListTestSuites(ctx, &service.ListTestSuitesRequest{
		ListParams: service.ListParams{
			PageSize:       req.PageSize,
			Cursor:         req.Cursor,
			OrderBy:        req.OrderBy,
			OrderDirection: req.OrderDirection,
		},
	})
}

func (s *Capabilities) GetTestSuite(
	ctx context.Context,
	ref string,
) (*model.TestSuite, error) {
	if err := validateResourceReference(ref, requestKindTestSuiteGet); err != nil {
		return nil, err
	}

	return s.internalService.GetTestSuite(ctx, ref)
}

type CreateTestSuiteRequest struct {
	Name        string              `json:"name"`
	Description string              `json:"description,omitempty"`
	Selectors   model.TestSelectors `json:"selectors"`
}

func (s *Capabilities) CreateTestSuite(
	ctx context.Context,
	req *CreateTestSuiteRequest,
) (*model.TestSuite, error) {
	if req == nil {
		return nil, errorc.With(
			errors.ErrInvalidRequestParameters,
			errorc.String(keys.RequestKind, requestKindTestSuiteCreate),
			errorc.String(keys.Validation, "missing request"),
		)
	}

	return s.internalService.CreateTestSuite(ctx, &service.CreateTestSuiteRequest{
		Name:        req.Name,
		Description: req.Description,
		Selectors:   req.Selectors,
	})
}

func (s *Capabilities) DeleteTestSuite(
	ctx context.Context,
	ref string,
) (*model.DeleteTestSuiteResult, error) {
	if err := validateResourceReference(ref, requestKindTestSuiteDelete); err != nil {
		return nil, err
	}

	return s.internalService.DeleteTestSuite(ctx, ref)
}
