package workflows

import (
	"github.com/ericbutera/move/internal/activity"
	"go.temporal.io/sdk/workflow"
)

const (
	CreateActivityEffortViews    = "activity.create-effort-views"
	MatchActivitySegments        = "activity.match-all-segments"
	CreateEffortViews            = "segment.create-effort-views"
	CreateOverallStandings       = "segment.create-overall-standings"
	CreateStandings              = "segment.create-standings"
	CreateAchievements           = "segment.create-achievements"
	SegmentRebuildWorkflow       = "segments.rebuild-efforts"
	SegmentMatchesWorkflow       = "activity.match-segments"
	ListSegmentDefinitions       = "segments.list-definitions"
	ListGlobalSegmentDefinitions = "segments.list-global-definitions"
	ListSegmentActivities        = "segments.list-activities"
	ListGlobalSegmentActivities  = "segments.list-global-activities"
)

// SegmentMatches produces per-activity facts only; the enclosing operation publishes aggregates.
func SegmentMatches(ctx workflow.Context, reference activity.Reference) error {
	return matchStages(analysisOptions(ctx), reference)
}
