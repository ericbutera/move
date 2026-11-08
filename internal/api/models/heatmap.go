package models

import (
	"slices"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/heatmap"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

// HeatmapRequest uses inclusive/exclusive UTC instants and canonical sport filters.
type HeatmapRequest struct {
	Sport string `query:"sport" maxLength:"64"`
	From  string `query:"from"  format:"date-time" maxLength:"35"`
	To    string `query:"to"    format:"date-time" maxLength:"35"`
}

func (request HeatmapRequest) Validate() error {
	if request.Sport != "" {
		if !slices.Contains(activity.Sports(), activity.Sport(request.Sport)) {
			return activity.ErrInvalidSport
		}
	}

	return ValidateDateRange(request.From, request.To)
}

type HeatmapTileRequest struct {
	HeatmapRequest

	Palette heatmap.Palette `query:"palette" enum:"blue,red-heat" default:"blue" doc:"Route colors: blue or a dark-red-to-near-white density gradient."`

	Emphasis int `query:"emphasis" default:"100" minimum:"-100" maximum:"100" doc:"Less ridden (-100), equal (0), frequent (100)."`

	Z int `path:"z" minimum:"0" maximum:"20"`
	X int `path:"x" minimum:"0" maximum:"1048575"`
	Y int `path:"y" minimum:"0" maximum:"1048575"`
}

func (request HeatmapTileRequest) Validate() error {
	if !request.Palette.Valid() {
		return segment.ErrInvalid
	}

	if request.Emphasis < -100 || request.Emphasis > 100 || request.Z < 0 || request.Z > 20 || request.X < 0 || request.Y < 0 ||
		request.X >= 1<<request.Z || request.Y >= 1<<request.Z {
		return segment.ErrInvalid
	}

	return request.HeatmapRequest.Validate()
}

type HeatmapMetadata struct {
	Locations       []heatmap.Location `json:"locations,omitempty"`
	OverviewLimited bool               `json:"overview_limited,omitempty"`
	Count           int                `json:"count"`
	Pending         int                `json:"pending"`
	West            *float64           `json:"west"`
	South           *float64           `json:"south"`
	East            *float64           `json:"east"`
	North           *float64           `json:"north"`
}

type HeatmapResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         HeatmapMetadata
}

// ImageResponse writes PNG bytes directly; JSON/base64 is never the browser image contract.
type ImageResponse struct {
	CacheControl string `header:"Cache-Control"`
	ContentType  string `header:"Content-Type"`
	Body         []byte
}

type ActivityImageRequest struct {
	ID    uuid.UUID `path:"id"`
	Theme string    `query:"theme" enum:"light,dark" default:"light"`
}
