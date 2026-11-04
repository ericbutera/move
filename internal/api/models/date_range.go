package models

import (
	"time"

	"github.com/ericbutera/move/internal/segment"
)

// ValidateDateRange accepts optional RFC3339 instants with an exclusive upper bound.
func ValidateDateRange(from, to string) error {
	var start, end time.Time

	var err error
	if from != "" {
		start, err = time.Parse(time.RFC3339, from)
		if err != nil {
			return segment.ErrInvalid
		}
	}

	if to != "" {
		end, err = time.Parse(time.RFC3339, to)
		if err != nil {
			return segment.ErrInvalid
		}
	}

	if from != "" && to != "" && !start.Before(end) {
		return segment.ErrInvalid
	}

	return nil
}
