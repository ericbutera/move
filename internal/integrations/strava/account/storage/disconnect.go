package storage

import "context"

func (store *authorizationStore) Disconnect(ctx context.Context) error {
	if err := store.client.StravaConnection.DeleteForUser(ctx, store.appID, store.userID); err != nil {
		return err
	}

	return store.client.StravaUserAuthorization.InvalidateForUser(ctx, store.appID, store.userID)
}
