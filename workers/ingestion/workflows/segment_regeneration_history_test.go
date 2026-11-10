package workflows_test

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

type regenerationScenario struct {
	matchedSubset []activity.Reference
	summaryPages  [][]activity.Reference
	viewPages     [][]activity.Reference
	retryMatch    bool
	matchedPages  []segment.RegenerationPage
	pages         [][]activity.Reference
	listed        int
	matched       int
	summaries     int
	views         int
	personal      int
	overall       int
	empty         bool
	summaryError  error
	states        []segment.ProcessingStatus
	events        []string
}

func (scenario *regenerationScenario) environment(t *testing.T) *testsuite.TestWorkflowEnvironment {
	t.Helper()

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	for name, implementation := range map[string]any{
		workflows.SetSegmentProcessing: func(_ context.Context, _ segment.Reference, status segment.ProcessingStatus) (bool, error) {
			scenario.states = append(scenario.states, status)

			return true, nil
		},
		workflows.ListGlobalSegmentActivities: func(_ context.Context, _, _ uuid.UUID) ([]activity.Reference, error) {
			scenario.listed++
			if scenario.listed > len(scenario.pages) {
				return nil, nil
			}

			return scenario.pages[scenario.listed-1], nil
		},
		workflows.RematchSegmentPage: func(_ context.Context, page segment.RegenerationPage) ([]activity.Reference, error) {
			scenario.matched++

			scenario.matchedPages = append(scenario.matchedPages, page)
			if scenario.retryMatch && scenario.matched == 1 {
				return nil, io.ErrUnexpectedEOF
			}

			scenario.events = append(scenario.events, "match")
			if scenario.empty {
				return []activity.Reference{}, nil
			}

			if scenario.matchedSubset != nil {
				return scenario.matchedSubset, nil
			}

			return page.Activities, nil
		},
		workflows.PublishRegenerationMatching: func(_ context.Context, references []activity.Reference) error {
			scenario.summaryPages = append(scenario.summaryPages, references)
			scenario.summaries++

			return scenario.summaryError
		},
		workflows.CreateRegenerationViews: func(_ context.Context, references []activity.Reference, _ uuid.UUID) error {
			scenario.viewPages = append(scenario.viewPages, references)
			scenario.views++
			scenario.events = append(scenario.events, "view")

			return nil
		},
		workflows.ListRegenerationRiders: func(_ context.Context, _ []uuid.UUID, _ uuid.UUID) ([]uuid.UUID, error) {
			return []uuid.UUID{uuid.MustParse("00000000-0000-0000-0000-000000000001")}, nil
		},
		workflows.CreateStandings: func(_ context.Context, _, _ uuid.UUID) error {
			scenario.personal++
			scenario.events = append(scenario.events, "personal")

			return nil
		},
		workflows.CreateSplitBests:   func(_ context.Context, _, _ uuid.UUID) error { return nil },
		workflows.CreateAchievements: func(_ context.Context, _, _ uuid.UUID) error { return nil },
		workflows.CreateOverallStandings: func(_ context.Context, _ uuid.UUID) error {
			scenario.overall++

			return nil
		},
	} {
		env.RegisterActivityWithOptions(implementation, sdkactivity.RegisterOptions{Name: name})
	}

	return env
}

func regenerationReferences(count int) []activity.Reference {
	references := make([]activity.Reference, 0, count)

	owner := uuid.New()
	for range count {
		references = append(references, activity.Reference{ID: uuid.New(), UserID: owner, RecordingID: uuid.New(), SHA256: "source"})
	}

	return references
}

func TestRegenerationHistoryBatchesFiftyRidesAndPublishesStandingsOnce(t *testing.T) {
	t.Parallel()

	scenario := &regenerationScenario{pages: [][]activity.Reference{regenerationReferences(25), regenerationReferences(25)}}
	env := scenario.environment(t)
	env.ExecuteWorkflow(workflows.RegenerateSegmentHistory, segment.RegenerationHistory{Definition: segmentRegeneration(1).Segments[0]})
	require.NoError(t, env.GetWorkflowError())
	require.Equal(t, 3, scenario.listed)
	require.Equal(t, 2, scenario.matched)
	require.Equal(t, 4, scenario.summaries)
	require.Equal(t, 2, scenario.views)
	require.Equal(t, 1, scenario.personal)
	require.Equal(t, 1, scenario.overall)
	require.Equal(t, []string{"match", "view", "match", "view", "personal"}, scenario.events)
	require.Equal(t, []segment.ProcessingStatus{segment.ProcessingPending, segment.ProcessingReady}, scenario.states)
}

func TestRegenerationHistoryZeroPageUsesThreePageStages(t *testing.T) {
	t.Parallel()

	scenario := &regenerationScenario{pages: [][]activity.Reference{regenerationReferences(25)}, empty: true}
	env := scenario.environment(t)
	env.ExecuteWorkflow(workflows.RegenerateSegmentHistory, segment.RegenerationHistory{Definition: segmentRegeneration(1).Segments[0]})
	require.NoError(t, env.GetWorkflowError())
	require.Equal(t, 1, scenario.matched)
	require.Equal(t, 1, scenario.summaries)
	require.Zero(t, scenario.views)
	require.Equal(t, 1, scenario.personal)
}

