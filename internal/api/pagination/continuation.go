package pagination

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
)

type continuation struct {
	Token []byte   `json:"token"`
	Scope [32]byte `json:"scope"`
	Page  int      `json:"page"`
}

// DecodeContinuation binds a bounded provider token to its filters, page size and page.
func DecodeContinuation(encoded, scope string, page int) ([]byte, error) {
	if encoded == "" && page == 1 {
		return nil, nil
	}

	if len(encoded) > 32768 || encoded == "" || page <= 1 {
		return nil, ErrInvalidCursor
	}

	data, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, ErrInvalidCursor
	}

	var value continuation
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, ErrInvalidCursor
	}

	if len(value.Token) == 0 || len(value.Token) > 16384 || value.Scope != sha256.Sum256([]byte(scope)) || value.Page != page {
		return nil, ErrInvalidCursor
	}

	return value.Token, nil
}

func EncodeContinuation(token []byte, scope string, page int) (string, error) {
	if len(token) == 0 {
		return "", nil
	}

	if len(token) > 16384 {
		return "", ErrInvalidCursor
	}

	return EncodeCursor(continuation{Token: token, Scope: sha256.Sum256([]byte(scope)), Page: page})
}
