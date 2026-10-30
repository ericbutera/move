package strava

import "go.temporal.io/sdk/workflow"

const (
	DisconnectWorkflowName           = "strava.connection.disconnect"
	DisconnectOperation    Operation = "disconnect"
)

type DisconnectInput struct {
	Scope

	AthleteID int64 `json:"athlete_id"`
}

type DisconnectResult struct {
	DisconnectInput

	Status WorkflowStatus `json:"status"`
}

func (input DisconnectInput) Validate() error {
	if err := input.Scope.Validate(); err != nil {
		return err
	}

	if input.AthleteID <= 0 {
		return terminal("A positive Strava athlete ID is required", invalidInput)
	}

	return nil
}

// DisconnectWorkflow records intent only; provider credentials and app links remain untouched.
func DisconnectWorkflow(_ workflow.Context, input DisconnectInput) (DisconnectResult, error) {
	if err := input.Validate(); err != nil {
		return DisconnectResult{}, err
	}

	return DisconnectResult{DisconnectInput: input, Status: Deferred}, nil
}
