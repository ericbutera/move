package strava

import (
	"context"
	"net/url"

	"github.com/ericbutera/move/internal/integrations/strava/account"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type AuthorizationClient struct {
	client   stravav1.ConnectionServiceClient
	settings account.Config
}

func NewAuthorizationClient(settings account.Config) (*AuthorizationClient, *grpc.ClientConn, error) {
	if err := settings.Validate(); err != nil {
		return nil, nil, err
	}

	connection, err := NewConnection(ClientConfig{
		Address: settings.Address, ServerName: settings.ServerName, Principal: settings.Principal,
		CertFile: settings.CertFile, KeyFile: settings.KeyFile, CAFile: settings.CAFile, Timeout: settings.Timeout,
	})
	if err != nil {
		return nil, nil, err
	}

	client := &AuthorizationClient{client: stravav1.NewConnectionServiceClient(connection), settings: settings}

	return client, connection, nil
}

func (client *AuthorizationClient) Connect(ctx context.Context, userID, state string) (account.Launch, error) {
	callCtx, cancel := context.WithTimeout(ctx, client.settings.Timeout)
	defer cancel()

	response, err := client.client.BeginAuthorization(callCtx, &stravav1.BeginAuthorizationRequest{
		OwnerId: userID, ClientState: state, ReturnUrl: client.settings.SiteURL + "/api/account/strava/callback",
	})
	if err != nil {
		return account.Launch{}, account.ErrIntegration
	}

	start, err := url.Parse(response.GetStartUrl())
	if err != nil || start.User != nil || start.Fragment != "" ||
		start.Scheme+"://"+start.Host != client.settings.PublicURL || start.Path != "/oauth/strava/start" ||
		response.GetExpiresAt() == nil || response.GetExpiresAt().CheckValid() != nil {
		return account.Launch{}, account.ErrIntegration
	}

	return account.Launch{
		AuthorizationID: response.GetAuthorizationId(),
		StartURL:        response.GetStartUrl(), ExpiresAt: response.GetExpiresAt().AsTime(),
	}, nil
}

func (client *AuthorizationClient) Finish(
	ctx context.Context, userID string, input account.Callback,
) (account.Connection, error) {
	callCtx, cancel := context.WithTimeout(ctx, client.settings.Timeout)
	defer cancel()

	response, err := client.client.ConfirmAuthorization(callCtx, &stravav1.ConfirmAuthorizationRequest{
		OwnerId: userID, AuthorizationId: input.AuthorizationID, CompletionProof: input.CompletionProof,
	})
	if err != nil {
		status, lookupErr := client.client.GetAuthorization(callCtx,
			&stravav1.GetAuthorizationRequest{
				OwnerId:         userID,
				AuthorizationId: input.AuthorizationID,
			})
		if lookupErr != nil || status.GetStatus() != stravav1.AuthorizationStatus_AUTHORIZATION_STATUS_CONNECTED {
			return account.Connection{}, account.ErrIntegration
		}

		return authorizationConnection(status.GetConnection())
	}

	return authorizationConnection(response.GetConnection())
}

func authorizationConnection(value *stravav1.Connection) (account.Connection, error) {
	link, linkErr := uuid.Parse(value.GetLinkId())

	connection, connectionErr := uuid.Parse(value.GetConnectionId())
	if linkErr != nil || connectionErr != nil {
		return account.Connection{}, account.ErrIntegration
	}

	return account.Connection{
		LinkID: link, ConnectionID: connection,
		AthleteID: value.GetAthleteId(), Generation: value.GetGeneration(),
	}, nil
}

func (client *AuthorizationClient) Disconnect(ctx context.Context, userID string) error {
	callCtx, cancel := context.WithTimeout(ctx, client.settings.Timeout)
	defer cancel()

	_, err := client.client.UnlinkConnection(callCtx, &stravav1.UnlinkConnectionRequest{OwnerId: userID})
	if err != nil {
		return account.ErrIntegration
	}

	return nil
}

// NewAuthorizationAdapter shares an authenticated connection with source acquisition.
func NewAuthorizationAdapter(settings account.Config,
	client stravav1.ConnectionServiceClient,
) *AuthorizationClient {
	return &AuthorizationClient{client: client, settings: settings}
}
