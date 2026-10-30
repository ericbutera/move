package pagination

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
)

const DefaultCursorSize = 50

var ErrInvalidCursor = errors.New("invalid cursor")

type CursorKey interface {
	Valid() bool
}

type CursorParams[K CursorKey] struct {
	After   *K
	PerPage int
}

// Limit includes a lookahead row to distinguish a full final page from a continuation.
func (params CursorParams[K]) Limit() int { return pageSize(params.PerPage, DefaultCursorSize) + 1 }

type CursorPage[T any] struct {
	Items      []T    `json:"items"       doc:"Page items in endpoint order."            maxItems:"100"`
	NextCursor string `json:"next_cursor" doc:"Next cursor, or empty on the final page." example:""`
}

type CursorQuery[T any, K CursorKey] struct {
	Fetch func(context.Context, CursorParams[K]) ([]T, error)
	Key   func(T) K
}

func EncodeCursor[K CursorKey](key K) (string, error) {
	data, err := json.Marshal(key)

	return base64.RawURLEncoding.EncodeToString(data), err
}

func DecodeCursor[K CursorKey](token string) (*K, error) {
	var key K

	data, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || json.Unmarshal(data, &key) != nil || !key.Valid() {
		return nil, ErrInvalidCursor
	}

	return &key, nil
}

func FetchCursorPage[T any, K CursorKey](
	ctx context.Context, params CursorParams[K], query CursorQuery[T, K],
) (CursorPage[T], error) {
	params.PerPage = pageSize(params.PerPage, DefaultCursorSize)

	items, err := query.Fetch(ctx, params)
	if err != nil {
		return CursorPage[T]{}, err
	}

	page := CursorPage[T]{Items: items}
	if len(items) <= params.PerPage {
		return page, nil
	}

	page.Items = items[:params.PerPage]
	page.NextCursor, err = EncodeCursor(query.Key(page.Items[len(page.Items)-1]))

	return page, err
}

func MapCursor[T, U any](page CursorPage[T], mapper func(T) U) CursorPage[U] {
	items := make([]U, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, mapper(item))
	}

	return CursorPage[U]{Items: items, NextCursor: page.NextCursor}
}
