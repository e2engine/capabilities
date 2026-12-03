package api

import (
	"github.com/e2engine/core/pkg/errors"
	"github.com/e2engine/core/pkg/keys"
	"github.com/ygrebnov/errorc"

	"github.com/e2engine/capabilities/internal/service"
)

type Capabilities struct {
	internalService *service.Service
}

func NewCapabilities(coreService CoreService) *Capabilities {
	return &Capabilities{
		internalService: service.NewService(coreService),
	}
}

func validateResourceReference(ref, requestKind string) error {
	if len(ref) < 3 || len(ref) > 200 {
		return errorc.With(
			errors.ErrInvalidRequestParameters,
			errorc.String(keys.RequestKind, requestKind),
			errorc.String(keys.Validation, "ref length must be between 3 and 200 characters"),
		)
	}

	return nil
}
