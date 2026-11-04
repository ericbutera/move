package services_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestEmptyCardDataStillChecksOwnershipAndNamesTheSelectedRecording(t *testing.T) {
	t.Parallel()

	owner, id, recordingID := uuid.New(), uuid.New(), uuid.New()
	repository := &routeRepository{recordingID: recordingID}
	result, err := services.NewActivities(repository).Analysis(t.Context(), owner,
		models.AnalysisRequest{ID: id, EffortPage: 1, LapPage: 1})
	require.NoError(t, err)
	require.Equal(t, owner, repository.owner)
	require.Equal(t, id, repository.activityID)
	require.Equal(t, recordingID, result.RecordingID)
	require.NotNil(t, result.SegmentEfforts)
	require.NotNil(t, result.Climbs)
	require.NotNil(t, result.HeartRateZones)
	require.NotNil(t, result.ChartPoints)
	require.NotNil(t, result.Laps)
	require.Empty(t, result.ChartPoints)
	require.Equal(t, 1, repository.selectionCalls)
	require.Zero(t, repository.routeCalls)
}

func TestEmptyCardDataDoesNotBypassActivityOwnership(t *testing.T) {
	t.Parallel()

	repository := &routeRepository{accessErr: activity.ErrNotFound}
	_, err := services.NewActivities(repository).Analysis(t.Context(), uuid.New(), models.AnalysisRequest{ID: uuid.New()})
	require.ErrorIs(t, err, activity.ErrNotFound)
	require.Equal(t, 1, repository.selectionCalls)
	require.Zero(t, repository.analysisCalls)
}

func TestAnalysisReadsSavedPopulatedViewsAndRejectsAReplacedRecordingPage(t *testing.T) {
	t.Parallel()

	owner, id, recordingID := uuid.New(), uuid.New(), uuid.New()
	data := models.EmptyActivityAnalysis(recordingID)
	data.Status.Signals = "ready"
	data.ChartPoints = []models.ActivityChartPoint{{SampleNo: 100, ElapsedSeconds: 30, PowerW: new(0.0)}}
	repository := &routeRepository{recordingID: recordingID, analysisData: &data}
	request := models.AnalysisRequest{ID: id, EffortPage: 2, LapPage: 3, RecordingID: recordingID.String()}
	result, err := services.NewActivities(repository).Analysis(t.Context(), owner, request)
	require.NoError(t, err)
	require.Equal(t, data, result)
	require.Equal(t, request, repository.analysisRequest)
	require.Equal(t, 1, repository.analysisCalls)
	repository.recordingID = uuid.New()
	_, err = services.NewActivities(repository).Analysis(t.Context(), owner, request)
	require.Error(t, err)
	require.Equal(t, 1, repository.analysisCalls, "a stale page must not read the new recording")
}
