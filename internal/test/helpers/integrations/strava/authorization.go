package strava

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/integrations/strava/account"
	"github.com/ericbutera/move/internal/test/fixtures"
	stravafixtures "github.com/ericbutera/move/internal/test/fixtures/integrations/strava"
	mockhelpers "github.com/ericbutera/move/internal/test/helpers/mock"
	"github.com/samber/mo"
	"github.com/stretchr/testify/mock"
)

type AuthorizationClientMock struct {
	mock.Mock

	tb testing.TB
}

func NewAuthorizationClientMock(tb testing.TB) *AuthorizationClientMock {
	tb.Helper()
	client := &AuthorizationClientMock{tb: tb}
	client.Test(tb)
	tb.Cleanup(func() { client.AssertExpectations(tb) })

	return client
}

func (client *AuthorizationClientMock) Connect(ctx context.Context, user, state string) (account.Launch, error) {
	values := client.Called(ctx, user, state)

	return mockhelpers.Result[account.Launch](client.tb, values), values.Error(1)
}

func (client *AuthorizationClientMock) Finish(
	ctx context.Context, user string, input account.Callback,
) (account.Connection, error) {
	values := client.Called(ctx, user, input)

	return mockhelpers.Result[account.Connection](client.tb, values), values.Error(1)
}

// AuthorizationRepositoryFake models user-scoped persistence for service tests.
type AuthorizationRepositoryFake struct {
	Users               map[int]*AuthorizationStoreFake
	CommittedOperations int
}

type AuthorizationStoreFake struct {
	Attempt           mo.Option[account.Attempt]
	Connection        mo.Option[account.Connection]
	PendingDisconnect bool
	DeactivationError error
}

func NewAuthorizationRepositoryFake() *AuthorizationRepositoryFake {
	return &AuthorizationRepositoryFake{Users: map[int]*AuthorizationStoreFake{}}
}

func (repository *AuthorizationRepositoryFake) Current(
	_ context.Context, user auth.User,
) (account.Status, error) {
	store := repository.User(user.ID)

	return account.Status{Connection: store.Connection.ToPointer(), Disconnecting: store.PendingDisconnect}, nil
}

func (repository *AuthorizationRepositoryFake) User(id int) *AuthorizationStoreFake {
	if repository.Users[id] == nil {
		repository.Users[id] = &AuthorizationStoreFake{}
	}

	return repository.Users[id]
}

func (repository *AuthorizationRepositoryFake) WithUser(
	_ context.Context, user auth.User, operation func(account.AuthorizationStore) error,
) error {
	if err := operation(repository.User(user.ID)); err != nil {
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

func (client *AuthorizationClientMock) Disconnect(ctx context.Context, user string) error {
	return client.Called(ctx, user).Error(0)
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

type AuthorizationServiceTest struct {
	State      string
	Fixture    stravafixtures.AuthorizationFixture
	Client     *AuthorizationClientMock
	Repository *AuthorizationRepositoryFake
	Service    *account.Service
}

func NewAuthorizationServiceTest(tb testing.TB) *AuthorizationServiceTest {
	tb.Helper()

	fixture := stravafixtures.Authorization(fixtures.New(fixtures.DefaultSeed).AuthUser(1), fixtures.DefaultSeed+1)
	client := NewAuthorizationClientMock(tb)
	repository := NewAuthorizationRepositoryFake()
	repository.User(fixture.User.ID).Attempt = mo.Some(fixture.Attempt)

	return &AuthorizationServiceTest{
		Fixture: fixture, Client: client, Repository: repository, Service: account.NewService(repository, client),
	}
}

func (setup *AuthorizationServiceTest) ExpectConnect() {
	setup.Client.On("Connect", mock.Anything, setup.Fixture.User.PID, mock.AnythingOfType("string")).
		Run(func(args mock.Arguments) { setup.State = args.String(2) }).Return(setup.Fixture.Launch, nil).Once()
}

func (setup *AuthorizationServiceTest) ExpectedAttempt() account.Attempt {
	return account.Attempt{
		Launch:      setup.Fixture.Launch,
		StateHash:   stravafixtures.AuthorizationHash(setup.State),
		BrowserHash: stravafixtures.AuthorizationHash(setup.Fixture.Input.BrowserVerifier),
	}
}

func (setup *AuthorizationServiceTest) ExpectFinish() {
	setup.Client.On("Finish", mock.Anything, setup.Fixture.User.PID, setup.Fixture.Input).
		Return(setup.Fixture.Connection, nil).Once()
}

func NewConnectedAuthorizationTest(tb testing.TB) *AuthorizationServiceTest {
	tb.Helper()
	setup := NewAuthorizationServiceTest(tb)
	setup.Repository.User(setup.Fixture.User.ID).Connection = mo.Some(setup.Fixture.Connection)

	return setup
}

func (setup *AuthorizationServiceTest) ExpectDisconnect() *account.Status {
	before := new(account.Status)

	setup.Client.On("Disconnect", mock.Anything, setup.Fixture.User.PID).
		Run(func(mock.Arguments) {
			*before, _ = setup.Repository.Current(context.Background(), setup.Fixture.User)
		}).Return(nil).Once()

	return before
}
