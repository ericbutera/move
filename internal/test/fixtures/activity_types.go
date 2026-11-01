package fixtures

import (
	"github.com/ericbutera/move/internal/activitytypes"
	garmin "github.com/ericbutera/move/internal/integrations/garmin/activitytype"
	strava "github.com/ericbutera/move/internal/integrations/strava/activitytype"
)

type ActivityMapping struct {
	Move   activitytypes.Type
	Strava strava.SportType
	Garmin garmin.Type
}

func ActivityMappings() []ActivityMapping {
	return []ActivityMapping{
		{Move: activitytypes.Bike, Strava: strava.Ride, Garmin: garmin.Cycling},
		{Move: activitytypes.MountainBike, Strava: strava.MountainBikeRide, Garmin: garmin.MountainBiking},
		{Move: activitytypes.Hike, Strava: strava.Hike, Garmin: garmin.Hiking},
		{Move: activitytypes.Run, Strava: strava.Run, Garmin: garmin.Running},
	}
}

const (
	UnknownStravaSport    strava.SportType = "FutureSport"
	UnknownGarminActivity garmin.Type      = "future_sport"
)
