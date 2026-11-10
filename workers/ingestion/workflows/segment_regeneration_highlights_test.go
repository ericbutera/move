package workflows_test

import (
	"context"
	"errors"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

func TestRegenerationHighlightsScansEveryAffectedOwnerOnce(t *testing.T) {
	t.Parallel()

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	left, right, id := uuid.New(), uuid.New(), uuid.New()
	published := []uuid.UUID{}
	riderQueries := 0

	env.RegisterActivityWithOptions(func(_ context.Context, ids []uuid.UUID, after uuid.UUID) ([]uuid.UUID, error) {
		require.Equal(t, []uuid.UUID{id}, ids)

		riderQueries++

		if after == uuid.Nil {
			return []uuid.UUID{left, right}, nil
		}

		require.Equal(t, right, after)

		return nil, nil
	}, sdkactivity.RegisterOptions{Name: workflows.ListRegenerationRiders})
	env.RegisterActivityWithOptions(func(_ context.Context, owner, after uuid.UUID) ([]activity.Reference, error) {
		require.Equal(t, uuid.Nil, after)

		return []activity.Reference{{ID: uuid.New(), UserID: owner}}, nil
	}, sdkactivity.RegisterOptions{Name: workflows.ListSegmentActivities})
	env.RegisterActivityWithOptions(func(_ context.Context, references []activity.Reference) error {
		published = append(published, references[0].UserID)

		return nil
	}, sdkactivity.RegisterOptions{Name: workflows.CreateActivityAchievements})
	env.ExecuteWorkflow(workflows.RegenerateSegmentHighlights, segment.RegenerationHighlights{Segments: []uuid.UUID{id}})
	require.NoError(t, env.GetWorkflowError())
	require.Equal(t, []uuid.UUID{left, right}, published)
	require.Equal(t, 2, riderQueries, "the saved rider page is reused for the second owner")
}

func TestRegenerationHighlightsContinuesAfterTenPagesWithinTheSameOwner(t *testing.T) {
	t.Parallel()

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	owner, other := uuid.New(), uuid.New()
	references := regenerationReferences(25)

	env.RegisterActivityWithOptions(func(_ context.Context, actual, after uuid.UUID) ([]activity.Reference, error) {
		require.Equal(t, owner, actual)

		return references, nil
	}, sdkactivity.RegisterOptions{Name: workflows.ListSegmentActivities})

	pages := 0

	env.RegisterActivityWithOptions(func(_ context.Context, _ []activity.Reference) error {
		pages++

		return nil
	}, sdkactivity.RegisterOptions{Name: workflows.CreateActivityAchievements})
	env.ExecuteWorkflow(workflows.RegenerateSegmentHighlights, segment.RegenerationHighlights{Segments: []uuid.UUID{uuid.New()}, Owner: owner, Riders: []uuid.UUID{other}})
	next, ok := errors.AsType[*workflow.ContinueAsNewError](env.GetWorkflowError())
	require.True(t, ok)

	var state segment.RegenerationHighlights
	require.NoError(t, converter.GetDefaultDataConverter().FromPayloads(next.Input, &state))
	require.Equal(t, 10, pages)
	require.Equal(t, owner, state.Owner)
	require.Equal(t, references[24].ID, state.ActivityAfter)
	require.Equal(t, []uuid.UUID{other}, state.Riders)
}
