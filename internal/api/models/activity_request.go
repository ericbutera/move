package models

import (
	"slices"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// ActivityListRequest carries the same filters through handlers, services and storage.
type ActivityListRequest struct {
	ListParams

	Sport SportFilter `query:"sport"`
}

type ActivityDetailRequest struct {
	ID uuid.UUID `path:"id"`
}

func (request ActivityListRequest) Prepare() (ActivityListRequest, error) {
	prepared, err := request.ListParams.Prepare()
	if err != nil {
		return request, err
	}

	request.ListParams = prepared

	if request.Sport != "" && !slices.Contains(activity.Sports(), activity.Sport(request.Sport)) {
		return request, activity.ErrInvalidSport
	}

	return request, nil
}
