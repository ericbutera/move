package activities

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"

	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

// DecodeDelivery restores the saved activity delivery without trusting workflow-supplied files.
func DecodeDelivery(receipt Receipt, userID uuid.UUID, appID string) (Delivery, error) {
	digest := sha256.Sum256(receipt.Bytes)
	if receipt.UserID != userID || hex.EncodeToString(digest[:]) != receipt.Hash {
		return Delivery{}, ErrForbidden
	}

	name, data, found := bytes.Cut(receipt.Bytes, []byte{0})

	activity := new(stravav1.ActivityChange)
	if !found || string(name) != string(activity.ProtoReflect().Descriptor().FullName()) {
		return Delivery{}, ErrInvalid
	}

	if err := proto.Unmarshal(data, activity); err != nil {
		return Delivery{}, ErrInvalid
	}

	incoming, err := NewDelivery(activity, appID)
	if err != nil {
		return Delivery{}, err
	}

	if incoming.ID != receipt.DeliveryID || incoming.UserID != userID || incoming.Hash != receipt.Hash {
		return Delivery{}, ErrForbidden
	}

	return incoming, nil
}
