package strava

import (
	"context"
	"errors"

	movev1 "github.com/ericbutera/move/sdk/move/v1"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func decodeSource(source *movev1.SourceReference) (SourceReference, error) {
	owner, ownerErr := uuid.Parse(source.GetOwnerId())
	connection, connectionErr := uuid.Parse(source.GetConnectionId())

	id, idErr := uuid.Parse(source.GetSourceId())
	if errors.Join(ownerErr, connectionErr, idErr) != nil {
		return SourceReference{}, terminal("Move returned an invalid source identity", invalidSource)
	}

	return SourceReference{
		OwnerID: owner, ConnectionID: connection, SourceID: id,
		ProviderActivityID: source.GetProviderActivityId(), Revision: source.GetRevision(),
	}, nil
}

func decodeCredentials(credentials *movev1.ConnectionCredentials) (Credentials, error) {
	owner, ownerErr := uuid.Parse(credentials.GetOwnerId())
	connection, connectionErr := uuid.Parse(credentials.GetConnectionId())

	expiry := credentials.GetExpiresAt()
	if errors.Join(ownerErr, connectionErr) != nil || expiry == nil || !expiry.IsValid() {
		return Credentials{}, terminal("Move returned invalid connection credentials", invalidSource)
	}

	return Credentials{
		OwnerID: owner, ConnectionID: connection, AthleteID: credentials.GetAthleteId(),
		AccessToken: credentials.GetAccessToken(), ExpiresAt: expiry.AsTime(),
	}, nil
}

func apiStatusError(err error) error {
	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}

	switch status.Code(err) {
	case codes.Unauthenticated, codes.PermissionDenied, codes.InvalidArgument, codes.FailedPrecondition,
		codes.AlreadyExists, codes.NotFound:
		return terminal("Move integration RPC rejected the request", rejected)
	default:
		return temporal.NewApplicationError("Move integration RPC unavailable", unavailable)
	}
}
