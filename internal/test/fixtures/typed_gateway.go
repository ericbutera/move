package fixtures

import (
	"encoding/json"
	"strconv"
	"strings"

	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/samber/lo"
)

func GatewayContext(payload *gatewayv1.DeliveryPayload) *gatewayv1.DeliveryContext {
	return &gatewayv1.DeliveryContext{
		DeliveryId: payload.GetDeliveryId(), EventId: payload.GetEventId(), Binding: payload.GetBinding(),
		EventTime: payload.GetEvent().GetEventTime(), ReceivedAt: payload.GetReceivedAt(),
		FirstDeliveryAt: payload.GetFirstDeliveryAt(),
		SubscriptionId:  payload.GetEvent().GetSubscriptionId(), Authority: payload.GetAuthority(),
		ProviderEventJson: payload.GetEvent().GetProviderEventJson(),
	}
}

func GatewayActivity(payload *gatewayv1.DeliveryPayload) *gatewayv1.ActivityChange {
	var original struct {
		Updates struct {
			Title   *string         `json:"title"`
			Type    *string         `json:"type"`
			Private json.RawMessage `json:"private"`
		} `json:"updates"`
	}
	lo.Must0(json.Unmarshal(payload.GetEvent().GetProviderEventJson(), &original))

	activity := &gatewayv1.ActivityChange{
		Context: GatewayContext(payload), ActivityId: payload.GetEvent().GetObjectId(),
		Aspect: payload.GetEvent().GetAspectType(),
		Title:  original.Updates.Title, ActivityType: original.Updates.Type,
		Sources: &gatewayv1.ActivitySources{
			CaptureId: payload.GetSources().GetCaptureId(), State: payload.GetSources().GetState(),
		},
	}
	if len(original.Updates.Private) > 0 {
		activity.Private = new(lo.Must(strconv.ParseBool(strings.Trim(string(original.Updates.Private), "\""))))
	}

	for _, source := range payload.GetSources().GetSources() {
		switch source.GetKind() {
		case gatewayv1.SourceKind_SOURCE_KIND_ACTIVITY_JSON:
			activity.Sources.Activity = source
		case gatewayv1.SourceKind_SOURCE_KIND_STREAMS_JSON:
			activity.Sources.Streams = source
		case gatewayv1.SourceKind_SOURCE_KIND_ACTIVITY_FILE:
			activity.Sources.Recording = source
		default:
		}
	}

	return activity
}

func TypedGatewayReceipt(receipt *gatewayv1.DeliveryReceipt) *gatewayv1.ActivityDeliveryReceipt {
	return &gatewayv1.ActivityDeliveryReceipt{
		ReceiptId: receipt.GetReceiptId(), DeliveryId: receipt.GetDeliveryId(), EventId: receipt.GetEventId(),
		WorkflowId: receipt.GetWorkflowId(), Disposition: receipt.GetDisposition(), AcceptedAt: receipt.GetAcceptedAt(),
	}
}