func TestRegenerationHistoryReadinessFailureStillPublishesEffortViews(t *testing.T) {
	t.Parallel()

	scenario := &regenerationScenario{pages: [][]activity.Reference{regenerationReferences(1)}, summaryError: temporal.NewNonRetryableApplicationError("unavailable", "Readiness", nil)}
	env := scenario.environment(t)
	env.ExecuteWorkflow(workflows.RegenerateSegmentHistory, segment.RegenerationHistory{Definition: segmentRegeneration(1).Segments[0]})
	require.Error(t, env.GetWorkflowError())
	require.Equal(t, 1, scenario.views)
	require.Equal(t, 1, scenario.personal)
	require.Equal(t, 1, scenario.overall)
	require.Equal(t, []segment.ProcessingStatus{segment.ProcessingPending, segment.ProcessingFailed}, scenario.states)
}

func TestRegenerationHistoryContinuesAfterTenPagesWithSavedCursor(t *testing.T) {
	t.Parallel()

	scenario := &regenerationScenario{empty: true}
	for range 10 {
		scenario.pages = append(scenario.pages, regenerationReferences(25))
	}

	env := scenario.environment(t)
	env.ExecuteWorkflow(workflows.RegenerateSegmentHistory, segment.RegenerationHistory{Definition: segmentRegeneration(1).Segments[0]})
	next, ok := errors.AsType[*workflow.ContinueAsNewError](env.GetWorkflowError())
	require.True(t, ok)

	var state segment.RegenerationHistory
	require.NoError(t, converter.GetDefaultDataConverter().FromPayloads(next.Input, &state))
	require.Equal(t, 250, state.Checked)
	require.Equal(t, scenario.pages[9][24].ID, state.ActivityAfter)
	require.True(t, state.Started)
	require.Equal(t, 10, scenario.listed)
	require.Zero(t, scenario.personal)

	resumed := &regenerationScenario{}
	resumedEnv := resumed.environment(t)
	resumedEnv.ExecuteWorkflow(workflows.RegenerateSegmentHistory, state)
	require.NoError(t, resumedEnv.GetWorkflowError())
	require.Equal(t, []segment.ProcessingStatus{segment.ProcessingReady}, resumed.states)
	require.Equal(t, 1, resumed.personal)
}

func TestRegenerationHistoryRetryKeepsTheFrozenPage(t *testing.T) {
	t.Parallel()

	references := regenerationReferences(25)
	scenario := &regenerationScenario{pages: [][]activity.Reference{references}, retryMatch: true}
	env := scenario.environment(t)
	env.ExecuteWorkflow(workflows.RegenerateSegmentHistory, segment.RegenerationHistory{Definition: segmentRegeneration(1).Segments[0]})
	require.NoError(t, env.GetWorkflowError())
	require.Equal(t, 2, scenario.listed, "retry must not rerun the shrinking candidate query")
	require.Len(t, scenario.matchedPages, 2)
	require.Equal(t, scenario.matchedPages[0], scenario.matchedPages[1])
	require.Equal(t, references, scenario.matchedPages[1].Activities)
}

func TestRegenerationHistorySkipsADeletedDefinition(t *testing.T) {
	t.Parallel()

	scenario := &regenerationScenario{}
	env := scenario.environment(t)
	definition := segmentRegeneration(1).Segments[0]
	env.OnActivity(workflows.SetSegmentProcessing, mock.Anything, definition, segment.ProcessingPending).Return(false, nil).Once()
	env.ExecuteWorkflow(workflows.RegenerateSegmentHistory, segment.RegenerationHistory{Definition: definition})
	require.NoError(t, env.GetWorkflowError())
	require.Zero(t, scenario.listed)
	require.Zero(t, scenario.personal)
	env.AssertExpectations(t)
}

func TestRegenerationHistoryCancellationBeforeMatchingSavesOutcome(t *testing.T) {
	t.Parallel()

	scenario := &regenerationScenario{}
	env := scenario.environment(t)
	definition := segmentRegeneration(1).Segments[0]
	env.OnActivity(workflows.SetSegmentProcessing, mock.Anything, definition, segment.ProcessingPending).Return(true, nil).After(time.Hour).Once()
	env.OnActivity(workflows.SetSegmentProcessing, mock.Anything, definition, segment.ProcessingCancelled).Return(true, nil).Run(func(mock.Arguments) { scenario.states = append(scenario.states, segment.ProcessingCancelled) }).Once()
	env.RegisterDelayedCallback(env.CancelWorkflow, time.Second)
	env.ExecuteWorkflow(workflows.RegenerateSegmentHistory, segment.RegenerationHistory{Definition: definition})
	require.True(t, temporal.IsCanceledError(env.GetWorkflowError()))
	require.Equal(t, []segment.ProcessingStatus{segment.ProcessingCancelled}, scenario.states)
	require.Zero(t, scenario.listed)
	env.AssertExpectations(t)
}

func TestRegenerationPartialMatchesPreserveTheFullFrozenReadinessPage(t *testing.T) {
	t.Parallel()

	references := regenerationReferences(25)
	expected := append([]activity.Reference(nil), references...)
	positives := []activity.Reference{references[7], references[24]}
	scenario := &regenerationScenario{pages: [][]activity.Reference{references}, matchedSubset: positives}
	env := scenario.environment(t)
	env.ExecuteWorkflow(workflows.RegenerateSegmentHistory, segment.RegenerationHistory{Definition: segmentRegeneration(1).Segments[0]})
	require.NoError(t, env.GetWorkflowError())
	require.Equal(t, [][]activity.Reference{expected, expected}, scenario.summaryPages, "both readiness publications must retain every original recording exactly once")
	require.Equal(t, [][]activity.Reference{positives}, scenario.viewPages, "only positive matches need effort views")
	require.Equal(t, expected, scenario.matchedPages[0].Activities)
	require.Equal(t, 2, scenario.listed)
}
