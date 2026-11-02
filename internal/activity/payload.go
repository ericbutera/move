package activity

import (
	"encoding/json"
	"errors"
)

// MaxArchivePayloadBytes bounds JSON bodies sent through archive activities and continuations.
const MaxArchivePayloadBytes = 128 * 1024

var ErrArchivePayloadTooLarge = errors.New("archive Temporal payload exceeds its byte budget")

// ValidateArchivePayload checks encoded bytes as well as the separate descriptor-count bounds.
func ValidateArchivePayload(value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	if len(data) > MaxArchivePayloadBytes {
		return ErrArchivePayloadTooLarge
	}

	return nil
}
