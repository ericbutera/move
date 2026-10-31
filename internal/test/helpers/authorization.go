package helpers

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/auth"
	mockhelpers "github.com/ericbutera/move/internal/test/helpers/mock"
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

	return mockhelpers.Result[account.Launch](gateway.tb, values), values.Error(1)
}

func (gateway *AuthorizationGatewayMock) Finish(
	ctx context.Context, owner string, input account.Callback,
) (account.Connection, error) {
	values := gateway.Called(ctx, owner, input)

	return mockhelpers.Result[account.Connection](gateway.tb, values), values.Error(1)
}

// AuthorizationRepositoryFake models owner-scoped persistence for service tests.
type AuthorizationRepositoryFake struct {
	Owners              map[int]*AuthorizationStoreFake
	CommittedOperations int
}

type AuthorizationStoreFake struct {
	Attempt           mo.Option[account.Attempt]
	Connection        mo.Option[account.Connection]
	PendingDisconnect bool
	DeactivationError error
}

func NewAuthorizationRepositoryFake() *AuthorizationRepositoryFake {
	return &AuthorizationRepositoryFake{Owners: map[int]*AuthorizationStoreFake{}}
}

func (repository *AuthorizationRepositoryFake) Current(
	_ context.Context, owner auth.User,
) (account.Status, error) {
	store := repository.Owner(owner.ID)

	return account.Status{Connection: store.Connection.ToPointer(), Disconnecting: store.PendingDisconnect}, nil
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
	if err := operation(repository.Owner(owner.ID)); err != nil {
		return err
	}

	repository.CommittedOperations++

	return nil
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

func (gateway *AuthorizationGatewayMock) Disconnect(ctx context.Context, owner string) error {
	return gateway.Called(ctx, owner).Error(0)
}

func (store *AuthorizationStoreFake) Deactivate(context.Context) error {
	if store.DeactivationError != nil {
		return store.DeactivationError
	}

	store.PendingDisconnect = store.PendingDisconnect || store.Connection.IsPresent()
	store.Connection = mo.None[account.Connection]()
	store.Attempt = mo.None[account.Attempt]()

	return nil
}

func (store *AuthorizationStoreFake) Disconnecting(context.Context) (bool, error) {
	return store.PendingDisconnect, nil
}

func (store *AuthorizationStoreFake) Disconnect(context.Context) error {
	store.PendingDisconnect = false

	return nil
}
