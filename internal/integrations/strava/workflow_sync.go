package strava

import "go.temporal.io/sdk/workflow"

// SyncWorkflow stops before listing or fetching any provider activities.
func SyncWorkflow(ctx workflow.Context, input SyncInput) (SyncResult, error) {
	input = syncDefaults(ctx, input)
	if err := input.Validate(); err != nil {
		return SyncResult{}, err
	}

	return SyncResult{Status: Deferred}, nil
}

func syncDefaults(ctx workflow.Context, input SyncInput) SyncInput {
	if input.Before == 0 {
		input.Before = workflow.Now(ctx).Unix()
	}

	if input.NextPage == 0 {
		input.NextPage = 1
	}

	if input.PageSize == 0 {
		input.PageSize = DefaultPageSize
	}

	if input.PagesPerRun == 0 {
		input.PagesPerRun = DefaultPagesPerRun
	}

	return input
}
