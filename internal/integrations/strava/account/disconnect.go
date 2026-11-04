package account

import (
	"context"

	"github.com/ericbutera/move/internal/auth"
)

// Disconnect stops future synchronization. Accepted workflows and saved activities are untouched.
func (service *Service) Disconnect(ctx context.Context, user auth.User) error {
	if service.client == nil {
		return ErrUnavailable
	}

	return service.repository.WithUser(ctx, user, func(store AuthorizationStore) error {
		if err := service.client.Disconnect(ctx, user.PID); err != nil {
			return err
		}

		return store.Disconnect(ctx)
	})
}
