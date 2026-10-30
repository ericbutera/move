package ent

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent/gatewayconnection"
)

func (client *GatewayConnectionClient) FindForOwner(
	ctx context.Context, appID string, ownerID int,
) (*GatewayConnection, error) {
	return client.Query().Where(
		gatewayconnection.AppIDEQ(appID), gatewayconnection.OwnerIDEQ(ownerID),
	).Only(ctx)
}

func (client *GatewayConnectionClient) ConnectOwner(ctx context.Context, connection GatewayConnection) error {
	return client.Create().SetOwnerID(connection.OwnerID).SetAppID(connection.AppID).
		SetLinkID(connection.LinkID).SetConnectionID(connection.ConnectionID).
		SetAthleteID(connection.AthleteID).SetGeneration(connection.Generation).SetEnabled(true).
		OnConflictColumns(gatewayconnection.FieldAppID, gatewayconnection.FieldOwnerID).
		UpdateNewValues().Exec(ctx)
}

func (client *GatewayConnectionClient) DisableForOwner(ctx context.Context, appID string, ownerID int) error {
	return client.Update().Where(
		gatewayconnection.AppIDEQ(appID), gatewayconnection.OwnerIDEQ(ownerID),
	).SetEnabled(false).Exec(ctx)
}

func (client *GatewayConnectionClient) HasDisabledForOwner(
	ctx context.Context, appID string, ownerID int,
) (bool, error) {
	return client.Query().Where(
		gatewayconnection.AppIDEQ(appID), gatewayconnection.OwnerIDEQ(ownerID), gatewayconnection.EnabledEQ(false),
	).Exist(ctx)
}

func (client *GatewayConnectionClient) DeleteDisabledForOwner(ctx context.Context, appID string, ownerID int) error {
	_, err := client.Delete().Where(
		gatewayconnection.AppIDEQ(appID), gatewayconnection.OwnerIDEQ(ownerID), gatewayconnection.EnabledEQ(false),
	).Exec(ctx)

	return err
}

func (client *GatewayConnectionClient) CheckSchema(ctx context.Context) error {
	_, err := client.Query().Limit(1).IDs(ctx)

	return err
}
