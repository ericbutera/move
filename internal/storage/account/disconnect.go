package account

import "context"

func (store *authorizationStore) Deactivate(ctx context.Context) error {
	if err := store.client.StravaConnection.DisableForOwner(ctx, store.appID, store.ownerID); err != nil {
		return err
	}

	return store.client.StravaUserAuthorization.InvalidateForOwner(ctx, store.appID, store.ownerID)
}

func (store *authorizationStore) Disconnecting(ctx context.Context) (bool, error) {
	return store.client.StravaConnection.HasDisabledForOwner(ctx, store.appID, store.ownerID)
}

func (store *authorizationStore) Disconnect(ctx context.Context) error {
	return store.client.StravaConnection.DeleteDisabledForOwner(ctx, store.appID, store.ownerID)
}
