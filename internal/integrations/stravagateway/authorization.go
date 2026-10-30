package stravagateway

import (
	"context"
	"net/url"

	"github.com/ericbutera/move/internal/account"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

type AuthorizationClient struct {
	client   gatewayv1.ConnectionServiceClient
	settings account.Config
}

func NewAuthorizationClient(settings account.Config) (*AuthorizationClient, *grpc.ClientConn, error) {
	if err := settings.Validate(); err != nil {
		return nil, nil, err
	}

	tlsConfig, err := loadTLS(Config{CertFile: settings.CertFile, KeyFile: settings.KeyFile, CAFile: settings.CAFile})
	if err != nil {
		return nil, nil, err
	}

	tlsConfig.RootCAs = tlsConfig.ClientCAs
	tlsConfig.ServerName = settings.ServerName

	connection, err := grpc.NewClient(settings.Address, grpc.WithTransportCredentials(credentials.NewTLS(tlsConfig)),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()))
	if err != nil {
		return nil, nil, err
	}

	client := &AuthorizationClient{client: gatewayv1.NewConnectionServiceClient(connection), settings: settings}

	return client, connection, nil
}

func (client *AuthorizationClient) Connect(ctx context.Context, ownerID, state string) (account.Launch, error) {
	callCtx, cancel := context.WithTimeout(ctx, client.settings.Timeout)
	defer cancel()

	response, err := client.client.BeginAuthorization(callCtx, &gatewayv1.BeginAuthorizationRequest{
		OwnerId: ownerID, ClientState: state, ReturnUrl: client.settings.SiteURL + "/api/account/strava/callback",
	})
	if err != nil {
		return account.Launch{}, account.ErrGateway
	}

	start, err := url.Parse(response.GetStartUrl())
	if err != nil || start.User != nil || start.Fragment != "" ||
		start.Scheme+"://"+start.Host != client.settings.GatewayURL || start.Path != "/oauth/strava/start" ||
		response.GetExpiresAt() == nil || response.GetExpiresAt().CheckValid() != nil {
		return account.Launch{}, account.ErrGateway
	}

	return account.Launch{
		AuthorizationID: response.GetAuthorizationId(),
		StartURL:        response.GetStartUrl(), ExpiresAt: response.GetExpiresAt().AsTime(),
	}, nil
}

func (client *AuthorizationClient) Finish(
	ctx context.Context, ownerID string, input account.Callback,
) (account.Connection, error) {
	callCtx, cancel := context.WithTimeout(ctx, client.settings.Timeout)
	defer cancel()

	response, err := client.client.ConfirmAuthorization(callCtx, &gatewayv1.ConfirmAuthorizationRequest{
		OwnerId: ownerID, AuthorizationId: input.AuthorizationID, CompletionProof: input.CompletionProof,
	})
	if err != nil {
		return account.Connection{}, account.ErrGateway
	}

	return authorizationConnection(response.GetConnection())
}

func authorizationConnection(value *gatewayv1.Connection) (account.Connection, error) {
	link, linkErr := uuid.Parse(value.GetLinkId())

	connection, connectionErr := uuid.Parse(value.GetConnectionId())
	if linkErr != nil || connectionErr != nil {
		return account.Connection{}, account.ErrGateway
	}

	return account.Connection{
		LinkID: link, ConnectionID: connection,
		AthleteID: value.GetAthleteId(), Generation: value.GetGeneration(),
	}, nil
}

func (client *AuthorizationClient) Disconnect(ctx context.Context, ownerID string) error {
	callCtx, cancel := context.WithTimeout(ctx, client.settings.Timeout)
	defer cancel()

	_, err := client.client.UnlinkConnection(callCtx, &gatewayv1.UnlinkConnectionRequest{OwnerId: ownerID})
	if err != nil {
		return account.ErrGateway
	}

	return nil
}
