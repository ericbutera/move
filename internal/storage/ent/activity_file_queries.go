package ent

import (
	"context"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/storage/ent/activityfile"
	"github.com/google/uuid"
)

func (client *ActivityFileClient) FindForUser(ctx context.Context, userID, id uuid.UUID) (*ActivityFile, error) {
	return client.Query().Where(activityfile.IDEQ(id), activityfile.UserPidEQ(userID)).Only(ctx)
}

func (client *ActivityFileClient) Retain(ctx context.Context, source activities.ActivityFile) error {
	return client.Create().SetID(source.ID).SetUserPid(source.UserID).
		SetFilename(source.Filename).SetSha256(source.SHA256).SetSize(source.Size).Exec(ctx)
}
