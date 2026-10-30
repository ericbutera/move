package fixtures

import (
	"crypto/sha256"
	"encoding/hex"

	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (factory *Factory) GatewaySources() *gatewayv1.SourceBundle {
	hash := sha256.Sum256([]byte("synthetic retained source"))

	bundle := &gatewayv1.SourceBundle{
		CaptureId: factory.faker.UUID(), State: gatewayv1.CaptureState_CAPTURE_STATE_READY,
	}
	for _, kind := range []gatewayv1.SourceKind{
		gatewayv1.SourceKind_SOURCE_KIND_ACTIVITY_JSON, gatewayv1.SourceKind_SOURCE_KIND_STREAMS_JSON,
		gatewayv1.SourceKind_SOURCE_KIND_ACTIVITY_FILE,
	} {
		bundle.Sources = append(bundle.Sources, &gatewayv1.RetainedSource{
			SourceId: factory.faker.UUID(), Kind: kind, MediaType: "application/octet-stream",
			ByteLength: 25, Sha256: hex.EncodeToString(hash[:]), CapturedAt: timestamppb.New(StravaTime()),
		})
	}

	return bundle
}

func (factory *Factory) GatewaySourcesForState(state gatewayv1.CaptureState) *gatewayv1.SourceBundle {
	bundle := factory.GatewaySources()

	bundle.State = state
	switch state {
	case gatewayv1.CaptureState_CAPTURE_STATE_READY:
		bundle.Sources = bundle.GetSources()[:2]
	case gatewayv1.CaptureState_CAPTURE_STATE_NO_STREAMS:
		bundle.Sources = bundle.GetSources()[:1]
	default:
		bundle.Sources = nil
	}

	return bundle
}
