package account_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/integrations/strava/account"
	"github.com/google/uuid"
	"github.com/samber/mo"
	"github.com/stretchr/testify/require"
)

type accountStore struct {
	attempt    mo.Option[account.Attempt]
	connection *account.Connection
}

func (store *accountStore) Current(context.Context, auth.User) (account.Status, error) {
	return account.Status{Connection: store.connection}, nil
}

func (store *accountStore) WithUser(_ context.Context,
	_ auth.User,
	operation func(account.AuthorizationStore) error,
) error {
	return operation(store)
}

func (store *accountStore) Load(context.Context) (mo.Option[account.Attempt], error) {
	return store.attempt, nil
}

func (store *accountStore) Save(_ context.Context, input account.Attempt) error {
	store.attempt = mo.Some(input)

	return nil
}

func (store *accountStore) Connect(_ context.Context, input account.Connection) error {
	store.connection = &input
	saved := store.attempt.MustGet()
	saved.Completed = true
	store.attempt = mo.Some(saved)

	return nil
}

func (store *accountStore) Disconnect(context.Context) error {
	store.connection = nil
	store.attempt = mo.None[account.Attempt]()

	return nil
}

type accountClient struct {
	state        string
	confirmed    int
	disconnected int
}

func (client *accountClient) Connect(_ context.Context, _, state string) (account.Launch, error) {
	client.state = state

	return account.Launch{
			AuthorizationID: uuid.NewString(),
			StartURL:        "https://gateway.example.test/oauth/strava/start",
			ExpiresAt:       time.Now().Add(time.Minute),
		},
		nil
}

func (client *accountClient) Finish(context.Context, string, account.Callback) (account.Connection, error) {
	client.confirmed++

	return account.Connection{LinkID: uuid.New(), ConnectionID: uuid.New(), AthleteID: 1, Generation: 1}, nil
}

func (client *accountClient) Disconnect(context.Context, string) error {
	client.disconnected++

	return nil
}

func accountSetup() (*account.Service, *accountStore, *accountClient, auth.User) {
	store := new(accountStore)
	client := new(accountClient)

	return account.NewService(store, client), store, client, auth.User{ID: 1, PID: uuid.NewString()}
}

func TestBrowserConfirmedEnrollmentAndRetry(t *testing.T) {
	t.Parallel()

	service, store, client, user := accountSetup()
	launch, err := service.Connect(t.Context(), user, "browser")
	require.NoError(t, err)
	require.Equal(t, account.Digest("browser"), store.attempt.MustGet().BrowserHash)

	input := account.Callback{
		AuthorizationID: launch.AuthorizationID,
		State:           client.state,
		BrowserVerifier: "browser",
		CompletionProof: "proof",
	}
	first, err := service.Finish(t.Context(), user, input)
	require.NoError(t, err)
	retry, err := service.Finish(t.Context(), user, input)
	require.NoError(t, err)
	require.Equal(t, first, retry)
	require.Equal(t, 1, client.confirmed)
}

func TestCallbackRejectsAnotherBrowser(t *testing.T) {
	t.Parallel()

	service, _, client, user := accountSetup()
	launch, err := service.Connect(t.Context(), user, "browser")
	require.NoError(t, err)
	_, err = service.Finish(t.Context(),
		user,
		account.Callback{
			AuthorizationID: launch.AuthorizationID,
			State:           client.state,
			BrowserVerifier: "other",
			CompletionProof: "proof",
		})
	require.ErrorIs(t, err, account.ErrAuthorization)
	require.Zero(t, client.confirmed)
}

func TestDisconnectRemovesOnlyTheAccountConnection(t *testing.T) {
	t.Parallel()

	service, store, client, user := accountSetup()
	store.connection = &account.Connection{LinkID: uuid.New()}

	require.NoError(t, service.Disconnect(t.Context(), user))
	require.Nil(t, store.connection)
	require.Equal(t, 1, client.disconnected)
}
