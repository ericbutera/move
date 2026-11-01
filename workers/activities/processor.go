package activities

import (
	"context"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/storage/ent"
	"gocloud.dev/blob"
	"gocloud.dev/gcerrors"
)

type Processor struct {
	bucket   *blob.Bucket
	database *ent.Client
}

func NewProcessor(bucket *blob.Bucket, database *ent.Client) *Processor {
	return &Processor{bucket: bucket, database: database}
}

func (processor *Processor) StoreSource(ctx context.Context, input activityimport.Input) error {
	return processor.bucket.Copy(ctx, input.SourceKey(), input.ObjectKey, nil)
}

func (processor *Processor) CreateRecord(ctx context.Context, input activityimport.Input) error {
	if err := processor.database.Activity.SaveOriginal(ctx, input); err != nil {
		return err
	}

	err := processor.bucket.Delete(ctx, input.ObjectKey)
	if gcerrors.Code(err) == gcerrors.NotFound {
		return nil
	}

	return err
}
