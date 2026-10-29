package strava

import (
	sdk "github.com/ericbutera/move/sdk/strava"
	"github.com/samber/lo"
)

type (
	Operation      string
	WorkflowStatus string
)

const (
	CreateOperation Operation      = Operation(sdk.Create)
	UpdateOperation Operation      = Operation(sdk.Update)
	UpsertOperation Operation      = "upsert"
	DeleteOperation Operation      = Operation(sdk.Delete)
	Deferred        WorkflowStatus = "deferred"
	Ignored         WorkflowStatus = "ignored"
)

type ChangeInput struct {
	Scope

	ActivityID int64     `json:"activity_id"`
	Operation  Operation `json:"operation"`
}

type ChangeResult struct {
	ChangeInput

	Status WorkflowStatus `json:"status"`
}

func (input ChangeInput) Validate() error {
	if err := validateCapture(CaptureInput{Scope: input.Scope, ActivityID: input.ActivityID}); err != nil {
		return err
	}

	if !lo.Contains([]Operation{CreateOperation, UpdateOperation, UpsertOperation, DeleteOperation}, input.Operation) {
		return terminal("Unsupported Strava activity operation", invalidInput)
	}

	return nil
}
