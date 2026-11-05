//go:build integration

package segmentviews_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	"github.com/stretchr/testify/require"
)

func newRunFixture(t *testing.T) analysisFixture {
	t.Helper()
	history := newSegmentHistory(t)
	definition := createDefinition(t, history.client, history.owner)
	value := fixtureRecording(history.owner, 1, 60, "a")
	base := value.Samples
	value.Samples = nil
	for run := range 26 {
		seconds := float64(60 - run*2)
		for index, sample := range base {
			sample.Time = new(value.Summary.StartedAt.Add(time.Duration(run)*time.Minute + time.Duration(float64(index)*seconds/3*float64(time.Second))))
			sample.Distance = new(float64(run)*102.3 + float64(index)*34.1)
			sample.HeartRate = new(float64(130 + run))
			sample.Break = index == 0
			value.Samples = append(value.Samples, sample)
		}
	}
	reference := publishValue(t, history.client, value)
	fixture := analysisFixture{client: history.client, reference: reference, segmentID: definition.ID}
	fixture.matchRuns(t)
	return fixture
}

func (fixture analysisFixture) matchRuns(t *testing.T) {
	t.Helper()
	require.NoError(t, segments.New(fixture.client).MatchActivity(t.Context(), fixture.reference))
	require.NoError(t, segmentviews.New(fixture.client).CreateEffortViews(t.Context(), fixture.reference, fixture.segmentID))
	history := segmentHistory{client: fixture.client, owner: fixture.reference.UserID}
	history.refresh(t, fixture.segmentID)
	publishMatchingSummary(t, fixture.client, fixture.reference)
}

func (fixture analysisFixture) groups(t *testing.T, page int) models.ActivitySegmentGroups {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	result, err := activities.NewRepository(fixture.client).SegmentGroups(ctx, fixture.reference.UserID,
		models.ActivitySegmentsRequest{ID: fixture.reference.ID, Page: page}, fixture.reference.RecordingID)
	require.NoError(t, err)
	return result
}

func (fixture analysisFixture) runs(t *testing.T, page int) models.ActivitySegmentRuns {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	result, err := activities.NewRepository(fixture.client).SegmentRuns(ctx, fixture.reference.UserID,
		models.ActivitySegmentRunsRequest{
			ActivitySegmentsRequest: models.ActivitySegmentsRequest{ID: fixture.reference.ID, Page: page},
			SegmentID:               fixture.segmentID,
		}, fixture.reference.RecordingID)
	require.NoError(t, err)
	return result
}

func lockRunSources(t *testing.T, fixture analysisFixture) {
	t.Helper()
	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, locked.Rollback()) })
	_, err = locked.ExecContext(t.Context(), "LOCK TABLE activity_samples,segment_effort_points IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
}
