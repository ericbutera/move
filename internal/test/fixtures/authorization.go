package fixtures

import (
	"strings"
	"time"

	"github.com/ericbutera/move/internal/account"
	"github.com/google/uuid"
)

func AuthorizationVerifier() string { return strings.Repeat("ab", 32) }

func (factory *Factory) AuthorizationLaunch() account.Launch {
	return account.Launch{
		AuthorizationID: factory.faker.UUID(),
		StartURL:        "https://gateway.example.test/oauth/strava/start?ticket=synthetic",
		ExpiresAt:       time.Now().Add(time.Minute),
	}
}

func (factory *Factory) AuthorizationConnection() account.Connection {
	return account.Connection{
		LinkID:       uuid.MustParse(factory.faker.UUID()),
		ConnectionID: uuid.MustParse(factory.faker.UUID()), AthleteID: StravaAthleteID, Generation: 3,
	}
}

func ConnectionCallback(launch account.Launch, state string) account.Callback {
	return account.Callback{
		AuthorizationID: launch.AuthorizationID, State: state,
		BrowserVerifier: AuthorizationVerifier(), CompletionProof: "synthetic-callback-only-proof",
	}
}
