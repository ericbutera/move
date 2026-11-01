package files

import (
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/activitytypes"
	sdk "github.com/ericbutera/move/sdk/strava"
	"github.com/samber/lo"
)

// ParseActivityFile converts Strava JSON into a ParsedActivity and reports its starting coordinate.
func ParseActivityFile(reader io.Reader, point func(float64, float64)) (activities.ParsedActivity, error) {
	var activity sdk.DetailedActivity

	decoder := json.NewDecoder(reader)
	if err := decoder.Decode(&activity); err != nil {
		return activities.ParsedActivity{}, err
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return activities.ParsedActivity{}, activities.ErrInvalidActivityFile
	}

	if err := validateStravaActivity(activity); err != nil {
		return activities.ParsedActivity{}, err
	}

	sport, activityType := lo.FromPtr(activity.SportType), lo.FromPtr(activity.Type)

	raw := string(sport)
	if raw == "" {
		raw = string(activityType)
	}

	parsedActivity := activities.ParsedActivity{
		Title: lo.FromPtr(activity.Name), Start: *activity.StartDate,
		End:     activity.StartDate.Add(time.Duration(*activity.ElapsedTime) * time.Second),
		Type:    activitytypes.NewRegistry().FromStrava(sport, activityType),
		RawType: raw, Timezone: lo.FromPtr(activity.Timezone),
	}
	if activity.StartLatlng != nil && len(*activity.StartLatlng) == 2 {
		coordinate := *activity.StartLatlng
		point(float64(coordinate[0]), float64(coordinate[1]))
	}

	return parsedActivity, nil
}

// validateStravaActivity requires an identity and timing that fits Go's elapsed duration.
func validateStravaActivity(activity sdk.DetailedActivity) error {
	if activity.Id == nil || *activity.Id <= 0 {
		return activities.ErrInvalidActivityFile
	}

	if activity.StartDate == nil || activity.StartDate.IsZero() || activity.ElapsedTime == nil {
		return activities.ErrInvalidActivityFile
	}

	const maxElapsedSeconds = int64((1<<63 - 1) / time.Second)

	elapsed := int64(*activity.ElapsedTime)
	if elapsed < 0 || elapsed > maxElapsedSeconds {
		return activities.ErrInvalidActivityFile
	}

	return nil
}
