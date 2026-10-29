// Package activitytype owns Garmin Connect activity keys observed in retained summary metadata, not FIT enums.
package activitytype

type Type string

const (
	Breathwork     Type = "breathwork"
	Cycling        Type = "cycling"
	Cyclocross     Type = "cyclocross"
	GravelCycling  Type = "gravel_cycling"
	Hiking         Type = "hiking"
	IndoorCycling  Type = "indoor_cycling"
	MountainBiking Type = "mountain_biking"
	MultiSport     Type = "multi_sport"
	RoadBiking     Type = "road_biking"
	Running        Type = "running"
	VirtualRide    Type = "virtual_ride"
)

func Supported() []Type {
	return []Type{
		Breathwork, Cycling, Cyclocross, GravelCycling, Hiking, IndoorCycling,
		MountainBiking, MultiSport, RoadBiking, Running, VirtualRide,
	}
}
