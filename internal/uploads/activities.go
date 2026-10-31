package uploads

import (
	"context"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
)

func (service *Service) List(
	ctx context.Context, ownerID uuid.UUID, input activities.ActivityQuery,
) (pagination.CursorPage[activities.Activity], error) {
	return pagination.FetchCursorPage(
		ctx, input.CursorParams, pagination.CursorQuery[activities.Activity, activities.Cursor]{
			Fetch: func(ctx context.Context, params pagination.CursorParams[activities.Cursor]) ([]activities.Activity, error) {
				return service.repository.List(ctx, ownerID, activities.ActivityQuery{CursorParams: params, Filters: input.Filters})
			},
			Key: func(row activities.Activity) activities.Cursor {
				return activities.Cursor{Start: row.Start, ID: row.ID}
			},
		},
	)
}
