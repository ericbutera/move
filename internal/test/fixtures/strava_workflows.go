package fixtures

import (
	"time"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/google/uuid"
)

func StravaTime() time.Time { return time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC) }

func (factory *Factory) StravaScope() integration.Scope {
	return integration.Scope{
		OwnerID:      uuid.MustParse(factory.faker.UUID()),
		ConnectionID: uuid.MustParse(factory.faker.UUID()),
		CommandID:    uuid.MustParse(factory.faker.UUID()),
	}
}

func (factory *Factory) StravaCapture() integration.CaptureInput {
	return integration.CaptureInput{
		Scope: factory.StravaScope(), ActivityID: StravaActivityID,
	}
}

func (factory *Factory) StravaSync() integration.SyncInput {
	return integration.SyncInput{
		Scope: factory.StravaScope(), After: StravaTime().Add(-24 * time.Hour).Unix(),
		Before: StravaTime().Add(24 * time.Hour).Unix(), PageSize: integration.DefaultPageSize,
		NextPage: 1, PagesPerRun: integration.DefaultPagesPerRun,
	}
}

func (factory *Factory) StravaCredentials(scope integration.Scope) integration.Credentials {
	return integration.Credentials{
		OwnerID: scope.OwnerID, ConnectionID: scope.ConnectionID,
		AthleteID: StravaAthleteID, AccessToken: StravaAccessToken,
		ExpiresAt: StravaTime().Add(6 * time.Hour),
	}
}

func (factory *Factory) StravaSource(input integration.CaptureInput) integration.SourceReference {
	return integration.SourceReference{
		OwnerID: input.OwnerID, ConnectionID: input.ConnectionID, ProviderActivityID: input.ActivityID,
		SourceID: uuid.MustParse(factory.faker.UUID()), Revision: "synthetic-retained-revision",
	}
}
