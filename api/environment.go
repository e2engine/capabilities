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
	requestKindEnvironmentList   = "environment.list"
	requestKindEnvironmentGet    = "environment.get"
	requestKindEnvironmentCreate = "environment.create"
	requestKindEnvironmentDelete = "environment.delete"
)

type ListEnvironmentsRequest struct {
	PageSize int `json:"page_size" default:"10" validate:"min(1),max(100)"`
	// Cursor takes precedence over OrderBy+OrderDirection
	Cursor         string               `json:"cursor,omitempty"`
	OrderBy        model.OrderBy        `json:"order_by,omitempty" default:"updatedAt" validate:"omitempty,oneof(id,name,version,createdAt,updatedAt)"`
	OrderDirection model.OrderDirection `json:"order_direction,omitempty" default:"asc" validate:"omitempty,oneof(asc,desc)"`
}

func (s *Capabilities) ListEnvironments(
	ctx context.Context,
	req *ListEnvironmentsRequest,
) (*model.EnvironmentsPage, error) {
	if req == nil {
		req = &ListEnvironmentsRequest{} // values will be populated from 'default' tags
	}

	err := modellib.ValidateWithDefaults(ctx, req)
	if err != nil {
		return nil, errorc.With(
			errors.ErrInvalidRequestParameters,
			errorc.String(keys.RequestKind, requestKindEnvironmentList),
			errorc.Error(keys.Validation, err),
		)
	}

	arg := &service.ListEnvironmentsRequest{
		ListParams: service.ListParams{
			PageSize:       req.PageSize,
			Cursor:         req.Cursor,
			OrderBy:        req.OrderBy,
			OrderDirection: req.OrderDirection,
		},
	}

	return s.internalService.ListEnvironments(ctx, arg)
}

func (s *Capabilities) GetEnvironment(
	ctx context.Context,
	ref string,
) (*model.Environment, error) {
	if err := validateResourceReference(ref, requestKindEnvironmentGet); err != nil {
		return nil, err
	}

	return s.internalService.GetEnvironment(ctx, ref)
}

type CreateEnvironmentRequest struct {
	Name        string                     `json:"name"`
	Description string                     `json:"description,omitempty"`
	Services    []model.EnvironmentService `json:"services"`
}

func (s *Capabilities) CreateEnvironment(
	ctx context.Context,
	req *CreateEnvironmentRequest,
) (*model.Environment, error) {
	if req == nil {
		return nil, errorc.With(
			errors.ErrInvalidRequestParameters,
			errorc.String(keys.RequestKind, requestKindEnvironmentCreate),
			errorc.String(keys.Validation, "missing request"),
		)
	}

	arg := &service.CreateEnvironmentRequest{
		Name:        req.Name,
		Description: req.Description,
		Services:    req.Services,
	}

	return s.internalService.CreateEnvironment(ctx, arg)
}

func (s *Capabilities) DeleteEnvironment(
	ctx context.Context,
	ref string,
) (*model.DeleteEnvironmentResult, error) {
	if err := validateResourceReference(ref, requestKindEnvironmentDelete); err != nil {
		return nil, err
	}

	return s.internalService.DeleteEnvironment(ctx, ref)
}
