// Package bulk adapts archive services to HTTP; owner extraction belongs to middleware.
package bulk

import (
	"context"

	models "github.com/ericbutera/move/internal/api/models/bulk"
	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
)

type Service interface {
	Create(context.Context, uuid.UUID, bulk.Provider, string) (bulk.Job, error)
	Start(context.Context, bulk.Key) (string, error)
	Progress(context.Context, bulk.Key) (bulk.Progress, error)
	History(context.Context, uuid.UUID, pagination.Params) (pagination.Page[bulk.Progress], error)
	Items(context.Context, bulk.Key, pagination.Params) (pagination.Page[bulk.Item], error)
}
type Handler struct{ service Service }

func New(service Service) *Handler { return &Handler{service: service} }
func (handler *Handler) History(
	ctx context.Context, owner uuid.UUID, input *models.HistoryRequest,
) (*models.HistoryResponse, error) {
	page, err := handler.service.History(ctx, owner, input.Params())
	if err != nil {
		return nil, err
	}

	return &models.HistoryResponse{CacheControl: "no-store", Body: pagination.Map(page, models.NewProgress)}, nil
}

func (handler *Handler) Progress(
	ctx context.Context, owner uuid.UUID, input *models.Request,
) (*models.ProgressResponse, error) {
	progress, err := handler.service.Progress(ctx, bulk.Key{ID: input.ID, OwnerID: owner})
	if err != nil {
		return nil, err
	}

	return &models.ProgressResponse{CacheControl: "no-store", Body: models.NewProgress(progress)}, nil
}

func (handler *Handler) Start(
	ctx context.Context, owner uuid.UUID, input *models.Request,
) (*models.AcceptedResponse, error) {
	attempt, err := handler.service.Start(ctx, bulk.Key{ID: input.ID, OwnerID: owner})
	if err != nil {
		return nil, err
	}

	return &models.AcceptedResponse{CacheControl: "no-store", Body: models.Accepted{ID: input.ID, AttemptID: attempt}}, nil
}

func (handler *Handler) Items(
	ctx context.Context, owner uuid.UUID, input *models.ItemsRequest,
) (*models.ItemsResponse, error) {
	page, err := handler.service.Items(ctx, bulk.Key{ID: input.ID, OwnerID: owner}, input.Params())
	if err != nil {
		return nil, err
	}

	return &models.ItemsResponse{CacheControl: "no-store", Body: pagination.Map(page, models.NewItem)}, nil
}
