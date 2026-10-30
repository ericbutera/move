package api

import (
	"context"

	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/auth"
)

func (handler *accountHandler) owner(ctx context.Context) (auth.User, error) {
	identity, err := requestIdentity(ctx)
	if err != nil {
		return auth.User{}, err
	}

	current, err := handler.authentication.CurrentUser(ctx, identity)
	if err != nil {
		return auth.User{}, err
	}

	owner, found := current.Get()
	if !found {
		return auth.User{}, auth.ErrUnauthenticated
	}

	if handler.service == nil {
		return auth.User{}, account.ErrUnavailable
	}

	return owner, nil
}
