package auth

import (
	"context"
	"errors"

	"github.com/samber/mo"
)

type Service struct {
	verifier Verifier
	users    Users
}

func NewService(verifier Verifier, users Users) *Service {
	return &Service{verifier: verifier, users: users}
}

func (service *Service) Authenticate(ctx context.Context, token string) (Identity, error) {
	return service.verifier.Verify(ctx, token)
}

func (service *Service) Synchronize(ctx context.Context, identity Identity) (User, error) {
	return mo.TupleToResult(service.users.Resolve(ctx, identity)).Map(requireEnabledUser).Get()
}

func (service *Service) CurrentUser(ctx context.Context, identity Identity) (mo.Option[User], error) {
	user, err := mo.TupleToResult(service.users.Find(ctx, identity)).Map(requireEnabledUser).Get()
	if errors.Is(err, ErrUnauthenticated) {
		return mo.None[User](), nil
	}

	return mo.TupleToOption(user, err == nil), err
}

func requireEnabledUser(user User) (User, error) {
	if user.Disabled {
		return User{}, ErrAccessDenied
	}

	return user, nil
}
