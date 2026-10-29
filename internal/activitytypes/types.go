// Package activitytypes owns Move's canonical types and integration mappings.
package activitytypes

type Type string

const (
	Unknown       Type = "unknown"
	Breathwork    Type = "breathwork"
	Cyclocross    Type = "cyclocross"
	Multisport    Type = "multisport"
	Bike          Type = "bike"
	RoadBike      Type = "road_bike"
	MountainBike  Type = "mountain_bike"
	GravelBike    Type = "gravel_bike"
	IndoorBike    Type = "indoor_bike"
	VirtualBike   Type = "virtual_bike"
	EBike         Type = "e_bike"
	EMountainBike Type = "e_mountain_bike"
	Run           Type = "run"
	TrailRun      Type = "trail_run"
	VirtualRun    Type = "virtual_run"
	Walk          Type = "walk"
	Hike          Type = "hike"
	Swim          Type = "swim"
	Workout       Type = "workout"
)
