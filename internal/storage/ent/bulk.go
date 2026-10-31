package ent

import (
	"context"
	"errors"
	"strconv"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/bulk/archive"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/ericbutera/move/internal/storage/ent/bulkitem"
	"github.com/ericbutera/move/internal/storage/ent/bulkjob"
	"github.com/google/uuid"
)

// ChangeBulkJob serializes checkpoint mutations with their item writes in one transaction.
func (client *Client) ChangeBulkJob(
	ctx context.Context, key bulk.Key, change func(*Client, *BulkJob) error,
) (err error) {
	tx, err := client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, tx.Rollback())
		}
	}()

	row, err := tx.BulkJob.Query().Where(bulkjob.IDEQ(key.ID), bulkjob.OwnerPidEQ(key.OwnerID)).ForUpdate().Only(ctx)
	if err != nil {
		return err
	}

	if err = change(tx.Client(), row); err != nil {
		return err
	}

	return tx.Commit()
}

func (client *Client) BeginBulk(ctx context.Context, input bulk.Run) (out bulk.Progress, err error) {
	err = client.ChangeBulkJob(ctx, input.Key, func(tx *Client, row *BulkJob) error {
		if input.AttemptID == "" {
			return bulk.ErrProgress
		}

		if row.AttemptID != input.AttemptID {
			if input.Resume {
				return bulk.ErrProgress
			}

			if resetErr := tx.ResumeBulkItems(ctx, input.Key); resetErr != nil {
				return resetErr
			}
		}

		status := bulk.Scanning
		if row.Inventoried {
			status = bulk.Processing
		}

		update := tx.BulkJob.UpdateOne(row).SetAttemptID(input.AttemptID).SetStatus(status).SetError("")
		if updateErr := update.Exec(ctx); updateErr != nil {
			return updateErr
		}

		var readErr error

		out, readErr = tx.BulkProgress(ctx, input.Key)

		return readErr
	})

	return out, err
}

func (client *Client) ResumeBulkItems(ctx context.Context, key bulk.Key) error {
	first, err := client.BulkItem.Query().Where(
		bulkitem.JobIDEQ(key.ID), bulkitem.OwnerPidEQ(key.OwnerID), bulkitem.StatusIn(bulk.Pending, bulk.Failed),
	).Order(Asc(bulkitem.FieldSequence)).First(ctx)
	if IsNotFound(err) {
		return nil
	}

	if err != nil {
		return err
	}

	if err = client.BulkItem.Update().Where(
		bulkitem.JobIDEQ(key.ID), bulkitem.OwnerPidEQ(key.OwnerID), bulkitem.StatusEQ(bulk.Failed),
	).SetStatus(bulk.Pending).SetError("").Exec(ctx); err != nil {
		return err
	}

	return client.BulkJob.UpdateOneID(key.ID).SetNext(first.Sequence).Exec(ctx)
}

func (client *Client) BulkProgress(ctx context.Context, key bulk.Key) (bulk.Progress, error) {
	row, err := client.BulkJob.Query().Where(bulkjob.IDEQ(key.ID), bulkjob.OwnerPidEQ(key.OwnerID)).Only(ctx)
	if err != nil {
		return bulk.Progress{}, err
	}

	var counts []struct {
		Status string
		Total  int
	}

	err = client.BulkItem.Query().Where(bulkitem.JobIDEQ(key.ID), bulkitem.OwnerPidEQ(key.OwnerID)).
		GroupBy(bulkitem.FieldStatus).Aggregate(As(Count(), "total")).Scan(ctx, &counts)
	if err != nil {
		return bulk.Progress{}, err
	}

	progress := bulk.Progress{Job: row.BulkModel(), Total: row.Scan.Total}

	for _, count := range counts {
		if count.Status != bulk.Pending {
			progress.Processed += count.Total
		}

		switch count.Status {
		case bulk.Failed:
			progress.Failed = count.Total
		case "imported", "unchanged":
			progress.Imported += count.Total
		case "rejected_duplicate":
			progress.Duplicates = count.Total
		}
	}

	return progress, nil
}

func (row *BulkJob) BulkModel() bulk.Job {
	return bulk.Job{
		ID: row.ID, OwnerID: row.OwnerPid, Filename: row.Filename, Provider: bulk.Provider(row.Provider),
		Status: row.Status, AttemptID: row.AttemptID, Error: row.Error, Scan: row.Scan,
		Inventoried: row.Inventoried, Next: row.Next, CreatedAt: row.CreatedAt,
	}
}

func (row *BulkItem) BulkModel() bulk.Item {
	return bulk.Item{
		ID: row.ID, OwnerID: row.OwnerPid, JobID: row.JobID, Sequence: row.Sequence,
		Entry: row.Entry, Status: row.Status, Error: row.Error, Result: row.Result,
	}
}

