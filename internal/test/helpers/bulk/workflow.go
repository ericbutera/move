package bulk

import (
	"strconv"
	"testing"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/fixtures"
	bulkworker "github.com/ericbutera/move/workers/bulk"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

type WorkflowScenario struct {
	fixtures.BulkFixture

	Environment *testsuite.TestWorkflowEnvironment
	Saved       []bulk.Outcome
	Finished    string
	Queue       string
}

func NewWorkflow(tb testing.TB, provider bulk.Provider) *WorkflowScenario {
	tb.Helper()

	var suite testsuite.WorkflowTestSuite

	environment := suite.NewTestWorkflowEnvironment()
	bulkworker.Register(environment, nil)
	environment.RegisterWorkflowWithOptions(importer.Workflow, workflow.RegisterOptions{Name: activityimport.WorkflowName})
	tb.Cleanup(func() { environment.AssertExpectations(tb) })

	setup := &WorkflowScenario{BulkFixture: fixtures.New(fixtures.DefaultSeed).Bulk(provider), Environment: environment}
	environment.SetOnChildWorkflowStartedListener(func(
		info *workflow.Info, _ workflow.Context, _ converter.EncodedValues,
	) {
		setup.Queue = info.TaskQueueName
	})

	return setup
}

func (setup *WorkflowScenario) ResumeAt(next int) {
	setup.Progress.Job.Next = next
	setup.Item.Sequence = next
	setup.Item.ID = uuid.NewSHA1(setup.Job.ID, []byte(strconv.Itoa(next)))
	setup.Command = activityimport.NewInput(setup.Item.OwnerID, setup.Item.ID, false)
	setup.Result = fixtures.ImportedResult(setup.Command)
	setup.Progress.Total = next + 1
	setup.Progress.Processed, setup.Progress.Imported = next, next
}

func (setup *WorkflowScenario) ExpectPage() {
	setup.Environment.OnActivity(bulk.BeginActivity, mock.Anything, mock.Anything).Return(setup.Progress, nil).Once()
	ready := setup.Progress

	ready.Job.Inventoried = true
	if !setup.Progress.Job.Inventoried {
		setup.Environment.OnActivity(setup.scanName(), mock.Anything, mock.Anything).Return(ready, nil).Once()
	}

	setup.Environment.OnActivity(bulk.PageActivity, mock.Anything, mock.Anything).
		Return(bulk.Page{Progress: ready, Items: []bulk.Item{setup.Item}}, nil).Once()
}

func (setup *WorkflowScenario) ExpectRetained() {
	setup.Environment.OnActivity(setup.RetainName(), mock.Anything, setup.Item).Return(setup.Command, nil).Once()
}

func (setup *WorkflowScenario) ExpectChild(result activityimport.Result, err error) {
	setup.Environment.OnWorkflow(activityimport.WorkflowName, mock.Anything, setup.Command).
		Return(result, err).Once()
}

func (setup *WorkflowScenario) ExpectSaved(progress bulk.Progress) {
	setup.Environment.OnActivity(bulk.SaveActivity, mock.Anything, mock.Anything).
		Run(func(arguments mock.Arguments) {
			setup.Saved = append(setup.Saved, argument[bulk.Outcome](arguments, 1))
		}).
		Return(progress, nil).Once()
}

func (setup *WorkflowScenario) ExpectFinish(status string) {
	matches := mock.MatchedBy(func(final bulk.Final) bool { return final.Status == status })
	setup.Environment.OnActivity(bulk.FinishActivity, mock.Anything, matches).
		Run(func(arguments mock.Arguments) { setup.Finished = argument[bulk.Final](arguments, 1).Status }).Return(nil).Once()
}

func (setup *WorkflowScenario) ExpectImport() {
	setup.ExpectPage()
	setup.ExpectRetained()
	setup.ExpectChild(setup.Result, nil)
	complete := setup.Progress
	complete.Processed++
	complete.Imported++
	setup.ExpectSaved(complete)
	setup.Environment.OnActivity(bulk.PageActivity, mock.Anything,
		bulk.Run{Key: setup.Job.Key, AttemptID: setup.Job.AttemptID}).
		Return(bulk.Page{Progress: complete, Items: []bulk.Item{}}, nil).Once()
	setup.ExpectFinish(bulk.Completed)
}

func (setup *WorkflowScenario) Execute() {
	name := bulk.GarminWorkflow
	if setup.Job.Provider == bulk.Strava {
		name = bulk.StravaWorkflow
	}

	setup.Environment.ExecuteWorkflow(name, bulk.Run{Key: setup.Job.Key, AttemptID: setup.Job.AttemptID})
}

func (setup *WorkflowScenario) RetainName() string {
	if setup.Job.Provider == bulk.Strava {
		return bulk.RetainStravaActivity
	}

	return bulk.RetainGarminActivity
}

func (setup *WorkflowScenario) scanName() string {
	if setup.Job.Provider == bulk.Strava {
		return bulk.ScanStravaActivity
	}

	return bulk.ScanGarminActivity
}

func argument[T any](arguments mock.Arguments, index int) T {
	value, ok := arguments.Get(index).(T)
	lo.Assert(ok, "mock argument must match its declared type")

	return value
}

func (setup *WorkflowScenario) ExpectContinuation() {
	setup.Progress.Total = 129
	setup.Environment.OnActivity(bulk.BeginActivity, mock.Anything, mock.Anything).Return(setup.Progress, nil).Once()
	progress := setup.Progress

	for offset := 0; offset < 128; offset += 16 {
		items := make([]bulk.Item, 0, 16)

		for sequence := offset; sequence < offset+16; sequence++ {
			item := setup.Item
			item.Sequence = sequence
			item.ID = uuid.NewSHA1(setup.Job.ID, []byte(strconv.Itoa(sequence)))
			items = append(items, item)
		}

		setup.Environment.OnActivity(bulk.PageActivity, mock.Anything,
			bulk.Run{Key: setup.Job.Key, AttemptID: setup.Job.AttemptID}).
			Return(bulk.Page{Progress: progress, Items: items}, nil).Once()

		for _, item := range items {
			command := activityimport.NewInput(item.OwnerID, item.ID, false)
			result := fixtures.ImportedResult(command)
			setup.Environment.OnActivity(setup.RetainName(), mock.Anything, item).Return(command, nil).Once()
			setup.Environment.OnWorkflow(activityimport.WorkflowName, mock.Anything, command).Return(result, nil).Once()

			progress.Processed++
			progress.Imported++
			setup.Environment.OnActivity(bulk.SaveActivity, mock.Anything, bulk.Outcome{Item: item, Result: &result}).
				Return(progress, nil).Once()
		}
	}
}
