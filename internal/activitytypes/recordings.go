package activitytypes

import (
	"github.com/ericbutera/move/internal/recording/tcx"
	"github.com/muktihari/fit/profile/typedef"
)

// FromFIT uses the pinned FIT SDK vocabulary, not observed Connect archive types.
// Specific cycling subsports require the cycling parent; unsupported pairs stay unknown.
func FromFIT(sport typedef.Sport, subSport typedef.SubSport) Type {
	if sport == typedef.SportCycling {
		return cyclingType(subSport)
	}

	if subSport != typedef.SubSportGeneric {
		return Unknown
	}

	switch sport {
	case typedef.SportRunning:
		return Run
	case typedef.SportWalking:
		return Walk
	case typedef.SportHiking:
		return Hike
	case typedef.SportSwimming:
		return Swim
	case typedef.SportEBiking:
		return EBike
	case typedef.SportMultisport:
		return Multisport
	case typedef.SportTraining, typedef.SportFitnessEquipment:
		return Workout
	default:
		return Unknown
	}
}

func cyclingType(subSport typedef.SubSport) Type {
	switch subSport {
	case typedef.SubSportGeneric:
		return Bike
	case typedef.SubSportMountain:
		return MountainBike
	case typedef.SubSportRoad:
		return RoadBike
	case typedef.SubSportIndoorCycling:
		return IndoorBike
	default:
		return Unknown
	}
}

// FromTCX accepts only the schema's Sport_t tokens. GPX has no standardized sport enum.
func FromTCX(sport tcx.Sport) Type {
	switch sport {
	case tcx.Running:
		return Run
	case tcx.Biking:
		return Bike
	default:
		return Unknown
	}
}
