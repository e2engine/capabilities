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
	requestKindTestList   = "test.list"
	requestKindTestGet    = "test.get"
	requestKindTestCreate = "test.create"
	requestKindTestDelete = "test.delete"
)

type ListTestsRequest struct {
	PageSize int `json:"page_size" default:"10" validate:"min(1),max(100)"`
	// Cursor takes precedence over OrderBy+OrderDirection
	Cursor         string               `json:"cursor,omitempty"`
	OrderBy        model.OrderBy        `json:"order_by,omitempty" default:"updatedAt" validate:"omitempty,oneof(id,name,version,createdAt,updatedAt)"`
	OrderDirection model.OrderDirection `json:"order_direction,omitempty" default:"asc" validate:"omitempty,oneof(asc,desc)"`
}

func (s *Capabilities) ListTests(
	ctx context.Context,
	req *ListTestsRequest,
) (*model.TestsPage, error) {
	if req == nil {
		req = &ListTestsRequest{} // values will be populated from 'default' tags
	}

	err := modellib.ValidateWithDefaults(ctx, req)
	if err != nil {
		return nil, errorc.With(
			errors.ErrInvalidRequestParameters,
			errorc.String(keys.RequestKind, requestKindTestList),
			errorc.Error(keys.Validation, err),
		)
	}

	arg := &service.ListTestsRequest{
		ListParams: service.ListParams{
			PageSize:       req.PageSize,
			Cursor:         req.Cursor,
			OrderBy:        req.OrderBy,
			OrderDirection: req.OrderDirection,
		},
	}

	return s.internalService.ListTests(ctx, arg)
}

func (s *Capabilities) GetTest(
	ctx context.Context,
	ref string,
) (*model.Test, error) {
	if err := validateResourceReference(ref, requestKindTestGet); err != nil {
		return nil, err
	}

	return s.internalService.GetTest(ctx, ref)
}

type CreateTestRequest struct {
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
	Request     model.TestRequest `json:"request"`
	Expect      model.TestExpect  `json:"expect"`
}

func (s *Capabilities) CreateTest(
	ctx context.Context,
	req *CreateTestRequest,
) (*model.Test, error) {
	if req == nil {
		return nil, errorc.With(
			errors.ErrInvalidRequestParameters,
			errorc.String(keys.RequestKind, requestKindTestCreate),
			errorc.String(keys.Validation, "missing request"),
		)
	}

	arg := &service.CreateTestRequest{
		Name:        req.Name,
		Description: req.Description,
		Tags:        req.Tags,
		Request:     req.Request,
		Expect:      req.Expect,
	}

	return s.internalService.CreateTest(ctx, arg)
}

func (s *Capabilities) DeleteTest(
	ctx context.Context,
	ref string,
) (*model.DeleteTestResult, error) {
	if err := validateResourceReference(ref, requestKindTestDelete); err != nil {
		return nil, err
	}

	return s.internalService.DeleteTest(ctx, ref)
}
