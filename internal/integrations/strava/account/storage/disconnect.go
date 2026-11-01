package storage

import "context"

func (store *authorizationStore) Deactivate(ctx context.Context) error {
	if err := store.client.StravaConnection.DisableForUser(ctx, store.appID, store.userID); err != nil {
		return err
	}

	return store.client.StravaUserAuthorization.InvalidateForUser(ctx, store.appID, store.userID)
}

func (store *authorizationStore) Disconnecting(ctx context.Context) (bool, error) {
	return store.client.StravaConnection.HasDisabledForUser(ctx, store.appID, store.userID)
}

func (store *authorizationStore) Disconnect(ctx context.Context) error {
	return store.client.StravaConnection.DeleteDisabledForUser(ctx, store.appID, store.userID)
}
