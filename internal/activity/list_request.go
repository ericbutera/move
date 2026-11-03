package activity

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidSport = errors.New("invalid activity sport")

// ListCursor identifies an indexed position within one sport selection.
type ListCursor struct {
	StartedAt *time.Time `json:"started_at"`
	ID        uuid.UUID  `json:"id"`
	Sport     Sport      `json:"sport,omitempty"`
}

// ListRequest is a validated activity selection; storage only translates it to predicates.
type ListRequest struct {
	limit int
	sport Sport
	after *ListCursor
}

func (request PageRequest) Prepare() (ListRequest, error) {
	result := ListRequest{limit: request.Limit, sport: request.Sport}
	if result.limit < 1 || result.limit > 100 {
		result.limit = 10
	}

	if request.Sport != "" && !slices.Contains(Sports(), request.Sport) {
		return result, ErrInvalidSport
	}

	if request.Cursor == "" {
		return result, nil
	}

	position, err := parseListCursor(request.Cursor)
	if err != nil {
		return result, err
	}

	if position.Sport != request.Sport {
		return result, ErrInvalidCursor
	}

	result.after = &position

	return result, nil
}

func parseListCursor(encoded string) (ListCursor, error) {
	if len(encoded) > 512 {
		return ListCursor{}, ErrInvalidCursor
	}

	data, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || len(data) > 256 {
		return ListCursor{}, ErrInvalidCursor
	}

	var position ListCursor
	if err := json.Unmarshal(data, &position); err != nil || position.ID == uuid.Nil {
		return ListCursor{}, ErrInvalidCursor
	}

	return position, nil
}

func (request ListRequest) FetchLimit() int    { return request.limit + 1 }
func (request ListRequest) Sport() Sport       { return request.sport }
func (request ListRequest) After() *ListCursor { return request.after }

// Page keeps only visible rows and encodes the next indexed position when another row exists.
func (request ListRequest) Page(rows []Saved) (Page, error) {
	result := Page{Activities: rows}
	if result.Activities == nil {
		result.Activities = []Saved{}
	}

	if len(rows) <= request.limit {
		return result, nil
	}

	last := rows[request.limit-1]

	position := ListCursor{ID: last.ID, Sport: request.sport}
	if last.StartedAt != nil {
		position.StartedAt = new(last.StartedAt.Truncate(time.Microsecond))
	}

	data, err := json.Marshal(position)
	if err != nil {
		return Page{}, err
	}

	next := base64.RawURLEncoding.EncodeToString(data)
	result.Activities, result.NextCursor = rows[:request.limit], &next

	return result, nil
}
