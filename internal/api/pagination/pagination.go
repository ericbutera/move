// Package pagination supplies shared HTTP page limits, cursor encoding and bounded result windows.
package pagination

import (
	"encoding/base64"
	"encoding/json"
	"errors"
)

var ErrInvalidCursor = errors.New("invalid pagination cursor")

// DecodeCursor validates a transient HTTP continuation token; it is never persisted.
func DecodeCursor(encoded string, destination any) error {
	if len(encoded) > 512 {
		return ErrInvalidCursor
	}

	data, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || len(data) > 256 {
		return ErrInvalidCursor
	}

	if err := json.Unmarshal(data, destination); err != nil {
		return ErrInvalidCursor
	}

	return nil
}

func EncodeCursor(position any) (string, error) {
	data, err := json.Marshal(position)
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(data), nil
}

func Limit(limit, fallback int) int {
	if limit < 1 || limit > 100 {
		return fallback
	}

	return limit
}

func Window[T any](rows []T, limit int) ([]T, *T) {
	if rows == nil {
		return []T{}, nil
	}

	if len(rows) <= limit {
		return rows, nil
	}

	return rows[:limit], &rows[limit-1]
}
