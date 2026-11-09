package models

import (
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

type SegmentProgressRequest struct {
	ID     uuid.UUID `path:"id"`
	Range  string    `query:"range" default:"all" enum:"all,year,six_months,month,week,day"`
	Date   string    `query:"date"  format:"date"`
	Page   int       `query:"page"  default:"1"   minimum:"1"                               maximum:"10000"`
	window segment.ProgressWindow
}

func (request SegmentProgressRequest) Prepare() (SegmentProgressRequest, error) {
	if request.Page == 0 {
		request.Page = 1
	}

	if request.Page < 1 || request.Page > 10000 {
		return request, segment.ErrInvalid
	}

	window, err := segment.NewProgressWindow(request.Range, request.Date, time.Now())
	if err != nil {
		return request, err
	}

	request.Range, request.Date, request.window = window.Range, window.Date, window

	return request, nil
}

func (request SegmentProgressRequest) Window() segment.ProgressWindow { return request.window }

type SegmentProgressPoint struct {
	DailyBestPercentile        *float64  `json:"daily_best_percentile"        minimum:"0"                                                                                maximum:"100" doc:"Saved personal percentile of the fastest effort on this UTC day."`
	Percentile                 *float64  `json:"percentile"                   minimum:"0"                                                                                maximum:"100" doc:"Personal performance percentile across all timed efforts on this segment; faster is higher and equal times share a percentile."`
	DailyBestSeconds           *float64  `json:"daily_best_seconds"           doc:"Saved fastest duration for this effort's UTC day, used by the daily-best background."`
	Period                     string    `json:"period"`
	EffortID                   uuid.UUID `json:"effort_id"`
	ActivityID                 uuid.UUID `json:"activity_id"`
	Title                      string    `json:"title"`
	StartedAt                  time.Time `json:"started_at"`
	DurationSeconds            float64   `json:"duration_seconds"`
	ImprovementPreviousSeconds *float64  `json:"improvement_previous_seconds"`
	ImprovementFirstSeconds    *float64  `json:"improvement_first_seconds"`
}

type SegmentProgressPage struct {
	ContextCalculatedAt *time.Time             `json:"context_calculated_at"`
	Points              []SegmentProgressPoint `json:"points"                nullable:"false"`
	Range               string                 `json:"range"`
	Grain               string                 `json:"grain"`
	Date                string                 `json:"date"`
	From                string                 `json:"from"`
	Through             string                 `json:"through"`
	PreviousDate        string                 `json:"previous_date"`
	NextDate            string                 `json:"next_date"`
	Total               int                    `json:"total"`
	Page                int                    `json:"page"`
	PerPage             int                    `json:"per_page"`
	CalculatedAt        *time.Time             `json:"calculated_at"`
}

type SegmentProgressResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         SegmentProgressPage
}
