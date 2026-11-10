package workflowhistory_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/workflowhistory"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/mocks"
)

func TestVisibilityQueryKeepsRootScopeAndEscapesWorkflowID(t *testing.T) {
	t.Parallel()

	request := models.WorkflowListRequest{
		Category: "bulk", Status: "failed", WorkflowID: "import' OR 'x'='x", UserID: uuid.New(),
		Provider: "garmin", StartedAfter: "2026-11-01T00:00:00Z", StartedBefore: "2026-11-07T00:00:00Z",
	}
	require.NoError(t, workflowhistory.Validate(request, true))
	query := queryForRequest(t, request)
	require.Contains(t, query, "TaskQueue IN ('activity-ingestion', 'archive-preparation', 'activity-previews')")
	require.Contains(t, query, "WorkflowType IN ('upload.bulk', 'strava.backfill', 'strava.delivery', 'activities.reprocess-user', 'segments.regenerate', 'segments.regenerate-efforts')")
	require.Contains(t, query, "WorkflowId = 'import'' OR ''x''=''x'")
	require.Contains(t, query, "ExecutionStatus = 'Failed'")
	require.Contains(t, query, "MoveUserId = '"+request.UserID.String()+"'")
	require.Equal(t, query, queryForRequest(t, request))

	request.IncludeChildren = true
	require.NotContains(t, queryForRequest(t, request), "WorkflowType IN")
}

func TestWorkflowFiltersRejectUnsupportedOrUnindexedValues(t *testing.T) {
	t.Parallel()

	for _, request := range []models.WorkflowListRequest{
		{Category: "unknown"},
		{Status: "garbage"},
		{Provider: "unknown"},
		{StartedAfter: "yesterday"},
		{StartedAfter: "2026-11-07T00:00:00Z", StartedBefore: "2026-11-01T00:00:00Z"},
	} {
		require.ErrorIs(t, workflowhistory.Validate(request, true), models.ErrWorkflowFilter)
	}

	require.ErrorIs(t, workflowhistory.Validate(models.WorkflowListRequest{UserID: uuid.New()}, false), models.ErrWorkflowFilter)
	require.NoError(t, workflowhistory.Validate(models.WorkflowListRequest{}, false))
}

func queryForRequest(t *testing.T, request models.WorkflowListRequest) string {
	t.Helper()

	request.Page, request.PerPage = 1, 20
	connection := &mocks.Client{}

	connection.Test(t)
	defer connection.AssertExpectations(t)

	query := ""

	connection.On("ListWorkflow", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		value, ok := args.Get(1).(*workflowservice.ListWorkflowExecutionsRequest)
		require.True(t, ok)

		query = value.GetQuery()
	}).Return(&workflowservice.ListWorkflowExecutionsResponse{}, nil).Once()
	_, err := workflowhistory.New(connection, workflowhistory.Settings{Namespace: "move"}).List(t.Context(), request)
	require.NoError(t, err)

	return query
}

func TestSegmentRegenerationIsVisibleInDefaultAndFilteredAdminHistory(t *testing.T) {
	t.Parallel()

	request := models.WorkflowListRequest{Category: "segments"}
	require.NoError(t, workflowhistory.Validate(request, false))
	query := queryForRequest(t, request)
	require.Contains(t, query, "'segments.regenerate'")
	require.Contains(t, query, "WorkflowType IN ('segments.regenerate', 'segments.regenerate-efforts')")
}
