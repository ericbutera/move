package uploads

import (
	"context"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
)

func (service *Service) History(
	ctx context.Context, userID uuid.UUID, params pagination.Params,
) (pagination.Page[activities.ActivityImport], error) {
	return pagination.FetchPage(ctx, params, pagination.PageQuery[activities.ActivityImport]{
		Count: func(ctx context.Context) (int, error) { return service.repository.CountImports(ctx, userID) },
		Fetch: func(ctx context.Context, params pagination.Params) ([]activities.ActivityImport, error) {
			return service.repository.ListImports(ctx, userID, params)
		},
	})
}

func (service *Service) Details(ctx context.Context, userID, id uuid.UUID) (activities.ActivityImport, error) {
	row, err := service.repository.Import(ctx, userID, id)
	if err != nil {
		return row, err
	}

	// Read Temporal only until an activity import result exists; never enqueue or repair on GET.
	if row.Status == activities.Processing {
		row.Status, err = service.submitter.Status(ctx, userID, id)
	}

	return row, err
}
