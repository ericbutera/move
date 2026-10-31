package ent

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent/stravaconnection"
)

func (client *StravaConnectionClient) FindForOwner(
	ctx context.Context, appID string, ownerID int,
) (*StravaConnection, error) {
	return client.Query().Where(
		stravaconnection.AppIDEQ(appID), stravaconnection.OwnerIDEQ(ownerID),
	).Only(ctx)
}

func (client *StravaConnectionClient) ConnectOwner(ctx context.Context, connection StravaConnection) error {
	return client.Create().SetOwnerID(connection.OwnerID).SetAppID(connection.AppID).
		SetLinkID(connection.LinkID).SetConnectionID(connection.ConnectionID).
		SetAthleteID(connection.AthleteID).SetGeneration(connection.Generation).SetEnabled(true).
		OnConflictColumns(stravaconnection.FieldAppID, stravaconnection.FieldOwnerID).
		UpdateNewValues().Exec(ctx)
}

func (client *StravaConnectionClient) DisableForOwner(ctx context.Context, appID string, ownerID int) error {
	return client.Update().Where(
		stravaconnection.AppIDEQ(appID), stravaconnection.OwnerIDEQ(ownerID),
	).SetEnabled(false).Exec(ctx)
}

func (client *StravaConnectionClient) HasDisabledForOwner(
	ctx context.Context, appID string, ownerID int,
) (bool, error) {
	return client.Query().Where(
		stravaconnection.AppIDEQ(appID), stravaconnection.OwnerIDEQ(ownerID), stravaconnection.EnabledEQ(false),
	).Exist(ctx)
}

func (client *StravaConnectionClient) DeleteDisabledForOwner(ctx context.Context, appID string, ownerID int) error {
	_, err := client.Delete().Where(
		stravaconnection.AppIDEQ(appID), stravaconnection.OwnerIDEQ(ownerID), stravaconnection.EnabledEQ(false),
	).Exec(ctx)

	return err
}

func (client *StravaConnectionClient) CheckSchema(ctx context.Context) error {
	_, err := client.Query().Limit(1).IDs(ctx)

	return err
}
