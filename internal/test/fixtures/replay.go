package fixtures

import (
	"strconv"
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/bulk"
	"github.com/samber/lo"
	common "go.temporal.io/api/common/v1"
	enums "go.temporal.io/api/enums/v1"
	history "go.temporal.io/api/history/v1"
	queue "go.temporal.io/api/taskqueue/v1"
	"go.temporal.io/sdk/converter"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const ReplayRunID = "00000000-0000-4000-8000-000000000042"

// BulkHistory is synthetic history through awaited publication and outcome scheduling, never provider bytes.
func BulkHistory(provider bulk.Provider) *history.History {
	fixture := New(DefaultSeed).Bulk(provider)

	name, scan, retain := bulk.GarminWorkflow, bulk.ScanGarminActivity, bulk.RetainGarminActivity
	if provider == bulk.Strava {
		name, scan, retain = bulk.StravaWorkflow, bulk.ScanStravaActivity, bulk.RetainStravaActivity
	}

	run := bulk.Run{Key: fixture.Job.Key}
	result := fixture.Progress
	result.Job.Inventoried = false
	events := make([]*history.HistoryEvent, 0, 35)
	events = append(events, &history.HistoryEvent{
		EventType: enums.EVENT_TYPE_WORKFLOW_EXECUTION_STARTED,
		Attributes: &history.HistoryEvent_WorkflowExecutionStartedEventAttributes{
			WorkflowExecutionStartedEventAttributes: &history.WorkflowExecutionStartedEventAttributes{
				WorkflowType:           &common.WorkflowType{Name: name},
				TaskQueue:              &queue.TaskQueue{Name: bulk.TaskQueue},
				Input:                  payloads(run),
				OriginalExecutionRunId: ReplayRunID, WorkflowTaskTimeout: durationpb.New(10 * time.Second),
			},
		},
	})
	appendWorkflowTask(&events)

	begin := run
	begin.AttemptID = ReplayRunID
	appendActivity(&events, bulk.BeginActivity, begin, result)
	appendWorkflowTask(&events)

	result.Job.Inventoried = true
	appendActivity(&events, scan, begin, result)
	appendWorkflowTask(&events)
	appendActivity(&events, bulk.PageActivity, begin, bulk.Page{Progress: result, Items: []bulk.Item{fixture.Item}})
	appendWorkflowTask(&events)
	appendActivity(&events, retain, fixture.Item, fixture.Command)
	appendWorkflowTask(&events)

	childID := fixture.Command.WorkflowID() + "/bulk"
	initiated := int64(len(events) + 1)
	events = append(events, &history.HistoryEvent{
		EventType: enums.EVENT_TYPE_START_CHILD_WORKFLOW_EXECUTION_INITIATED,
		Attributes: &history.HistoryEvent_StartChildWorkflowExecutionInitiatedEventAttributes{
			StartChildWorkflowExecutionInitiatedEventAttributes: &history.StartChildWorkflowExecutionInitiatedEventAttributes{
				WorkflowId:            childID,
				WorkflowType:          &common.WorkflowType{Name: activityimport.WorkflowName},
				TaskQueue:             &queue.TaskQueue{Name: activityimport.DefaultTaskQueue},
				Input:                 payloads(fixture.Command),
				WorkflowIdReusePolicy: enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE,
			},
		},
	})
	execution := &common.WorkflowExecution{WorkflowId: childID, RunId: ReplayRunID}
	events = append(events, &history.HistoryEvent{
		EventType: enums.EVENT_TYPE_CHILD_WORKFLOW_EXECUTION_STARTED,
		Attributes: &history.HistoryEvent_ChildWorkflowExecutionStartedEventAttributes{
			ChildWorkflowExecutionStartedEventAttributes: &history.ChildWorkflowExecutionStartedEventAttributes{
				InitiatedEventId:  initiated,
				WorkflowExecution: execution,
				WorkflowType:      &common.WorkflowType{Name: activityimport.WorkflowName},
			},
		},
	}, &history.HistoryEvent{
		EventType: enums.EVENT_TYPE_CHILD_WORKFLOW_EXECUTION_COMPLETED,
		Attributes: &history.HistoryEvent_ChildWorkflowExecutionCompletedEventAttributes{
			ChildWorkflowExecutionCompletedEventAttributes: &history.ChildWorkflowExecutionCompletedEventAttributes{
				InitiatedEventId:  initiated,
				StartedEventId:    initiated + 1,
				WorkflowExecution: execution,
				Result:            payloads(fixture.Result),
			},
		},
	})
	appendWorkflowTask(&events)
	appendScheduledActivity(&events, bulk.SaveActivity, bulk.Outcome{
		Item:   fixture.Item,
		Result: &fixture.Result,
	})

	for index, event := range events {
		event.EventId = int64(index + 1)
		event.EventTime = timestamppb.New(RecordingTime())
	}

	return &history.History{Events: events}
}

func payloads(value any) *common.Payloads {
	return lo.Must(converter.GetDefaultDataConverter().ToPayloads(value))
}

func appendWorkflowTask(events *[]*history.HistoryEvent) {
	scheduled := int64(len(*events) + 1)
	*events = append(*events,
		&history.HistoryEvent{
			EventType: enums.EVENT_TYPE_WORKFLOW_TASK_SCHEDULED,
			Attributes: &history.HistoryEvent_WorkflowTaskScheduledEventAttributes{
				WorkflowTaskScheduledEventAttributes: &history.WorkflowTaskScheduledEventAttributes{
					TaskQueue:           &queue.TaskQueue{Name: bulk.TaskQueue},
					StartToCloseTimeout: durationpb.New(10 * time.Second),
					Attempt:             1,
				},
			},
		},
		&history.HistoryEvent{
			EventType: enums.EVENT_TYPE_WORKFLOW_TASK_STARTED,
			Attributes: &history.HistoryEvent_WorkflowTaskStartedEventAttributes{
				WorkflowTaskStartedEventAttributes: &history.WorkflowTaskStartedEventAttributes{
					ScheduledEventId: scheduled,
				},
			},
		},
		&history.HistoryEvent{
			EventType: enums.EVENT_TYPE_WORKFLOW_TASK_COMPLETED,
			Attributes: &history.HistoryEvent_WorkflowTaskCompletedEventAttributes{
				WorkflowTaskCompletedEventAttributes: &history.WorkflowTaskCompletedEventAttributes{
					ScheduledEventId: scheduled,
					StartedEventId:   scheduled + 1,
				},
			},
		},
	)
}

func appendScheduledActivity(events *[]*history.HistoryEvent, name string, input any) {
	*events = append(*events, &history.HistoryEvent{
		EventType: enums.EVENT_TYPE_ACTIVITY_TASK_SCHEDULED,
		Attributes: &history.HistoryEvent_ActivityTaskScheduledEventAttributes{
			ActivityTaskScheduledEventAttributes: &history.ActivityTaskScheduledEventAttributes{
				ActivityId:             strconv.Itoa(len(*events) + 1),
				ActivityType:           &common.ActivityType{Name: name},
				TaskQueue:              &queue.TaskQueue{Name: bulk.TaskQueue},
				Input:                  payloads(input),
				StartToCloseTimeout:    durationpb.New(time.Minute),
				ScheduleToCloseTimeout: durationpb.New(time.Hour),
			},
		},
	})
}

func appendActivity(events *[]*history.HistoryEvent, name string, input, output any) {
	scheduled := int64(len(*events) + 1)
	appendScheduledActivity(events, name, input)
	*events = append(*events,
		&history.HistoryEvent{
			EventType: enums.EVENT_TYPE_ACTIVITY_TASK_STARTED,
			Attributes: &history.HistoryEvent_ActivityTaskStartedEventAttributes{
				ActivityTaskStartedEventAttributes: &history.ActivityTaskStartedEventAttributes{
					ScheduledEventId: scheduled,
					Attempt:          1,
				},
			},
		},
		&history.HistoryEvent{
			EventType: enums.EVENT_TYPE_ACTIVITY_TASK_COMPLETED,
			Attributes: &history.HistoryEvent_ActivityTaskCompletedEventAttributes{
				ActivityTaskCompletedEventAttributes: &history.ActivityTaskCompletedEventAttributes{
					ScheduledEventId: scheduled,
					StartedEventId:   scheduled + 1,
					Result:           payloads(output),
				},
			},
		},
	)
}
