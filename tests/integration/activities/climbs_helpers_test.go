//go:build integration

package activities_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type analysisFixture struct {
	client     *ent.Client
	repository *activities.Repository
	reference  activity.Reference
}

func newClimbFixture(t *testing.T, count int) analysisFixture {
	t.Helper()

	return newClimbFixtureWithClient(t, teststorage.Client(t), count)
}

func newClimbFixtureWithClient(t *testing.T, client *ent.Client, count int) analysisFixture {
	t.Helper()
	owner := teststorage.User(t, client)
	value := recording.New(activity.Import{UserID: owner, SHA256: strings.Repeat("a", 64), RawActivity: "file:///climbs.fit"})
	value.Summary = activity.Summary{Title: "Synthetic climbs", Sport: activity.SportMountainBike}
	for index := range count * 4 {
		value.Samples = append(value.Samples, activity.Sample{
			Time:     new(time.Unix(0, 0).Add(time.Duration(index) * 30 * time.Second)),
			Distance: new(float64(index) * 100), Elevation: new(float64(index%4) * 10),
			Latitude: new(40.0), Longitude: new(float64(index) * 0.001),
		})
	}

	saved, reference := teststorage.CompleteRecording(t, recordings.New(client), value)
	repository := activities.NewRepository(client)
	require.NoError(t, repository.Save(t.Context(), saved, reference))

	return analysisFixture{client: client, repository: repository, reference: reference}
}

func (fixture analysisFixture) analysis(t *testing.T, page int) models.ActivityAnalysis {
	t.Helper()

	result, err := fixture.repository.Analysis(t.Context(), fixture.reference.UserID,
		models.AnalysisRequest{SessionPage: 1, ID: fixture.reference.ID, EffortPage: 1, LapPage: 1, ClimbPage: page}, fixture.reference.RecordingID)
	require.NoError(t, err)

	return result
}

func (fixture analysisFixture) overlay(t *testing.T, climb models.ActivityClimb) activity.Route {
	t.Helper()

	route, err := fixture.repository.ClimbRoute(t.Context(), fixture.reference.UserID,
		models.ClimbRouteRequest{ID: fixture.reference.ID, ClimbID: uuid.MustParse(climb.ID)})
	require.NoError(t, err)

	return route
}

func requireNativeClimbs(t *testing.T, repository *activities.Repository, reference activity.Reference) {
	t.Helper()

	require.NoError(t, repository.CreateClimbs(t.Context(), reference))
	analysis, err := repository.Analysis(t.Context(), reference.UserID,
		models.AnalysisRequest{SessionPage: 1, ID: reference.ID, EffortPage: 1, LapPage: 1, ClimbPage: 1}, reference.RecordingID)
	require.NoError(t, err)
	require.Equal(t, "ready", analysis.Status.Climbs)
	require.Positive(t, analysis.ClimbCount)
	require.LessOrEqual(t, len(analysis.Climbs), models.AnalysisPageSize)
	for _, climb := range analysis.Climbs {
		require.GreaterOrEqual(t, climb.GainM, recording.MinClimbGainM)
		require.Less(t, climb.FirstSample, climb.LastSample)
	}
}

func (fixture analysisFixture) replace(t *testing.T) activity.Reference {
	t.Helper()

	source, err := fixture.repository.ReplacementSource(t.Context(), fixture.reference.UserID, fixture.reference.ID)
	require.NoError(t, err)
	recorded := recordings.New(fixture.client)
	value, _, err := recorded.Read(t.Context(), source.Source, fixture.reference.RecordingID.String())
	require.NoError(t, err)
	value.SnapshotID = uuid.New()
	saved, reference := teststorage.CompleteRecording(t, recorded, value)
	require.NoError(t, fixture.repository.Replace(t.Context(), saved, reference, fixture.reference))

	return reference
}
