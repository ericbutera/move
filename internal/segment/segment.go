// Package segment owns uploaded segment definitions, independently of activity matching.
package segment

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

const MaxFileBytes = 5 * 1024 * 1024

var (
	ErrImmutable          = errors.New("uploaded segments cannot be changed or deleted; only the uploader may rename the title")
	ErrInvalid            = errors.New("provide one continuous GPX or TCX route with at least two distinct coordinates")
	ErrNotFound           = errors.New("segment not found")
	ErrInvalidEdit        = errors.New("provide a valid segment title")
	ErrInvalidReference   = errors.New("invalid segment reference")
	ErrMutationInProgress = errors.New("a segment change is already in progress; retry when it finishes")
)

// SavedSegment is the compact management view. Source objects and route points stay out of list responses.
type SavedSegment struct {
	CanManage        *bool            `json:"can_manage,omitempty"`
	SourceSHA256     string           `json:"-"`
	ProcessingStatus ProcessingStatus `json:"processing_status"    enum:"pending,ready,failed,cancelled"`

	Statistics          *Statistics `json:"statistics,omitempty"`
	ID                  uuid.UUID   `json:"id"`
	Title               string      `json:"title"`
	Mode                string      `json:"mode"                            enum:"xc,dh"`
	Starred             bool        `json:"starred"`
	OriginalFilename    string      `json:"original_filename"`
	Format              string      `json:"format"                          enum:"gpx,tcx"`
	DistanceMeters      float64     `json:"distance_meters"`
	ElevationChangeM    *float64    `json:"elevation_change_m,omitempty"`
	AverageGradePercent *float64    `json:"average_grade_percent,omitempty"`
	CreatedAt           time.Time   `json:"created_at"`
}

// Point preserves ordered route geometry for future matching without creating efforts.
type Point struct {
	DistanceMeters float64  `json:"distance_meters"`
	Latitude       float64  `json:"latitude"`
	Longitude      float64  `json:"longitude"`
	Elevation      *float64 `json:"elevation_m"`
}

// Definition retains the selected source identity and geometry separately from editable metadata.
type Definition struct {
	SavedSegment

	Builder   *BuilderSource
	SourceURI string
	SHA256    string
	Points    []Point
}
