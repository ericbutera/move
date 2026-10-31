// Package bulk persists owner-scoped archive jobs and checkpoints.
package bulk

import (
	"context"

	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/bulk/archive"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type Repository struct{ client *ent.Client }

func NewRepository(client *ent.Client) *Repository { return &Repository{client: client} }
func (repository *Repository) Create(ctx context.Context, job bulk.Job) error {
	return repository.client.BulkJob.CreateForOwner(ctx, job)
}

func (repository *Repository) Job(ctx context.Context, key bulk.Key) (bulk.Job, error) {
	row, err := repository.client.BulkJob.FindForOwner(ctx, key)
	if err != nil {
		return bulk.Job{}, notFound(err)
	}

	return row.BulkModel(), nil
}

func (repository *Repository) Begin(ctx context.Context, input bulk.Run) (bulk.Progress, error) {
	return repository.client.BeginBulk(ctx, input)
}

func (repository *Repository) SaveInventory(ctx context.Context, input bulk.Run, batch archive.Batch) error {
	return repository.client.SaveBulkInventory(ctx, input, batch)
}

func (repository *Repository) InventoryComplete(ctx context.Context, input bulk.Run) (bulk.Progress, error) {
	return repository.client.CompleteBulkInventory(ctx, input)
}

func (repository *Repository) Progress(ctx context.Context, key bulk.Key) (bulk.Progress, error) {
	progress, err := repository.client.BulkProgress(ctx, key)

	return progress, notFound(err)
}

func (repository *Repository) Pending(ctx context.Context, key bulk.Key, next int) ([]bulk.Item, error) {
	rows, err := repository.client.BulkItem.PendingForOwner(ctx, key, next)

	return lo.Map(rows, func(row *ent.BulkItem, _ int) bulk.Item { return row.BulkModel() }), err
}

func (repository *Repository) SaveOutcome(ctx context.Context, input bulk.Outcome) (bulk.Progress, error) {
	return repository.client.SaveBulkOutcome(ctx, input)
}

func (repository *Repository) Finish(ctx context.Context, input bulk.Final) error {
	return repository.client.FinishBulk(ctx, input)
}

func (repository *Repository) Count(ctx context.Context, owner uuid.UUID) (int, error) {
	return repository.client.BulkJob.CountForOwner(ctx, owner)
}

func (repository *Repository) List(
	ctx context.Context, owner uuid.UUID, params pagination.Params,
) ([]bulk.Progress, error) {
	rows, err := repository.client.BulkJob.ListForOwner(ctx, owner, params)
	if err != nil {
		return nil, err
	}

	results := make([]bulk.Progress, 0, len(rows))
	for _, row := range rows {
		progress, readErr := repository.Progress(ctx, bulk.Key{ID: row.ID, OwnerID: owner})
		if readErr != nil {
			return nil, readErr
		}

		results = append(results, progress)
	}

	return results, nil
}

func (repository *Repository) CountItems(ctx context.Context, key bulk.Key) (int, error) {
	return repository.client.BulkItem.CountForOwner(ctx, key)
}

func (repository *Repository) Items(ctx context.Context, key bulk.Key, params pagination.Params) ([]bulk.Item, error) {
	rows, err := repository.client.BulkItem.ListForOwner(ctx, key, params)

	return lo.Map(rows, func(row *ent.BulkItem, _ int) bulk.Item { return row.BulkModel() }), err
}

func notFound(err error) error {
	if ent.IsNotFound(err) {
		return bulk.ErrNotFound
	}

	return err
}

func (repository *Repository) Item(ctx context.Context, key bulk.Key) (bulk.Item, error) {
	row, err := repository.client.BulkItem.FindForOwner(ctx, key)
	if err != nil {
		return bulk.Item{}, notFound(err)
	}

	return row.BulkModel(), nil
}

func (repository *Repository) ReserveSource(ctx context.Context, item bulk.Item, size int64) error {
	return repository.client.ReserveBulkSource(ctx, item, size)
}
