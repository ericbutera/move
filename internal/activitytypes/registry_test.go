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

func TestProviderTypesResolveToSharedMoveTypes(t *testing.T) {
	registry := activitytypes.NewRegistry()

	for _, example := range fixtures.ActivityMappings() {
		t.Run(string(example.Move), func(t *testing.T) {
			assert.Equal(t, example.Move, registry.FromStrava(example.Strava, ""))
			assert.Equal(t, example.Move, registry.FromGarmin(example.Garmin))
		})
	}
}

func TestMoveTypesListTheirProviderMappings(t *testing.T) {
	registry := activitytypes.NewRegistry()

	for _, example := range fixtures.ActivityMappings() {
		t.Run(string(example.Move), func(t *testing.T) {
			mapping := registry.For(example.Move)
			assert.Contains(t, mapping.Strava, example.Strava)
			assert.Contains(t, mapping.Garmin, example.Garmin)
		})
	}
}

func TestSpecificStravaSportWinsOverLegacyType(t *testing.T) {
	registry := activitytypes.NewRegistry()
	assert.Equal(t, activitytypes.MountainBike, registry.FromStrava(strava.MountainBikeRide, strava.LegacyType(strava.Ride)))
}

func TestLegacyStravaTypeResolvesWhenSportIsAbsent(t *testing.T) {
	registry := activitytypes.NewRegistry()
	assert.Equal(t, activitytypes.Bike, registry.FromStrava("", strava.LegacyType(strava.Ride)))
}

func TestUnknownSpecificStravaSportRemainsUnknown(t *testing.T) {
	registry := activitytypes.NewRegistry()
	assert.Equal(t, activitytypes.Unknown, registry.FromStrava(fixtures.UnknownStravaSport, strava.LegacyType(strava.Ride)))
}

func TestUnknownGarminTypeRemainsUnknown(t *testing.T) {
	registry := activitytypes.NewRegistry()
	assert.Equal(t, activitytypes.Unknown, registry.FromGarmin(fixtures.UnknownGarminActivity))
}

func TestSupportedTypesHaveUnambiguousReverseMappings(t *testing.T) {
	registry := activitytypes.NewRegistry()
	for _, canonical := range registry.Supported() {
		mapping := registry.For(canonical)
		for _, providerType := range mapping.Strava {
			assert.Equal(t, canonical, registry.FromStrava(providerType, ""))
		}

		for _, providerType := range mapping.Garmin {
			assert.Equal(t, canonical, registry.FromGarmin(providerType))
		}
	}

	for _, providerType := range strava.Supported() {
		assert.NotEqual(t, activitytypes.Unknown, registry.FromStrava(providerType, ""))
	}

	for _, providerType := range garmin.Supported() {
		assert.NotEqual(t, activitytypes.Unknown, registry.FromGarmin(providerType))
	}
}

func TestGarminConstantsMatchObservedArchiveTypes(t *testing.T) {
	expected := lo.Map(fixtures.GarminActivityMappings(), func(row fixtures.GarminActivityMapping, _ int) garmin.Type {
		return row.ProviderType
	})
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
