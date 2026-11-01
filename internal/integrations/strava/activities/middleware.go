package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/integrations/strava"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

func middleware(settings strava.ActivityConfig) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context, request any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler,
	) (any, error) {
		if !authenticated(ctx, settings.Principal) {
			return nil, status.Error(codes.PermissionDenied, "strava-integration service principal required")
		}

		ctx, cancel := context.WithTimeout(ctx, settings.Timeout)
		defer cancel()

		response, err := next(ctx, request)

		return response, rpcError(err)
	}
}

func authenticated(ctx context.Context, principal string) bool {
	caller, found := peer.FromContext(ctx)
	if !found {
		return false
	}

	info, valid := caller.AuthInfo.(credentials.TLSInfo)
	if !valid || len(info.State.VerifiedChains) == 0 || len(info.State.PeerCertificates) == 0 {
		return false
	}

	identities := info.State.PeerCertificates[0].URIs

	return len(identities) == 1 && identities[0].String() == principal
}

func rpcError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrUnsupported):
		return status.Error(codes.Unimplemented, ErrUnsupported.Error())
	case errors.Is(err, ErrInvalid):
		return status.Error(codes.InvalidArgument, ErrInvalid.Error())
	case errors.Is(err, ErrForbidden):
		return status.Error(codes.PermissionDenied, ErrForbidden.Error())
	case errors.Is(err, ErrConnection):
		return status.Error(codes.FailedPrecondition, ErrConnection.Error())
	case errors.Is(err, ErrCollision):
		return status.Error(codes.AlreadyExists, ErrCollision.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "activity delivery canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "activity delivery deadline exceeded")
	default:
		return status.Error(codes.Unavailable, "Strava activity delivery temporarily unavailable")
	}
}
