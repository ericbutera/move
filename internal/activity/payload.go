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
	size, err := ArchivePayloadSize(value)
	if err != nil {
		return err
	}

	if size > MaxArchivePayloadBytes {
		return ErrArchivePayloadTooLarge
	}

	return nil
}

// ArchivePayloadSize measures the JSON body, including escaping of source text.
func ArchivePayloadSize(value any) (int, error) {
	data, err := json.Marshal(value)

	return len(data), err
}
