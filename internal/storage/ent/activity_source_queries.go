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

func (client *ActivitySourceClient) Retain(ctx context.Context, source activities.Source) error {
	return client.Create().SetID(source.ID).SetOwnerPid(source.OwnerID).
		SetFilename(source.Filename).SetSha256(source.SHA256).SetSize(source.Size).Exec(ctx)
}
