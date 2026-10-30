package account

import (
	"context"

	"github.com/ericbutera/move/internal/auth"
)

func (service *Service) Disconnect(ctx context.Context, owner auth.User) error {
	// Commit the local fence separately so failed remote cleanup cannot roll it back.
	if err := service.repository.WithOwner(ctx, owner, func(store AuthorizationStore) error {
		return store.Deactivate(ctx)
	}); err != nil {
		return err
	}

	return service.repository.WithOwner(ctx, owner, func(store AuthorizationStore) error {
		pending, err := store.Disconnecting(ctx)
		if err != nil || !pending {
			return err
		}

		if service.gateway == nil {
			return ErrUnavailable
		}

		// The owner lock serializes cleanup with reconnects and duplicate disconnects.
		if err := service.gateway.Disconnect(ctx, owner.PID); err != nil {
			return err
		}

		return store.Disconnect(ctx)
	})
}
