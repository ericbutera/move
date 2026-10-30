package helpers

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/auth"
	"github.com/samber/mo"
	"github.com/stretchr/testify/mock"
)

type AuthorizationGatewayMock struct {
	mock.Mock

	tb testing.TB
}

func NewAuthorizationGatewayMock(tb testing.TB) *AuthorizationGatewayMock {
	tb.Helper()
	gateway := &AuthorizationGatewayMock{tb: tb}
	gateway.Test(tb)
	tb.Cleanup(func() { gateway.AssertExpectations(tb) })

	return gateway
}

func (gateway *AuthorizationGatewayMock) Connect(ctx context.Context, owner, state string) (account.Launch, error) {
	values := gateway.Called(ctx, owner, state)

	return mockResult[account.Launch](gateway.tb, values), values.Error(1)
}

func (gateway *AuthorizationGatewayMock) Finish(
	ctx context.Context, owner string, input account.Callback,
) (account.Connection, error) {
	values := gateway.Called(ctx, owner, input)

	return mockResult[account.Connection](gateway.tb, values), values.Error(1)
}

// AuthorizationRepositoryFake models owner-scoped persistence for service tests.
type AuthorizationRepositoryFake struct {
	Owners map[int]*AuthorizationStoreFake
}

type AuthorizationStoreFake struct {
	Attempt    mo.Option[account.Attempt]
	Connection mo.Option[account.Connection]
}

func NewAuthorizationRepositoryFake() *AuthorizationRepositoryFake {
	return &AuthorizationRepositoryFake{Owners: map[int]*AuthorizationStoreFake{}}
}

func (repository *AuthorizationRepositoryFake) Current(
	_ context.Context, owner auth.User,
) (mo.Option[account.Connection], error) {
	return repository.Owner(owner.ID).Connection, nil
}

func (repository *AuthorizationRepositoryFake) Owner(id int) *AuthorizationStoreFake {
	if repository.Owners[id] == nil {
		repository.Owners[id] = &AuthorizationStoreFake{}
	}

	return repository.Owners[id]
}

func (repository *AuthorizationRepositoryFake) WithOwner(
	_ context.Context, owner auth.User, operation func(account.AuthorizationStore) error,
) error {
	return operation(repository.Owner(owner.ID))
}

func (store *AuthorizationStoreFake) Load(context.Context) (mo.Option[account.Attempt], error) {
	return store.Attempt, nil
}

func (store *AuthorizationStoreFake) Save(_ context.Context, attempt account.Attempt) error {
	store.Attempt = mo.Some(attempt)

	return nil
}

func (store *AuthorizationStoreFake) Connect(_ context.Context, connection account.Connection) error {
	store.Connection = mo.Some(connection)
	attempt := store.Attempt.MustGet()
	attempt.Completed = true
	store.Attempt = mo.Some(attempt)

	return nil
}
