package ent

import (
	"context"
	"time"

	"github.com/ericbutera/move/internal/storage/ent/stravaconnection"
)

func (client *StravaConnectionClient) FindForUser(ctx context.Context, appID string,
	userID int,
) (*StravaConnection, error) {
	return client.Query().Where(stravaconnection.AppIDEQ(appID), stravaconnection.UserIDEQ(userID)).Only(ctx)
}

func (client *StravaConnectionClient) ConnectUser(ctx context.Context, connection StravaConnection) error {
	return client.Create().SetUserID(connection.UserID).SetAppID(connection.AppID).
		SetLinkID(connection.LinkID).SetConnectionID(connection.ConnectionID).
		SetAthleteID(connection.AthleteID).SetGeneration(connection.Generation).
		SetConnectedAt(time.Now()).SetBackfillPending(true).
		OnConflictColumns(stravaconnection.FieldAppID, stravaconnection.FieldUserID).UpdateNewValues().Exec(ctx)
}

func (client *StravaConnectionClient) DeleteForUser(ctx context.Context, appID string, userID int) error {
	_, err := client.Delete().Where(stravaconnection.AppIDEQ(appID), stravaconnection.UserIDEQ(userID)).Exec(ctx)

	return err
}

func (client *StravaConnectionClient) CheckSchema(ctx context.Context) error {
	_, err := client.Query().Limit(1).IDs(ctx)

	return err
}
