package fixtures

import (
	integration "github.com/ericbutera/move/internal/integrations/strava"
	sdk "github.com/ericbutera/move/sdk/strava"
)

const StravaPrivateTitle = "synthetic private activity title"

type StravaWebhookRoute struct {
	Aspect    sdk.WebhookEventAspectType
	Operation integration.Operation
}

func StravaOperations() []integration.Operation {
	return []integration.Operation{
		integration.CreateOperation, integration.UpdateOperation, integration.UpsertOperation, integration.DeleteOperation,
	}
}

func StravaWebhookRoutes() []StravaWebhookRoute {
	return []StravaWebhookRoute{
		{Aspect: sdk.Create, Operation: integration.UpsertOperation},
		{Aspect: sdk.Update, Operation: integration.UpsertOperation},
		{Aspect: sdk.Delete, Operation: integration.DeleteOperation},
	}
}

func (factory *Factory) StravaChange(operation integration.Operation) integration.ChangeInput {
	return integration.ChangeInput{Scope: factory.StravaScope(), ActivityID: StravaActivityID, Operation: operation}
}

func StravaWebhookEvent(aspect sdk.WebhookEventAspectType) sdk.WebhookEvent {
	updates := map[string]string{"title": StravaPrivateTitle}

	return sdk.WebhookEvent{
		ObjectType: sdk.Activity, ObjectId: StravaActivityID, AspectType: aspect,
		OwnerId: StravaAthleteID, SubscriptionId: StravaSubscriptionID,
		EventTime: StravaTime().Unix(), Updates: &updates,
	}
}

func (factory *Factory) StravaWebhook(aspect sdk.WebhookEventAspectType) integration.WebhookInput {
	return integration.NewWebhookInput(factory.StravaScope(), StravaWebhookEvent(aspect))
}
