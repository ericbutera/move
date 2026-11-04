// Package render validates map requests and serializes Chromium work.
package render

import (
	"errors"
	"math"

	"github.com/go-playground/validator/v10"
)

var ErrRequest = errors.New("invalid map request")

type Point struct {
	Latitude  float64 `json:"latitude"  validate:"gte=-90,lte=90"`
	Longitude float64 `json:"longitude" validate:"gte=-180,lte=180"`
}

type Part struct {
	Points []Point `json:"points" validate:"min=2,max=100000,dive"`
}

type Request struct {
	Theme   string  `json:"theme"            validate:"oneof=light dark"`
	Variant string  `json:"variant"          validate:"oneof=thumbnail full"`
	DPR     int     `json:"dpr"              validate:"oneof=1 2"`
	Points  []Point `json:"points,omitempty" validate:"omitempty,min=2,max=100000,dive"`
	Parts   []Part  `json:"parts,omitempty"  validate:"omitempty,min=1,max=100000,dive"`
}

func (r Request) Validate() error {
	if err := validator.New().Struct(r); err != nil {
		return ErrRequest
	}

	if (len(r.Points) == 0) == (len(r.Parts) == 0) {
		return ErrRequest
	}

	points := append([]Point(nil), r.Points...)
	for _, part := range r.Parts {
		if len(points)+len(part.Points) > 100000 {
			return ErrRequest
		}

		points = append(points, part.Points...)
	}

	if len(points) > 100000 {
		return ErrRequest
	}

	for _, point := range points {
		if !finite(point.Latitude) || !finite(point.Longitude) {
			return ErrRequest
		}
	}

	return nil
}

func finite(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }

func (r Request) Dimensions() (int, int) {
	if r.Variant == "thumbnail" {
		return 288, 192
	}

	return 1000, 300
}
