//go:build integration

package segmentviews_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/heatmaps"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
)

func TestHeatmapEligibilityAndMigrationPreservePreparedAndPendingSelections(t *testing.T) {
	t.Parallel()
	connection := teststorage.Connection(t)
	client := connection.Client
	references := []activity.Reference{}
	expected := []int{}
	for index, sport := range activity.Sports() {
		owner := teststorage.User(t, client)
		value := fixtureRecording(owner, 1, 30, "a")
		value.Source.SHA256 = fmt.Sprintf("%064x", index+1)
		value.Summary.Sport = sport
		reference := publishValue(t, client, value)
		count := 0
		if sport.SupportsCyclingRoute() {
			count = 1
		}
		requireHeatmapCounts(t, client, reference, 0, count)
		require.NoError(t, heatmaps.New(client).Prepare(t.Context(), reference))
		requireHeatmapCounts(t, client, reference, count, 0)
		references = append(references, reference)
		expected = append(expected, count)
	}
	owner := teststorage.User(t, client)
	pending := publish(t, client, owner, 2, 30, "b")
	provider, err := goose.NewProvider(goose.DialectPostgres, connection.SQLDB,
		os.DirFS("../../../internal/migration/migrations"))
	require.NoError(t, err)
	_, err = provider.ApplyVersion(t.Context(), 202611050002, false)
	require.NoError(t, err)
	_, err = provider.ApplyVersion(t.Context(), 202611050002, true)
	require.NoError(t, err)
	for index, reference := range references {
		requireHeatmapCounts(t, client, reference, expected[index], 0)
	}
	requireHeatmapCounts(t, client, pending, 0, 1)
}

func TestHeatmapEligibilityPreservesNativeContextAndMissingRouteEvidence(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	for _, test := range []struct {
		name                   string
		indoor, virtual, noGPS bool
	}{
		{"indoor", true, false, false}, {"virtual", false, true, false}, {"no GPS", false, false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			value := fixtureRecording(teststorage.User(t, fixture.client), 1, 30, "a")
			value.Summary.Context = activity.Context{Indoor: new(test.indoor), Virtual: new(test.virtual)}
			if test.noGPS {
				for index := range value.Samples {
					value.Samples[index].Latitude, value.Samples[index].Longitude = nil, nil
				}
			}
			reference := publishValue(t, fixture.client, value)
			require.NoError(t, heatmaps.New(fixture.client).Prepare(t.Context(), reference))
			result := heatmapMetadata(t, fixture.client, reference.UserID, models.HeatmapRequest{})
			require.Equal(t, models.HeatmapMetadata{}, result)
		})
	}
}

func TestUnknownOutdoorContextKeepsPrivateCyclingEligibility(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	value := fixtureRecording(fixture.owner, 1, 30, "a")
	value.Summary.Context = activity.Context{}
	reference := publishValue(t, fixture.client, value)
	requireHeatmapCounts(t, fixture.client, reference, 0, 1)
	require.NoError(t, heatmaps.New(fixture.client).Prepare(t.Context(), reference))
	requireHeatmapCounts(t, fixture.client, reference, 1, 0)
}
