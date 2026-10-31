package fixtures

import (
	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/activitytypes/tcx"
	"github.com/muktihari/fit/profile/typedef"
)

type FITMapping struct {
	Name     string
	Sport    typedef.Sport
	SubSport typedef.SubSport
	Expected activitytypes.Type
}

// FITMappings are SDK-contract examples, not observations from private activities.
func FITMappings() []FITMapping {
	return []FITMapping{
		{
			Name: "cycling mountain", Sport: typedef.SportCycling,
			SubSport: typedef.SubSportMountain, Expected: activitytypes.MountainBike,
		},
		{
			Name: "cycling road", Sport: typedef.SportCycling,
			SubSport: typedef.SubSportRoad, Expected: activitytypes.RoadBike,
		},
		{
			Name: "cycling indoor", Sport: typedef.SportCycling,
			SubSport: typedef.SubSportIndoorCycling, Expected: activitytypes.IndoorBike,
		},
		{
			Name: "cycling generic", Sport: typedef.SportCycling,
			SubSport: typedef.SubSportGeneric, Expected: activitytypes.Bike,
		},
		{
			Name: "running", Sport: typedef.SportRunning,
			SubSport: typedef.SubSportGeneric, Expected: activitytypes.Run,
		},
		{
			Name: "walking", Sport: typedef.SportWalking,
			SubSport: typedef.SubSportGeneric, Expected: activitytypes.Walk,
		},
		{
			Name: "hiking", Sport: typedef.SportHiking,
			SubSport: typedef.SubSportGeneric, Expected: activitytypes.Hike,
		},
		{
			Name: "swimming", Sport: typedef.SportSwimming,
			SubSport: typedef.SubSportGeneric, Expected: activitytypes.Swim,
		},
		{
			Name: "electric cycling", Sport: typedef.SportEBiking,
			SubSport: typedef.SubSportGeneric, Expected: activitytypes.EBike,
		},
		{
			Name: "multisport", Sport: typedef.SportMultisport,
			SubSport: typedef.SubSportGeneric, Expected: activitytypes.Multisport,
		},
		{
			Name: "training", Sport: typedef.SportTraining,
			SubSport: typedef.SubSportGeneric, Expected: activitytypes.Workout,
		},
		{
			Name: "fitness equipment", Sport: typedef.SportFitnessEquipment,
			SubSport: typedef.SubSportGeneric, Expected: activitytypes.Workout,
		},
		{
			Name: "generic unknown", Sport: typedef.SportGeneric,
			SubSport: typedef.SubSportGeneric, Expected: activitytypes.Unknown,
		},
		{
			Name: "cycling subtype with wrong parent", Sport: typedef.SportRunning,
			SubSport: typedef.SubSportRoad, Expected: activitytypes.Unknown,
		},
		{
			Name: "unmapped specific subtype", Sport: typedef.SportCycling,
			SubSport: typedef.SubSportTrack, Expected: activitytypes.Unknown,
		},
	}
}

type TCXMapping struct {
	Sport    tcx.Sport
	Expected activitytypes.Type
}

func TCXMappings() []TCXMapping {
	return []TCXMapping{
		{Sport: tcx.Running, Expected: activitytypes.Run},
		{Sport: tcx.Biking, Expected: activitytypes.Bike},
		{Sport: tcx.Other, Expected: activitytypes.Unknown},
		{Sport: tcx.Sport("cycling"), Expected: activitytypes.Unknown},
	}
}
