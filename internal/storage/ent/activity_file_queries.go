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

func (client *ActivityFileClient) SaveActivityFile(ctx context.Context, activityFile activities.ActivityFile) error {
	return client.Create().SetID(activityFile.ID).SetUserPid(activityFile.UserID).
		SetFilename(activityFile.Filename).SetSha256(activityFile.SHA256).
		SetSize(activityFile.Size).SetObjectKey(activityFile.ObjectKey).Exec(ctx)
}
