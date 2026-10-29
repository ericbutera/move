package fixtures

import (
	integration "github.com/ericbutera/move/internal/integrations/strava"
	movev1 "github.com/ericbutera/move/sdk/move/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func RPCCredentials(value integration.Credentials) *movev1.ConnectionCredentials {
	return &movev1.ConnectionCredentials{
		OwnerId: value.OwnerID.String(), ConnectionId: value.ConnectionID.String(),
		AthleteId: value.AthleteID, AccessToken: value.AccessToken, ExpiresAt: timestamppb.New(value.ExpiresAt),
	}
}

func RPCSource(value integration.SourceReference) *movev1.SourceReference {
	return &movev1.SourceReference{
		OwnerId: value.OwnerID.String(), ConnectionId: value.ConnectionID.String(),
		ProviderActivityId: value.ProviderActivityID, SourceId: value.SourceID.String(), Revision: value.Revision,
	}
}
