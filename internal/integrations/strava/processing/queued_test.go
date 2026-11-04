package processing_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/integrations/strava/processing"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

type queuedSource struct {
	gatewayv1.RetainedSourceServiceClient

	reference *gatewayv1.RetainedSource
	data      []byte
}

func (source *queuedSource) GetCapture(context.Context, *gatewayv1.GetCaptureRequest,
	...grpc.CallOption,
) (*gatewayv1.GetCaptureResponse, error) {
	return &gatewayv1.GetCaptureResponse{Capture: &gatewayv1.SourceBundle{
		State: gatewayv1.CaptureState_CAPTURE_STATE_NO_STREAMS, Sources: []*gatewayv1.RetainedSource{source.reference},
	}}, nil
}

func (source *queuedSource) ReadSource(context.Context, *gatewayv1.ReadSourceRequest,
	...grpc.CallOption,
) (*gatewayv1.ReadSourceResponse, error) {
	return &gatewayv1.ReadSourceResponse{
		Source: source.reference, Data: source.data,
		NextOffset: uint64(len(source.data)), Eof: true,
	}, nil
}

type retainedObject struct{}

func (retainedObject) WriteRawActivity(_ context.Context, owner uuid.UUID,
	_ string, _ string, _ []byte,
) (activity.Import, error) {
	return activity.Import{UserID: owner, RawActivity: "file:///original.json"}, nil
}

func TestRetainUsesQueuedCaptureWithoutLookingUpCurrentConnection(t *testing.T) {
	t.Parallel()

	data := []byte(`{"id":12}`)
	digest := sha256.Sum256(data)
	source := &queuedSource{data: data, reference: &gatewayv1.RetainedSource{
		SourceId: uuid.NewString(), Kind: gatewayv1.SourceKind_SOURCE_KIND_ACTIVITY_JSON,
		Sha256: hex.EncodeToString(digest[:]), ByteLength: uint64(len(data)),
	}}
	// There is deliberately no connection client or account repository available.
	steps := &processing.Activities{Sources: source, Objects: retainedObject{}}
	input := workflows.Capture{ActivityID: 12}
	input.UserID, input.LinkID = uuid.New(), uuid.New()
	result, err := steps.Retain(t.Context(), input)
	require.NoError(t, err)
	require.Equal(t, activity.FormatStrava, result.Source)
	require.Equal(t, "12", result.SourceID)
}
