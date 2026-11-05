package activity

import (
	"errors"
	"time"
)

var ErrHeartRateProfile = errors.New(
	"use an effective date and four increasing heart-rate ceilings between 40 and 240 bpm, or none to disable zones",
)

// WholeRecordingZones distinguishes the activity distribution from zero-based native sessions.
const WholeRecordingZones = -1

type HeartRateProfile struct {
	EffectiveAt time.Time
	Ceilings    []int
}

func ValidateZoneCeilings(ceilings []int) error {
	if len(ceilings) == 0 {
		return nil
	}

	if len(ceilings) != 4 {
		return ErrHeartRateProfile
	}

	previous := 39
	for _, ceiling := range ceilings {
		if ceiling <= previous || ceiling > 240 {
			return ErrHeartRateProfile
		}

		previous = ceiling
	}

	return nil
}

// HeartRateZone uses exclusive lower and inclusive upper bounds for continuous-valued sensors.
type HeartRateZone struct {
	Zone              int      `json:"zone"`
	Label             string   `json:"label"`
	LowerExclusiveBPM *float64 `json:"lower_exclusive_bpm"`
	UpperInclusiveBPM *float64 `json:"upper_inclusive_bpm"`
	DurationSeconds   float64  `json:"duration_seconds"`
	SharePercent      float64  `json:"share_percent"`
}
