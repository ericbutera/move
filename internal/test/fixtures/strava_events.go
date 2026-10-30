package fixtures

import integration "github.com/ericbutera/move/internal/integrations/strava"

const StravaPrivateTitle = "synthetic private activity title"

func StravaOperations() []integration.Operation {
	return []integration.Operation{
		integration.CreateOperation, integration.UpdateOperation, integration.UpsertOperation, integration.DeleteOperation,
	}
}

func (factory *Factory) StravaChange(operation integration.Operation) integration.ChangeInput {
	return integration.ChangeInput{Scope: factory.StravaScope(), ActivityID: StravaActivityID, Operation: operation}
}
