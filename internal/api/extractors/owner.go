package extractors

import (
	"github.com/ericbutera/move/internal/auth"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type ownerExtractor struct{ service *auth.Service }

// Owner resolves the enabled Move profile associated with a verified request identity.
func Owner(service *auth.Service) Extractor[uuid.UUID] {
	return ownerExtractor{service: service}.extract
}

func (extractor ownerExtractor) extract(ctx *echo.Context) (uuid.UUID, error) {
	identity, err := Identity(ctx)
	if err != nil {
		return uuid.Nil, err
	}

	current, err := extractor.service.CurrentUser(ctx.Request().Context(), identity)
	if err != nil {
		return uuid.Nil, err
	}

	user, ok := current.Get()
	if !ok {
		return uuid.Nil, auth.ErrUnauthenticated
	}

	return uuid.Parse(user.PID)
}