func (client *Client) SaveBulkInventory(ctx context.Context, input bulk.Run, batch archive.Batch) error {
	key := input.Key

	return client.ChangeBulkJob(ctx, key, func(tx *Client, row *BulkJob) error {
		if row.AttemptID != input.AttemptID {
			return bulk.ErrProgress
		}

		if row.Inventoried || row.Provider != batch.Kind {
			return bulk.ErrProgress
		}

		if row.Scan == batch.Next {
			return nil
		}

		if row.Scan.Total != batch.Start || batch.Next.Total != batch.Start+len(batch.Entries) {
			return bulk.ErrProgress
		}

		builders := make([]*BulkItemCreate, 0, len(batch.Entries))
		for offset, entry := range batch.Entries {
			sequence := batch.Start + offset
			id := uuid.NewSHA1(key.ID, []byte(strconv.Itoa(sequence)))
			builders = append(builders, tx.BulkItem.Create().SetID(id).SetJobID(key.ID).SetOwnerPid(key.OwnerID).
				SetSequence(sequence).SetEntry(entry))
		}

		if err := tx.BulkItem.CreateBulk(builders...).Exec(ctx); err != nil {
			return err
		}

		return tx.BulkJob.UpdateOne(row).SetScan(batch.Next).Exec(ctx)
	})
}

func (client *Client) CompleteBulkInventory(ctx context.Context, input bulk.Run) (out bulk.Progress, err error) {
	key := input.Key
	err = client.ChangeBulkJob(ctx, key, func(tx *Client, row *BulkJob) error {
		if row.AttemptID != input.AttemptID {
			return bulk.ErrProgress
		}

		count, countErr := tx.BulkItem.Query().Where(bulkitem.JobIDEQ(key.ID), bulkitem.OwnerPidEQ(key.OwnerID)).Count(ctx)
		if countErr != nil {
			return countErr
		}

		if count == 0 || count != row.Scan.Total {
			return archive.ErrArchive
		}

		update := tx.BulkJob.UpdateOne(row).SetInventoried(true).SetStatus(bulk.Processing)
		if updateErr := update.Exec(ctx); updateErr != nil {
			return updateErr
		}

		var readErr error

		out, readErr = tx.BulkProgress(ctx, key)

		return readErr
	})

	return out, err
}

func (client *Client) SaveBulkOutcome(ctx context.Context, input bulk.Outcome) (out bulk.Progress, err error) {
	key := bulk.Key{ID: input.Item.JobID, OwnerID: input.Item.OwnerID}
	err = client.ChangeBulkJob(ctx, key, func(tx *Client, job *BulkJob) error {
		row, rowErr := tx.BulkItem.Query().Where(bulkitem.IDEQ(input.Item.ID), bulkitem.JobIDEQ(key.ID),
			bulkitem.OwnerPidEQ(key.OwnerID), bulkitem.SequenceEQ(input.Item.Sequence)).Only(ctx)
		if rowErr != nil {
			return rowErr
		}

		if job.AttemptID != input.Item.AttemptID {
			return bulk.ErrProgress
		}

		if !job.Inventoried || row.Sequence < job.Next && row.Status == bulk.Pending {
			return bulk.ErrProgress
		}

		if row.Status == bulk.Pending {
			first, readErr := tx.BulkItem.Query().Where(
				bulkitem.JobIDEQ(key.ID), bulkitem.OwnerPidEQ(key.OwnerID), bulkitem.StatusEQ(bulk.Pending),
			).Order(Asc(bulkitem.FieldSequence)).First(ctx)
			if readErr != nil {
				return readErr
			}

			if first.ID != row.ID {
				return bulk.ErrProgress
			}

			if saveErr := tx.SaveBulkDecision(ctx, row, input); saveErr != nil {
				return saveErr
			}

			if updateErr := tx.BulkJob.UpdateOne(job).SetNext(row.Sequence + 1).Exec(ctx); updateErr != nil {
				return updateErr
			}
		}

		var readErr error

		out, readErr = tx.BulkProgress(ctx, key)

		return readErr
	})

	return out, err
}

func (client *Client) SaveBulkDecision(ctx context.Context, row *BulkItem, input bulk.Outcome) error {
	update := client.BulkItem.UpdateOne(row).SetError(input.Error)
	if input.Result == nil {
		if input.Error == "" {
			return bulk.ErrProgress
		}

		return update.SetStatus(bulk.Failed).Exec(ctx)
	}

	command := activityimport.NewInput(row.OwnerPid, row.ID, false)
	if input.Error != "" || !input.Result.Matches(command) {
		return bulk.ErrProgress
	}

	return update.SetStatus(input.Result.Status).SetResult(input.Result).Exec(ctx)
}

