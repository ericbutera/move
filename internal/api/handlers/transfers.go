package handlers

import (
	"context"
	"net/http"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type ArchiveTransfers interface {
	Serve(uuid.UUID, http.ResponseWriter, *http.Request)
	Complete(context.Context, uuid.UUID, string) (uploads.ArchiveStatus, error)
}

type Transfers struct{ service ArchiveTransfers }

func NewTransfers(service ArchiveTransfers) *Transfers { return &Transfers{service: service} }

func (handler *Transfers) Stream(ctx *echo.Context, user identity.Principal) error {
	ctx.Response().Header().Set("Cache-Control", "no-store")

	if err := models.StreamDeadline(ctx.Response()); err != nil {
		return err
	}

	handler.service.Serve(user.ID, ctx.Response(), ctx.Request())

	return nil
}

func (handler *Transfers) Complete(ctx context.Context, user identity.Principal, input *models.ArchiveCompleteRequest,
) (*models.ArchiveResponse, error) {
	result, err := handler.service.Complete(ctx, user.ID, input.ID)

	return archiveResponse(result, err)
}
