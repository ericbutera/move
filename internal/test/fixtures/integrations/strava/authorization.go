package strava

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/integrations/strava/account"
	"github.com/google/uuid"
)

type AuthorizationFixture struct {
	User       auth.User
	Launch     account.Launch
	Input      account.Callback
	Connection account.Connection
	Attempt    account.Attempt
}

func Authorization(user auth.User, seed uint64) AuthorizationFixture {
	faker := gofakeit.New(seed)
	launch := account.Launch{
		AuthorizationID: faker.UUID(),
		StartURL:        "https://strava.example.test/oauth/strava/start?ticket=synthetic",
		ExpiresAt:       time.Now().Add(time.Minute),
	}
	input := account.Callback{
		AuthorizationID: launch.AuthorizationID, State: "synthetic-state",
		BrowserVerifier: strings.Repeat("ab", 32), CompletionProof: "synthetic-callback-only-proof",
	}

	return AuthorizationFixture{
		User: user, Launch: launch, Input: input,
		Connection: account.Connection{
			LinkID: uuid.MustParse(faker.UUID()), ConnectionID: uuid.MustParse(faker.UUID()),
			AthleteID: AthleteID, Generation: 3,
		},
		Attempt: account.Attempt{
			Launch: launch, StateHash: AuthorizationHash(input.State), BrowserHash: AuthorizationHash(input.BrowserVerifier),
		},
	}
}

func AuthorizationHash(value string) string {
	sum := sha256.Sum256([]byte(value))

	return hex.EncodeToString(sum[:])
}
