package stravasync

import (
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"google.golang.org/protobuf/proto"
)

func NormalizeMessage(metadata *gatewayv1.DeliveryContext) *gatewayv1.DeliveryPayload {
	return normalizedMessage(metadata)
}

func ParseActivityMessage(content proto.Message, metadata *gatewayv1.DeliveryPayload, app string) (Message, error) {
	return parseActivityMessage(content, metadata, app)
}
