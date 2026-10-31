package ent

import (
	"context"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/storage/ent/activitysource"
	"github.com/google/uuid"
)

func (client *ActivitySourceClient) FindForOwner(ctx context.Context, ownerID, id uuid.UUID) (*ActivitySource, error) {
	return client.Query().Where(activitysource.IDEQ(id), activitysource.OwnerPidEQ(ownerID)).Only(ctx)
}

func (client *ActivitySourceClient) Retain(ctx context.Context, activityFile activities.ActivityFile) error {
	return client.Create().SetID(activityFile.ID).SetOwnerPid(activityFile.OwnerID).
		SetFilename(activityFile.Filename).SetSha256(activityFile.SHA256).
		SetSize(activityFile.Size).SetObjectKey(activityFile.ObjectKey).Exec(ctx)
}
