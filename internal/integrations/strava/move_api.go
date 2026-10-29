package strava

import (
	"context"
	"time"

	movev1 "github.com/ericbutera/move/sdk/move/v1"
	"github.com/samber/lo"
	"github.com/samber/mo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type APIClient struct {
	client  movev1.StravaWorkerServiceClient
	timeout time.Duration
}

func NewAPIClient(client movev1.StravaWorkerServiceClient, timeout time.Duration) *APIClient {
	return &APIClient{client: client, timeout: timeout}
}

func (api *APIClient) Connection(ctx context.Context, scope Scope) (Credentials, error) {
	ctx, cancel := context.WithTimeout(ctx, api.timeout)
	defer cancel()

	response, err := api.client.GetCredentials(ctx, &movev1.GetCredentialsRequest{
		OwnerId: scope.OwnerID.String(), ConnectionId: scope.ConnectionID.String(),
	})
	if err != nil {
		return Credentials{}, apiStatusError(err)
	}

	return decodeCredentials(response.GetCredentials())
}

func (api *APIClient) FindCapture(ctx context.Context, input CaptureInput) (mo.Option[SourceReference], error) {
	ctx, cancel := context.WithTimeout(ctx, api.timeout)
	defer cancel()

	response, err := api.client.GetCapture(ctx, &movev1.GetCaptureRequest{Identity: captureIdentity(input)})
	if status.Code(err) == codes.NotFound {
		return mo.None[SourceReference](), nil
	}

	if err != nil {
		return mo.None[SourceReference](), apiStatusError(err)
	}

	source, err := decodeSource(response.GetSource())

	return mo.TupleToOption(source, err == nil), err
}

func (api *APIClient) SaveCapture(ctx context.Context, input CaptureInput, body CaptureBody) (SourceReference, error) {
	ctx, cancel := context.WithTimeout(ctx, api.timeout)
	defer cancel()

	streamStatus, found := streamStatuses()[body.StreamsStatus]
	if !found {
		return SourceReference{}, terminal("Invalid retained stream state", invalidSource)
	}

	response, err := api.client.SaveCapture(ctx, &movev1.SaveCaptureRequest{
		Identity: captureIdentity(input), ActivityBody: body.ActivityBody,
		StreamsBody: lo.FromPtr(body.StreamsBody), StreamsStatus: streamStatus,
	})
	if err != nil {
		return SourceReference{}, apiStatusError(err)
	}

	return decodeSource(response.GetSource())
}

func captureIdentity(input CaptureInput) *movev1.CaptureIdentity {
	return &movev1.CaptureIdentity{
		OwnerId: input.OwnerID.String(), ConnectionId: input.ConnectionID.String(),
		CommandId: input.CommandID.String(), ActivityId: input.ActivityID,
	}
}

func streamStatuses() map[CaptureBodyStreamsStatus]movev1.StreamsStatus {
	return map[CaptureBodyStreamsStatus]movev1.StreamsStatus{
		Available:   movev1.StreamsStatus_STREAMS_STATUS_AVAILABLE,
		Unavailable: movev1.StreamsStatus_STREAMS_STATUS_UNAVAILABLE,
		Manual:      movev1.StreamsStatus_STREAMS_STATUS_MANUAL,
	}
}
