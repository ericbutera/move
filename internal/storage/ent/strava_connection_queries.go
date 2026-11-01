package ent

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent/stravaconnection"
	"github.com/ericbutera/move/internal/storage/ent/user"
	"github.com/google/uuid"
)

func (client *StravaConnectionClient) FindForUser(
	ctx context.Context, appID string, userID int,
) (*StravaConnection, error) {
	return client.Query().Where(
		stravaconnection.AppIDEQ(appID), stravaconnection.UserIDEQ(userID),
	).Only(ctx)
}

func (client *StravaConnectionClient) ConnectUser(ctx context.Context, connection StravaConnection) error {
	return client.Create().SetUserID(connection.UserID).SetAppID(connection.AppID).
		SetLinkID(connection.LinkID).SetConnectionID(connection.ConnectionID).
		SetAthleteID(connection.AthleteID).SetGeneration(connection.Generation).SetEnabled(true).
		OnConflictColumns(stravaconnection.FieldAppID, stravaconnection.FieldUserID).
		UpdateNewValues().Exec(ctx)
}

func (client *StravaConnectionClient) DisableForUser(ctx context.Context, appID string, userID int) error {
	return client.Update().Where(
		stravaconnection.AppIDEQ(appID), stravaconnection.UserIDEQ(userID),
	).SetEnabled(false).Exec(ctx)
}

func (client *StravaConnectionClient) HasDisabledForUser(
	ctx context.Context, appID string, userID int,
) (bool, error) {
	return client.Query().Where(
		stravaconnection.AppIDEQ(appID), stravaconnection.UserIDEQ(userID), stravaconnection.EnabledEQ(false),
	).Exist(ctx)
}

func (client *StravaConnectionClient) DeleteDisabledForUser(ctx context.Context, appID string, userID int) error {
	_, err := client.Delete().Where(
		stravaconnection.AppIDEQ(appID), stravaconnection.UserIDEQ(userID), stravaconnection.EnabledEQ(false),
	).Exec(ctx)

	return err
}

func (client *StravaConnectionClient) CheckSchema(ctx context.Context) error {
	_, err := client.Query().Limit(1).IDs(ctx)

	return err
}

func (client *StravaConnectionClient) FindForEnabledUser(
	ctx context.Context, appID string, pid uuid.UUID,
) (*StravaConnection, error) {
	return client.Query().Where(
		stravaconnection.AppIDEQ(appID),
		stravaconnection.HasUserWith(user.PidEQ(pid), user.DisabledEQ(false)),
	).Only(ctx)
}
