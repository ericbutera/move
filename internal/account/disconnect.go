package account

import (
	"context"

	"github.com/ericbutera/move/internal/auth"
)

func (service *Service) Disconnect(ctx context.Context, user auth.User) error {
	// Commit the local fence separately so failed remote cleanup cannot roll it back.
	if err := service.repository.WithUser(ctx, user, func(store AuthorizationStore) error {
		return store.Deactivate(ctx)
	}); err != nil {
		return err
	}

	return service.repository.WithUser(ctx, user, func(store AuthorizationStore) error {
		pending, err := store.Disconnecting(ctx)
		if err != nil || !pending {
			return err
		}

		if service.gateway == nil {
			return ErrUnavailable
		}

		// The user lock serializes cleanup with reconnects and duplicate disconnects.
		if err := service.gateway.Disconnect(ctx, user.PID); err != nil {
			return err
		}

		return store.Disconnect(ctx)
	})
}
