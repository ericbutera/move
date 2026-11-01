package activitytypes

import (
	"maps"
	"slices"

	garmin "github.com/ericbutera/move/internal/integrations/garmin/activitytype"
	strava "github.com/ericbutera/move/internal/integrations/strava/activitytype"
)

type Mapping struct {
	Strava []strava.SportType
	Garmin []garmin.Type
}

type Registry struct {
	mappings map[Type]Mapping
	strava   map[strava.SportType]Type
	garmin   map[garmin.Type]Type
}

func NewRegistry() *Registry {
	registry := &Registry{
		mappings: definitions(), strava: make(map[strava.SportType]Type), garmin: make(map[garmin.Type]Type),
	}
	for canonical, mapping := range registry.mappings {
		for _, providerType := range mapping.Strava {
			registry.strava[providerType] = canonical
		}

		for _, providerType := range mapping.Garmin {
			registry.garmin[providerType] = canonical
		}
	}

	return registry
}

func (registry *Registry) Supported() []Type { return slices.Sorted(maps.Keys(registry.mappings)) }

func (registry *Registry) For(activity Type) Mapping {
	mapping := registry.mappings[activity]

	return Mapping{Strava: slices.Clone(mapping.Strava), Garmin: slices.Clone(mapping.Garmin)}
}

func (registry *Registry) FromStrava(sport strava.SportType, activityType strava.ActivityType) Type {
	if sport == "" {
		sport = strava.SportType(activityType)
	}

	if canonical, found := registry.strava[sport]; found {
		return canonical
	}

	return Unknown
}

func (registry *Registry) FromGarmin(providerType garmin.Type) Type {
	if canonical, found := registry.garmin[providerType]; found {
		return canonical
	}

	return Unknown
}

func definitions() map[Type]Mapping {
	return map[Type]Mapping{
		Breathwork:    {Garmin: []garmin.Type{garmin.Breathwork}},
		Cyclocross:    {Garmin: []garmin.Type{garmin.Cyclocross}},
		Multisport:    {Garmin: []garmin.Type{garmin.MultiSport}},
		Bike:          {Strava: []strava.SportType{strava.Ride}, Garmin: []garmin.Type{garmin.Cycling}},
		RoadBike:      {Garmin: []garmin.Type{garmin.RoadBiking}},
		MountainBike:  {Strava: []strava.SportType{strava.MountainBikeRide}, Garmin: []garmin.Type{garmin.MountainBiking}},
		GravelBike:    {Strava: []strava.SportType{strava.GravelRide}, Garmin: []garmin.Type{garmin.GravelCycling}},
		IndoorBike:    {Garmin: []garmin.Type{garmin.IndoorCycling}},
		VirtualBike:   {Strava: []strava.SportType{strava.VirtualRide}, Garmin: []garmin.Type{garmin.VirtualRide}},
		EBike:         {Strava: []strava.SportType{strava.EBikeRide}},
		EMountainBike: {Strava: []strava.SportType{strava.EMountainBikeRide}},
		Run:           {Strava: []strava.SportType{strava.Run}, Garmin: []garmin.Type{garmin.Running}},
		TrailRun:      {Strava: []strava.SportType{strava.TrailRun}},
		VirtualRun:    {Strava: []strava.SportType{strava.VirtualRun}},
		Walk:          {Strava: []strava.SportType{strava.Walk}},
		Hike:          {Strava: []strava.SportType{strava.Hike}, Garmin: []garmin.Type{garmin.Hiking}},
		Swim:          {Strava: []strava.SportType{strava.Swim}},
		Workout:       {Strava: []strava.SportType{strava.Workout}},
	}
}
