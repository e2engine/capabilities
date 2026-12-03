package service

import (
	"context"

	coreapi "github.com/e2engine/core/api"
	coremodel "github.com/e2engine/core/model"

	"github.com/e2engine/capabilities/internal/service/convert"
	"github.com/e2engine/capabilities/model"
)

type ListEnvironmentsRequest struct {
	ListParams
}

func (s *Service) ListEnvironments(
	ctx context.Context,
	req *ListEnvironmentsRequest,
) (*model.EnvironmentsPage, error) {
	arg := &coreapi.GetEnvironmentsPageParams{
		PageSize:       req.PageSize,
		Cursor:         req.Cursor,
		OrderBy:        coremodel.OrderBy(req.OrderBy),
		OrderDirection: coremodel.OrderDirection(req.OrderDirection),
	}

	page, err := s.core.GetEnvironmentsPage(ctx, arg)
	if err != nil {
		return nil, err
	}

	res := &model.EnvironmentsPage{
		Environments: convert.EnvironmentSummariesFromCore(page.Items),
		Before:       page.Before,
		After:        page.After,
	}

	return res, nil
}

func (s *Service) GetEnvironment(
	ctx context.Context,
	ref string,
) (*model.Environment, error) {
	env, err := s.core.GetEnvironment(ctx, ref)
	if err != nil {
		return nil, err
	}

	res := convert.EnvironmentFromCore(env)

	return &res, nil
}

type CreateEnvironmentRequest struct {
	Name        string
	Description string
	Services    []model.EnvironmentService
}

func (s *Service) CreateEnvironment(
	ctx context.Context,
	req *CreateEnvironmentRequest,
) (*model.Environment, error) {
	arg := &coreapi.CreateEnvironmentParams{
		Name:        req.Name,
		Description: req.Description,
		Spec: coremodel.EnvironmentSpec{
			Services: convert.ServicesToCore(req.Services),
		},
	}

	env, err := s.core.CreateEnvironment(ctx, arg)
	if err != nil {
		return nil, err
	}

	res := convert.EnvironmentFromCore(env)

	return &res, nil
}

func (s *Service) DeleteEnvironment(
	ctx context.Context,
	ref string,
) (*model.DeleteEnvironmentResult, error) {
	env, err := s.core.DeleteEnvironment(ctx, ref)
	if err != nil {
		return nil, err
	}

	res := &model.DeleteEnvironmentResult{
		ID:      env.ID,
		Name:    env.Name,
		Version: env.Version,
	}

	return res, nil
}
