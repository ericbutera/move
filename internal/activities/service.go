package activities

import (
	"context"

	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
)

type Service struct{ repository Repository }

func NewService(repository Repository) *Service { return &Service{repository: repository} }

func (service *Service) List(
	ctx context.Context, ownerID uuid.UUID, input ActivityQuery,
) (pagination.CursorPage[Activity], error) {
	return pagination.FetchCursorPage(
		ctx, input.CursorParams, pagination.CursorQuery[Activity, Cursor]{
			Fetch: func(ctx context.Context, params pagination.CursorParams[Cursor]) ([]Activity, error) {
				return service.repository.List(ctx, ownerID, ActivityQuery{CursorParams: params, Filters: input.Filters})
			},
			Key: func(row Activity) Cursor {
				return Cursor{Start: row.Start, ID: row.ID}
			},
		},
	)
}
