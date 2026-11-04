package models

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/pagination"
)

type HeartRateProfile struct {
	EffectiveDate string `json:"effective_date" format:"date"`
	CeilingsBPM   []int  `json:"ceilings_bpm"   nullable:"false" maxItems:"4"`
}

type SaveHeartRateProfileRequest struct{ Body HeartRateProfile }

func (request SaveHeartRateProfileRequest) Prepare() (activity.HeartRateProfile, error) {
	date, err := time.Parse(time.DateOnly, request.Body.EffectiveDate)
	if err != nil {
		return activity.HeartRateProfile{}, activity.ErrHeartRateProfile
	}

	if err := activity.ValidateZoneCeilings(request.Body.CeilingsBPM); err != nil {
		return activity.HeartRateProfile{}, err
	}

	return activity.HeartRateProfile{EffectiveAt: date, Ceilings: request.Body.CeilingsBPM}, nil
}

type HeartRateProfilesRequest struct {
	Page  int `query:"page"  default:"1"  minimum:"1" maximum:"10000"`
	Limit int `query:"limit" default:"25" minimum:"1" maximum:"100"`
}

func (request HeartRateProfilesRequest) Prepare() (HeartRateProfilesRequest, error) {
	request.Limit = pagination.Limit(request.Limit, 25)
	if request.Page == 0 {
		request.Page = 1
	}

	if request.Page < 1 || request.Page > 10000 {
		return request, pagination.ErrInvalidCursor
	}

	return request, nil
}

type HeartRateProfiles struct {
	Items []HeartRateProfile `json:"items" nullable:"false"`
	Total int                `json:"total"`
}

type HeartRateProfilesResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         HeartRateProfiles
}

type HeartRateProfileResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         HeartRateProfile
}

type ActivityZoneSummary struct {
	EffectiveDate       *string `json:"effective_date"`
	CeilingsBPM         []int   `json:"ceilings_bpm"         nullable:"false"`
	ClassifiedSeconds   float64 `json:"classified_seconds"`
	UnclassifiedSeconds float64 `json:"unclassified_seconds"`
}
