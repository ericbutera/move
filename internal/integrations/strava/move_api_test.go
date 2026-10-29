package strava_test

import (
	"context"
	"testing"
	"time"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/test/fixtures"
	movev1 "github.com/ericbutera/move/sdk/move/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeRPC struct {
	credentials       *movev1.ConnectionCredentials
	source            *movev1.SourceReference
	connectionRequest *movev1.GetCredentialsRequest
	captureRequest    *movev1.SaveCaptureRequest
	failure           error
}

func (rpc *fakeRPC) GetCredentials(_ context.Context, request *movev1.GetCredentialsRequest, _ ...grpc.CallOption) (*movev1.GetCredentialsResponse, error) {
	rpc.connectionRequest = request

	return &movev1.GetCredentialsResponse{Credentials: rpc.credentials}, rpc.failure
}

func (rpc *fakeRPC) GetCapture(_ context.Context, _ *movev1.GetCaptureRequest, _ ...grpc.CallOption) (*movev1.GetCaptureResponse, error) {
	return &movev1.GetCaptureResponse{Source: rpc.source}, rpc.failure
}

func (rpc *fakeRPC) SaveCapture(_ context.Context, request *movev1.SaveCaptureRequest, _ ...grpc.CallOption) (*movev1.SaveCaptureResponse, error) {
	rpc.captureRequest = request

	return &movev1.SaveCaptureResponse{Source: rpc.source}, rpc.failure
}

type rpcScenario struct {
	client      *integration.APIClient
	rpc         *fakeRPC
	input       integration.CaptureInput
	credentials integration.Credentials
	source      integration.SourceReference
}

func newRPCScenario() rpcScenario {
	factory := fixtures.New(fixtures.DefaultSeed)
	input := factory.StravaCapture()
	credentials := factory.StravaCredentials(input.Scope)
	source := factory.StravaSource(input)
	rpc := &fakeRPC{credentials: fixtures.RPCCredentials(credentials), source: fixtures.RPCSource(source)}

	return rpcScenario{client: integration.NewAPIClient(rpc, time.Second), rpc: rpc, input: input, credentials: credentials, source: source}
}

func TestRPCConnectionIncludesOwnerScope(t *testing.T) {
	setup := newRPCScenario()
	actual, err := setup.client.Connection(t.Context(), setup.input.Scope)
	require.NoError(t, err)
	assert.Equal(t, setup.credentials, actual)
	assert.Equal(t, setup.input.OwnerID.String(), setup.rpc.connectionRequest.GetOwnerId())
	assert.Equal(t, setup.input.ConnectionID.String(), setup.rpc.connectionRequest.GetConnectionId())
}

func TestRPCCapturePreservesOriginalBytes(t *testing.T) {
	setup := newRPCScenario()
	body := integration.CaptureBody{
		ActivityBody: fixtures.StravaBody(fixtures.StravaActivity),
		StreamsBody:  new(fixtures.StravaBody(fixtures.StravaStreams)), StreamsStatus: integration.Available,
	}
	actual, err := setup.client.SaveCapture(t.Context(), setup.input, body)
	require.NoError(t, err)
	assert.Equal(t, setup.source, actual)
	assert.Equal(t, body.ActivityBody, setup.rpc.captureRequest.GetActivityBody())
	assert.Equal(t, *body.StreamsBody, setup.rpc.captureRequest.GetStreamsBody())
	assert.Equal(t, setup.input.CommandID.String(), setup.rpc.captureRequest.GetIdentity().GetCommandId())
	assert.Equal(t, movev1.StreamsStatus_STREAMS_STATUS_AVAILABLE, setup.rpc.captureRequest.GetStreamsStatus())
}

func TestRPCCaptureMissIsExplicit(t *testing.T) {
	setup := newRPCScenario()
	setup.rpc.failure = status.Error(codes.NotFound, "not retained")
	actual, err := setup.client.FindCapture(t.Context(), setup.input)
	require.NoError(t, err)
	assert.True(t, actual.IsAbsent())
}

func TestRPCCaptureReturnsRetainedSource(t *testing.T) {
	setup := newRPCScenario()
	actual, err := setup.client.FindCapture(t.Context(), setup.input)
	require.NoError(t, err)
	assert.Equal(t, setup.source, actual.MustGet())
}

func TestRPCFailureKeepsCredentialsOutOfWorkflowErrors(t *testing.T) {
	setup := newRPCScenario()
	setup.rpc.failure = status.Error(codes.PermissionDenied, fixtures.StravaAccessToken)
	_, err := setup.client.Connection(t.Context(), setup.input.Scope)

	var failure *temporal.ApplicationError
	require.ErrorAs(t, err, &failure)
	assert.True(t, failure.NonRetryable())
	assert.NotContains(t, err.Error(), fixtures.StravaAccessToken)
}
