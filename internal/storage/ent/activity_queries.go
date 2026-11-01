package ent

import (
	"context"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/storage/ent/activity"
)

// SaveOriginal is append-only and safe when Temporal retries a completed write.
func (client *ActivityClient) SaveOriginal(ctx context.Context, input activityimport.Input) error {
	return client.Create().SetID(input.ID).SetUserPid(input.UserID).
		SetFilename(input.Filename).SetObjectKey(input.SourceKey()).SetSize(input.Size).
		OnConflictColumns(activity.FieldID).DoNothing().Exec(ctx)
}
