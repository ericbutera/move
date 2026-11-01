// Package activitytype owns the supported Strava sport constants.
package activitytype

import sdk "github.com/ericbutera/move/sdk/strava"

type (
	SportType    = sdk.SportType
	ActivityType = sdk.ActivityType
)

const (
	Ride              = sdk.SportTypeRide
	MountainBikeRide  = sdk.SportTypeMountainBikeRide
	GravelRide        = sdk.SportTypeGravelRide
	VirtualRide       = sdk.SportTypeVirtualRide
	EBikeRide         = sdk.SportTypeEBikeRide
	EMountainBikeRide = sdk.SportTypeEMountainBikeRide
	Run               = sdk.SportTypeRun
	TrailRun          = sdk.SportTypeTrailRun
	VirtualRun        = sdk.SportTypeVirtualRun
	Walk              = sdk.SportTypeWalk
	Hike              = sdk.SportTypeHike
	Swim              = sdk.SportTypeSwim
	Workout           = sdk.SportTypeWorkout
)

func Supported() []SportType {
	return []SportType{
		Ride, MountainBikeRide, GravelRide, VirtualRide, EBikeRide, EMountainBikeRide,
		Run, TrailRun, VirtualRun, Walk, Hike, Swim, Workout,
	}
}
