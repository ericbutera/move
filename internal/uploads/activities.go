package uploads

import (
	"context"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
)

func (service *Service) List(
	ctx context.Context, ownerID uuid.UUID, input importer.ActivityQuery,
) (pagination.CursorPage[importer.Activity], error) {
	return pagination.FetchCursorPage(ctx, input.CursorParams, pagination.CursorQuery[importer.Activity, importer.Cursor]{
		Fetch: func(ctx context.Context, params pagination.CursorParams[importer.Cursor]) ([]importer.Activity, error) {
			return service.repository.List(ctx, ownerID, importer.ActivityQuery{CursorParams: params, Filters: input.Filters})
		},
		Key: func(row importer.Activity) importer.Cursor { return importer.Cursor{Start: row.Start, ID: row.ID} },
	})
}
