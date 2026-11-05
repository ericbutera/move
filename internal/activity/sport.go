package activity

import (
	"errors"
	"slices"
	"strings"
)

var ErrInvalidSport = errors.New("invalid activity sport")

// Sport is the normalized Move activity type saved on the activity record.
type Sport string

const (
	SportUnknown           Sport = "unknown"
	SportMultisport        Sport = "multisport"
	SportRide              Sport = "ride"
	SportMountainBike      Sport = "mountain_bike"
	SportRoadRide          Sport = "road_ride"
	SportGravelRide        Sport = "gravel_ride"
	SportIndoorTrainerRide Sport = "indoor_trainer_ride"
	SportVirtualRide       Sport = "virtual_ride"
	SportCyclocrossRide    Sport = "cyclocross_ride"
	SportBMXRide           Sport = "bmx_ride"
	SportTrackRide         Sport = "track_ride"
	SportHandcycle         Sport = "handcycle"
	SportRecumbentRide     Sport = "recumbent_ride"
	SportVelomobile        Sport = "velomobile"
	SportMixedSurfaceRide  Sport = "mixed_surface_ride"
	SportRun               Sport = "run"
	SportWalk              Sport = "walk"
	SportHike              Sport = "hike"
	SportSwim              Sport = "swim"
)

const (
	FormatFIT    = "fit"
	FormatGPX    = "gpx"
	FormatTCX    = "tcx"
	FormatStrava = "strava"
	KindActivity = "activity"
	KindRoute    = "route"
)

// SetType normalizes declared source fields once, during loading. Reads use the saved value.
func (recording *Recording) SetType(fields TypeFields) {
	name := fields.sportName()

	sport := mapSport(name)

	if sport == SportRide || slices.Contains([]string{"generic", "fitnessequipment", "training"}, sportToken(name)) {
		if subtype := mapSport(fields.Subsport); subtype != SportUnknown {
			sport = subtype
		}
	}

	context := Context{}

	if sportToken(name) == "outdoorcycling" {
		context.Outdoor = new(true)
	}

	if sport == SportIndoorTrainerRide {
		context.Indoor = new(true)
	}

	if sport == SportVirtualRide || sportToken(fields.Subsport) == "virtualactivity" {
		context.Virtual = new(true)

		if sport == SportRide {
			sport = SportVirtualRide
		}
	}

	if fields.Trainer != nil && *fields.Trainer {
		context.Indoor = new(true)

		if isRide(sport) {
			sport = SportIndoorTrainerRide
		}
	}

	recording.TypeFields = fields
	recording.Summary.Sport = sport
	recording.Summary.Context = context
	recording.Summary.Assisted = nil

	if electric(name) || electric(fields.Subsport) {
		recording.Summary.Assisted = new(true)
	}
}

func mapSport(value string) Sport {
	mappings := map[string]Sport{
		"outdoorcycling": SportRide, "cycling": SportRide, "biking": SportRide, "bike": SportRide, "ride": SportRide,
		"ebiking": SportRide, "ebikeride": SportRide, "ebikefitness": SportRide,
		"mountain": SportMountainBike, "mtb": SportMountainBike, "mountainbike": SportMountainBike,
		"mountainbiking": SportMountainBike, "mountainbikeride": SportMountainBike,
		"downhill": SportMountainBike, "enduro": SportMountainBike, "ebikemountain": SportMountainBike,
		"ebikeenduro": SportMountainBike, "emountainbikeride": SportMountainBike,
		"road": SportRoadRide, "roadbike": SportRoadRide, "roadbiking": SportRoadRide,
		"roadcycling": SportRoadRide, "roadride": SportRoadRide,
		"gravelcycling": SportGravelRide, "gravelbiking": SportGravelRide, "gravelride": SportGravelRide,
		"indoorcycling": SportIndoorTrainerRide, "indoorbiking": SportIndoorTrainerRide,
		"indoortrainerride": SportIndoorTrainerRide, "spin": SportIndoorTrainerRide, "spinning": SportIndoorTrainerRide,
		"virtualride": SportVirtualRide, "virtualcycling": SportVirtualRide,
		"cyclocross": SportCyclocrossRide, "bmx": SportBMXRide, "trackcycling": SportTrackRide,
		"handcycling": SportHandcycle, "handcycle": SportHandcycle, "indoorhandcycling": SportIndoorTrainerRide,
		"recumbent": SportRecumbentRide, "velomobile": SportVelomobile, "mixedsurface": SportMixedSurfaceRide,
		"run": SportRun, "running": SportRun, "trailrun": SportRun,
		"walk": SportWalk, "walking": SportWalk, "hike": SportHike, "hiking": SportHike,
		"swim": SportSwim, "swimming": SportSwim,
		"multisport": SportMultisport,
	}

	if sport, known := mappings[sportToken(value)]; known {
		return sport
	}

	return SportUnknown
}

func sportToken(value string) string {
	return strings.NewReplacer("_", "", "-", "", " ", "").Replace(strings.ToLower(strings.TrimSpace(value)))
}

func electric(value string) bool {
	switch sportToken(value) {
	case "ebiking", "ebikeride", "ebikefitness", "ebikemountain", "ebikeenduro", "emountainbikeride":
		return true
	default:
		return false
	}
}

func isRide(sport Sport) bool { return sport.IsCycling() }

// IsCycling identifies the supported cycling population, including indoor training.
func (sport Sport) IsCycling() bool {
	switch sport {
	case SportRide, SportMountainBike, SportRoadRide, SportGravelRide, SportIndoorTrainerRide,
		SportVirtualRide, SportCyclocrossRide, SportBMXRide, SportTrackRide, SportHandcycle,
		SportRecumbentRide, SportVelomobile, SportMixedSurfaceRide:
		return true
	default:
		return false
	}
}

func (fields TypeFields) sportName() string {
	if fields.SportType != "" {
		return fields.SportType
	}

	if fields.LegacyType != "" {
		return fields.LegacyType
	}

	return fields.Sport
}

// Sports is the canonical supported filtering vocabulary, including unclassified activities.
func Sports() []Sport {
	return []Sport{
		SportUnknown, SportMultisport, SportRide, SportMountainBike, SportRoadRide, SportGravelRide,
		SportIndoorTrainerRide, SportVirtualRide, SportCyclocrossRide, SportBMXRide, SportTrackRide,
		SportHandcycle, SportRecumbentRide, SportVelomobile, SportMixedSurfaceRide, SportRun, SportWalk, SportHike, SportSwim,
	}
}

// SupportsCyclingRoute identifies sports eligible for geographic cycling analysis.
// Recorded indoor and virtual context must still be checked independently.
func (sport Sport) SupportsCyclingRoute() bool {
	return sport.IsCycling() && sport != SportIndoorTrainerRide && sport != SportVirtualRide
}

// CyclingRouteSports derives SQL filtering values from the same sport policy.
func CyclingRouteSports() []Sport {
	result := []Sport{}

	for _, sport := range Sports() {
		if sport.SupportsCyclingRoute() {
			result = append(result, sport)
		}
	}

	return result
}
