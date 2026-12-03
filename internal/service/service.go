package service

import (
	"github.com/e2engine/capabilities/model"
)

type Service struct {
	core CoreService
}

func NewService(
	core CoreService,
) *Service {
	return &Service{
		core: core,
	}
}

type ListParams struct {
	PageSize       int
	Cursor         string
	OrderBy        model.OrderBy
	OrderDirection model.OrderDirection
}
