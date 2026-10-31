package fixtures

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/auth"
)

type AuthorizationFixture struct {
	Owner      auth.User
	Launch     account.Launch
	Input      account.Callback
	Connection account.Connection
	Attempt    account.Attempt
}

func (factory *Factory) Authorization() AuthorizationFixture {
	launch := factory.AuthorizationLaunch()
	input := ConnectionCallback(launch, "synthetic-state")

	return AuthorizationFixture{
		Owner: factory.AuthUser(1), Launch: launch, Input: input,
		Connection: factory.AuthorizationConnection(),
		Attempt: account.Attempt{
			Launch: launch, StateHash: AuthorizationHash(input.State), BrowserHash: AuthorizationHash(input.BrowserVerifier),
		},
	}
}

func AuthorizationHash(value string) string {
	sum := sha256.Sum256([]byte(value))

	return hex.EncodeToString(sum[:])
}
