package stravasync

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"

	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"google.golang.org/protobuf/proto"
)

// SavedMessage reconstructs immutable intake; workflow inputs contain only its receipt identity.
func SavedMessage(receipt Receipt, app string) (Message, error) {
	digest := sha256.Sum256(receipt.Payload)
	if hex.EncodeToString(digest[:]) != receipt.Hash {
		return Message{}, ErrInvalid
	}

	name, data, found := bytes.Cut(receipt.Payload, []byte{0})
	if !found {
		return Message{}, ErrInvalid
	}

	var content proto.Message

	var metadata *gatewayv1.DeliveryPayload

	switch string(name) {
	case "strava.gateway.v1.ActivityChange":
		value := new(gatewayv1.ActivityChange)
		if err := proto.Unmarshal(data, value); err != nil {
			return Message{}, err
		}

		content = value

		var err error

		metadata, err = normalizeActivity(value)
		if err != nil {
			return Message{}, err
		}
	case "strava.gateway.v1.ActivityDeletion":
		value := new(gatewayv1.ActivityDeletion)
		if err := proto.Unmarshal(data, value); err != nil {
			return Message{}, err
		}

		content = value
		metadata = normalizedMessage(value.GetContext())
		metadata.Operation = gatewayv1.EventOperation_EVENT_OPERATION_DELETE_ACTIVITY
		metadata.Event.ObjectType = gatewayv1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ACTIVITY
		metadata.Event.ObjectId = value.GetActivityId()
		metadata.Event.AspectType = gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_DELETE
	case "strava.gateway.v1.Disconnection":
		value := new(gatewayv1.Disconnection)
		if err := proto.Unmarshal(data, value); err != nil {
			return Message{}, err
		}

		content = value
		metadata = normalizedMessage(value.GetContext())
		metadata.Operation = gatewayv1.EventOperation_EVENT_OPERATION_DEAUTHORIZE
		metadata.Event.ObjectType = gatewayv1.ProviderObjectType_PROVIDER_OBJECT_TYPE_ATHLETE
		metadata.Event.ObjectId = value.GetAthleteId()
		metadata.Event.AspectType = gatewayv1.ProviderAspectType_PROVIDER_ASPECT_TYPE_UPDATE
		metadata.Event.AuthorizationRevoked = true
	default:
		return Message{}, ErrInvalid
	}

	message, err := parseActivityMessage(content, metadata, app)
	if err != nil {
		return Message{}, err
	}

	if message.UserID != receipt.UserID || message.ID != receipt.MessageID {
		return Message{}, ErrForbidden
	}

	return message, nil
}
