package models

import (
	"errors"
	"time"

	"github.com/ericbutera/move/internal/fitness"
)

var ErrFitnessRange = errors.New("choose a valid fitness date range of at most ten years")

type FitnessRequest struct {
	StartDate string `query:"start_date" example:"2026-01-01"`
	EndDate   string `query:"end_date"   example:"2026-11-03"`
}

func (request FitnessRequest) Bounds(now time.Time) (time.Time, time.Time, error) {
	end := fitness.UTCDate(now)

	var err error
	if request.EndDate != "" {
		end, err = time.Parse(time.DateOnly, request.EndDate)
	}

	if err != nil || end.After(fitness.UTCDate(now)) {
		return time.Time{}, time.Time{}, ErrFitnessRange
	}

	start := end.AddDate(0, -6, 0)
	if request.StartDate != "" {
		start, err = time.Parse(time.DateOnly, request.StartDate)
	}

	if err != nil || start.After(end) || start.Before(end.AddDate(-10, 0, 0)) {
		return time.Time{}, time.Time{}, ErrFitnessRange
	}

	return start, end, nil
}

type FitnessHistory struct {
	Points            []fitness.Day `json:"points"               nullable:"false"`
	LastError         *string       `json:"last_error,omitempty"`
	Pending           bool          `json:"pending"`
	ThroughDay        *string       `json:"through_day"`
	FitnessWindowDays int           `json:"fitness_window_days"`
	FatigueWindowDays int           `json:"fatigue_window_days"`
}

type FitnessResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         FitnessHistory
}

type AcceptedResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         struct {
		Accepted bool `json:"accepted"`
	}
}
