package activitytypes_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activitytypes"
	garmin "github.com/ericbutera/move/internal/integrations/garmin/activitytype"
	strava "github.com/ericbutera/move/internal/integrations/strava/activitytype"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestStravaSportsResolveToCanonicalMoveTypes(t *testing.T) {
	registry := activitytypes.NewRegistry()

	for _, example := range fixtures.ActivityMappings() {
		t.Run(string(example.Strava), func(t *testing.T) {
			assert.Equal(t, example.Move, registry.FromStrava(example.Strava, ""))
		})
	}
}

func TestGarminSportsResolveToCanonicalMoveTypes(t *testing.T) {
	registry := activitytypes.NewRegistry()

	for _, example := range fixtures.ActivityMappings() {
		t.Run(string(example.Garmin), func(t *testing.T) {
			assert.Equal(t, example.Move, registry.FromGarmin(example.Garmin))
		})
	}
}

func TestMoveTypesExposeTheirStravaMappings(t *testing.T) {
	registry := activitytypes.NewRegistry()

	for _, example := range fixtures.ActivityMappings() {
		t.Run(string(example.Move), func(t *testing.T) {
			assert.Contains(t, registry.For(example.Move).Strava, example.Strava)
		})
	}
}

func TestMoveTypesExposeTheirGarminMappings(t *testing.T) {
	registry := activitytypes.NewRegistry()

	for _, example := range fixtures.ActivityMappings() {
		t.Run(string(example.Move), func(t *testing.T) {
			assert.Contains(t, registry.For(example.Move).Garmin, example.Garmin)
		})
	}
}

func TestSpecificStravaSportWinsOverTheActivityType(t *testing.T) {
	registry := activitytypes.NewRegistry()
	assert.Equal(t, activitytypes.MountainBike, registry.FromStrava(strava.MountainBikeRide, strava.ActivityType(strava.Ride)))
}

func TestStravaActivityTypeResolvesWhenSportIsAbsent(t *testing.T) {
	registry := activitytypes.NewRegistry()
	assert.Equal(t, activitytypes.Bike, registry.FromStrava("", strava.ActivityType(strava.Ride)))
}

func TestUnknownStravaSportRemainsUnknown(t *testing.T) {
	registry := activitytypes.NewRegistry()
	assert.Equal(t, activitytypes.Unknown, registry.FromStrava(fixtures.UnknownStravaSport, strava.ActivityType(strava.Ride)))
}

func TestUnknownGarminTypeRemainsUnknown(t *testing.T) {
	registry := activitytypes.NewRegistry()
	assert.Equal(t, activitytypes.Unknown, registry.FromGarmin(fixtures.UnknownGarminActivity))
}

func TestGarminCatalogMatchesTheObservedArchiveTypes(t *testing.T) {
	expected := lo.Map(fixtures.GarminActivityMappings(), func(row fixtures.GarminActivityMapping, _ int) garmin.Type { return row.ProviderType })
	assert.ElementsMatch(t, expected, garmin.Supported())
}

func TestObservedGarminTypesResolveToMove(t *testing.T) {
	registry := activitytypes.NewRegistry()

	for _, example := range fixtures.GarminActivityMappings() {
		t.Run(string(example.ProviderType), func(t *testing.T) {
			assert.Equal(t, example.MoveType, registry.FromGarmin(example.ProviderType))
		})
	}
}
