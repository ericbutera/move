package ent

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent/stravauserauthorization"
)

func (client *StravaUserAuthorizationClient) FindForUser(
	ctx context.Context, appID string, userID int,
) (*StravaUserAuthorization, error) {
	return client.Query().Where(
		stravauserauthorization.AppIDEQ(appID), stravauserauthorization.UserIDEQ(userID),
	).Only(ctx)
}

func (client *StravaUserAuthorizationClient) SavePending(ctx context.Context,
	attempt StravaUserAuthorization,
) error {
	return client.Create().SetUserID(attempt.UserID).SetAppID(attempt.AppID).
		SetAuthorizationID(attempt.AuthorizationID).SetStateHash(attempt.StateHash).
		SetBrowserHash(attempt.BrowserHash).SetExpiresAt(attempt.ExpiresAt).SetCompleted(false).
		OnConflictColumns(stravauserauthorization.FieldAppID, stravauserauthorization.FieldUserID).
		UpdateNewValues().Exec(ctx)
}

func (client *StravaUserAuthorizationClient) CompleteForUser(ctx context.Context, appID string, userID int) error {
	return client.Update().Where(
		stravauserauthorization.AppIDEQ(appID), stravauserauthorization.UserIDEQ(userID),
	).SetCompleted(true).Exec(ctx)
}

func (client *StravaUserAuthorizationClient) InvalidateForUser(ctx context.Context,
	appID string,
	userID int,
) error {
	_, err := client.Delete().Where(
		stravauserauthorization.AppIDEQ(appID), stravauserauthorization.UserIDEQ(userID),
	).Exec(ctx)

	return err
}

func (client *StravaUserAuthorizationClient) CheckSchema(ctx context.Context) error {
	_, err := client.Query().Limit(1).IDs(ctx)

	return err
}
