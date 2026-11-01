// Package strava supplies synthetic provider activities, ActivityFiles and activity deliveries.
package strava

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/activitytypes"
	sdk "github.com/ericbutera/move/sdk/strava"
	"github.com/samber/lo"
)

const (
	ActivityID     int64 = 9007199254740993
	AthleteID      int64 = 7001
	SubscriptionID int64 = 41
	PrivateTitle         = "synthetic private activity title"
)

func Time() time.Time { return time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC) }

func Activity(withGPS bool) sdk.DetailedActivity {
	activity := sdk.DetailedActivity{
		Id: new(ActivityID), Name: new(PrivateTitle), StartDate: new(Time()),
		ElapsedTime: new(3600), SportType: lo.ToPtr(sdk.SportTypeMountainBikeRide), Timezone: new("America/Los_Angeles"),
	}
	if withGPS {
		activity.StartLatlng = new(sdk.LatLng{45.523, -122.676})
	}

	return activity
}

func ActivityBytes(withGPS bool) []byte { return lo.Must(json.Marshal(Activity(withGPS))) }

func LargeActivityBytes() []byte {
	activity := Activity(false)
	activity.Description = new(strings.Repeat("synthetic description ", 512))

	return lo.Must(json.Marshal(activity))
}

func ParsedActivity(withGPS bool) activities.ParsedActivity {
	parsedActivity := activities.ParsedActivity{
		Title: PrivateTitle, Start: Time(), End: Time().Add(time.Hour),
		Type: activitytypes.MountainBike, RawType: string(sdk.SportTypeMountainBikeRide), Timezone: "America/Los_Angeles",
	}
	if withGPS {
		parsedActivity.Location = "Portland, Oregon"
	}

	return parsedActivity
}