func (client *Client) FinishBulk(ctx context.Context, input bulk.Final) error {
	return client.ChangeBulkJob(ctx, input.Key, func(tx *Client, row *BulkJob) error {
		if row.AttemptID != input.AttemptID {
			return bulk.ErrProgress
		}

		if input.Status == bulk.Completed {
			progress, err := tx.BulkProgress(ctx, input.Key)
			if err != nil {
				return err
			}

			if !row.Inventoried || progress.Processed != progress.Total || progress.ExceedsFailureLimit() {
				return bulk.ErrProgress
			}
		}

		return tx.BulkJob.UpdateOne(row).SetStatus(input.Status).SetError(input.Error).Exec(ctx)
	})
}

func (client *BulkJobClient) CreateForOwner(ctx context.Context, input bulk.Job) error {
	return client.Create().SetID(input.ID).SetOwnerPid(input.OwnerID).SetFilename(input.Filename).
		SetProvider(string(input.Provider)).Exec(ctx)
}

func (client *BulkJobClient) FindForOwner(ctx context.Context, key bulk.Key) (*BulkJob, error) {
	return client.Query().Where(bulkjob.IDEQ(key.ID), bulkjob.OwnerPidEQ(key.OwnerID)).Only(ctx)
}

func (client *BulkJobClient) CountForOwner(ctx context.Context, owner uuid.UUID) (int, error) {
	return client.Query().Where(bulkjob.OwnerPidEQ(owner)).Count(ctx)
}

func (client *BulkJobClient) ListForOwner(
	ctx context.Context, owner uuid.UUID, params pagination.Params,
) ([]*BulkJob, error) {
	return client.Query().Where(bulkjob.OwnerPidEQ(owner)).Order(Desc(bulkjob.FieldCreatedAt), Desc(bulkjob.FieldID)).
		Offset(params.Offset()).Limit(params.PerPage).All(ctx)
}

func (client *BulkItemClient) PendingForOwner(ctx context.Context, key bulk.Key, next int) ([]*BulkItem, error) {
	return client.Query().Where(bulkitem.JobIDEQ(key.ID), bulkitem.OwnerPidEQ(key.OwnerID),
		bulkitem.StatusEQ(bulk.Pending), bulkitem.SequenceGTE(next)).Order(Asc(bulkitem.FieldSequence)).Limit(16).All(ctx)
}

func (client *BulkItemClient) CountForOwner(ctx context.Context, key bulk.Key) (int, error) {
	return client.Query().Where(bulkitem.JobIDEQ(key.ID), bulkitem.OwnerPidEQ(key.OwnerID)).Count(ctx)
}

func (client *BulkItemClient) ListForOwner(
	ctx context.Context, key bulk.Key, params pagination.Params,
) ([]*BulkItem, error) {
	return client.Query().Where(bulkitem.JobIDEQ(key.ID), bulkitem.OwnerPidEQ(key.OwnerID)).
		Order(Asc(bulkitem.FieldSequence)).Offset(params.Offset()).Limit(params.PerPage).All(ctx)
}

func (client *BulkItemClient) FindForOwner(ctx context.Context, key bulk.Key) (*BulkItem, error) {
	return client.Query().Where(bulkitem.IDEQ(key.ID), bulkitem.OwnerPidEQ(key.OwnerID)).Only(ctx)
}

// ReserveBulkSource bounds total inflated source bytes once per stable item identity.
func (client *Client) ReserveBulkSource(ctx context.Context, item bulk.Item, size int64) error {
	key := bulk.Key{ID: item.JobID, OwnerID: item.OwnerID}

	return client.ChangeBulkJob(ctx, key, func(tx *Client, job *BulkJob) error {
		row, err := tx.BulkItem.FindForOwner(ctx, item.Key)
		if err != nil {
			return err
		}

		if job.AttemptID != item.AttemptID || row.JobID != job.ID || !job.Inventoried || size <= 0 {
			return bulk.ErrProgress
		}

		if row.SourceSize != 0 {
			if row.SourceSize != size {
				return bulk.ErrProgress
			}

			return nil
		}

		if uint64(size) > archive.MaxExpandedSize-uint64(job.RetainedBytes) {
			return archive.ErrArchive
		}

		if err = tx.BulkItem.UpdateOne(row).SetSourceSize(size).Exec(ctx); err != nil {
			return err
		}

		return tx.BulkJob.UpdateOne(job).AddRetainedBytes(size).Exec(ctx)
	})
}
