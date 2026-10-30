package ent

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent/stravauserauthorization"
)

func (client *StravaUserAuthorizationClient) FindForOwner(
	ctx context.Context, appID string, ownerID int,
) (*StravaUserAuthorization, error) {
	return client.Query().Where(
		stravauserauthorization.AppIDEQ(appID), stravauserauthorization.OwnerIDEQ(ownerID),
	).Only(ctx)
}

func (client *StravaUserAuthorizationClient) SavePending(ctx context.Context, attempt StravaUserAuthorization) error {
	return client.Create().SetOwnerID(attempt.OwnerID).SetAppID(attempt.AppID).
		SetAuthorizationID(attempt.AuthorizationID).SetStateHash(attempt.StateHash).
		SetBrowserHash(attempt.BrowserHash).SetExpiresAt(attempt.ExpiresAt).SetCompleted(false).
		OnConflictColumns(stravauserauthorization.FieldAppID, stravauserauthorization.FieldOwnerID).
		UpdateNewValues().Exec(ctx)
}

func (client *StravaUserAuthorizationClient) CompleteForOwner(ctx context.Context, appID string, ownerID int) error {
	return client.Update().Where(
		stravauserauthorization.AppIDEQ(appID), stravauserauthorization.OwnerIDEQ(ownerID),
	).SetCompleted(true).Exec(ctx)
}

func (client *StravaUserAuthorizationClient) InvalidateForOwner(ctx context.Context, appID string, ownerID int) error {
	_, err := client.Delete().Where(
		stravauserauthorization.AppIDEQ(appID), stravauserauthorization.OwnerIDEQ(ownerID),
	).Exec(ctx)

	return err
}

func (client *StravaUserAuthorizationClient) CheckSchema(ctx context.Context) error {
	_, err := client.Query().Limit(1).IDs(ctx)

	return err
}
