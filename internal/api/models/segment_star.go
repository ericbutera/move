package models

import "github.com/google/uuid"

type SegmentStarRequest struct {
	ID   uuid.UUID `path:"id"`
	Body struct {
		Starred bool `json:"starred"`
	}
}

type SegmentStar struct {
	ID      uuid.UUID `json:"id"`
	Starred bool      `json:"starred"`
}

type SegmentStarResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         SegmentStar
}
