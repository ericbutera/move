package models

import (
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

var ErrUserReprocessID = errors.New("a nonzero user UUID is required")

type UserReprocessRequest struct {
	UserID uuid.UUID `path:"user_id" format:"uuid"`
}

func (request UserReprocessRequest) Prepare() (UserReprocessRequest, error) {
	if request.UserID == uuid.Nil {
		return request, ErrUserReprocessID
	}

	return request, nil
}

type UserReprocessStatus activity.UserReprocessStatus

type UserReprocessResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         UserReprocessStatus
}
