//go:build integration

package activities_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/stretchr/testify/require"
)

func assertNativeGroups(t *testing.T, client *ent.Client, reference activity.Reference) {
	t.Helper()
	repository := activities.NewRepository(client)
	source, err := repository.ReplacementSource(t.Context(), reference.UserID, reference.ID)
	require.NoError(t, err)
	raw, _, err := recordings.New(client).Read(t.Context(), source.Source, reference.RecordingID.String())
	require.NoError(t, err)
	request := models.ActivitySegmentsRequest{ID: reference.ID, Page: 1}
	groups, err := repository.SegmentGroups(t.Context(), reference.UserID, request, reference.RecordingID)
	require.NoError(t, err)
	require.Equal(t, len(groups.Groups), groups.Total)
	count := 0
	for _, group := range groups.Groups {
		runs, err := repository.SegmentRuns(t.Context(), reference.UserID, models.ActivitySegmentRunsRequest{
			ActivitySegmentsRequest: request, SegmentID: group.SegmentID,
		}, reference.RecordingID)
		require.NoError(t, err)
		requireNativeRunGroup(t, group, runs)
		for _, effort := range runs.Efforts {
			require.Equal(t, nativeHeartRatePeak(raw.Samples, effort), effort.MaxHeartRateBPM)
		}
		count += runs.Total
	}
	require.Equal(t, 17, count, "every pinned City Climbing window is represented")
}

func requireNativeRunGroup(t *testing.T, group models.ActivitySegmentGroup, runs models.ActivitySegmentRuns) {
	t.Helper()
	require.Equal(t, group.EffortCount, runs.Total)
	require.Len(t, runs.Efforts, runs.Total)
	var peak *float64
	foundBest := false
	for _, effort := range runs.Efforts {
		require.Equal(t, group.SegmentID, effort.SegmentID)
		if effort.ID == *group.BestEffortID {
			foundBest = true
			require.Equal(t, group.BestDurationSeconds, effort.DurationSeconds)
			require.Equal(t, new(1), effort.PersonalRank)
		}
		if effort.MaxHeartRateBPM != nil && (peak == nil || *effort.MaxHeartRateBPM > *peak) {
			peak = effort.MaxHeartRateBPM
		}
	}
	require.True(t, foundBest)
	require.Equal(t, peak, group.PeakHeartRateBPM)
}

func nativeHeartRatePeak(samples []activity.Sample, effort models.ActivitySegmentEffort) *float64 {
	var peak *float64
	for frame := range recording.ObservationFrames(samples) {
		if frame.FirstSample > effort.LastSample {
			break
		}
		if frame.EndSample <= effort.FirstSample {
			continue
		}
		if value := frame.Sample.HeartRate; value != nil && (peak == nil || *value > *peak) {
			peak = value
		}
	}
	return peak
}
