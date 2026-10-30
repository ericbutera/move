package account

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"time"

	"github.com/ericbutera/move/internal/auth"
)

type Service struct {
	repository Repository
	gateway    Gateway
}

func NewService(repository Repository, gateway Gateway) *Service {
	return &Service{repository: repository, gateway: gateway}
}

func (service *Service) Status(ctx context.Context, owner auth.User) (Status, error) {
	current, err := service.repository.Current(ctx, owner)

	current.Available = service.gateway != nil

	return current, err
}

func (service *Service) Connect(ctx context.Context, owner auth.User, verifier string) (Launch, error) {
	if service.gateway == nil {
		return Launch{}, ErrUnavailable
	}

	var result Launch

	err := service.repository.WithOwner(ctx, owner, func(store AuthorizationStore) error {
		current, err := service.repository.Current(ctx, owner)
		if err != nil {
			return err
		}

		if current.Disconnecting {
			return ErrDisconnecting
		}

		if current.Connection != nil {
			return ErrConnected
		}

		state := rand.Text()

		launch, err := service.gateway.Connect(ctx, owner.PID, state)
		if err != nil {
			return err
		}

		if launch.AuthorizationID == "" || !launch.ExpiresAt.After(time.Now()) {
			return ErrGateway
		}

		result = launch

		return store.Save(ctx, Attempt{Launch: launch, StateHash: digest(state), BrowserHash: digest(verifier)})
	})

	return result, err
}

func (service *Service) Finish(ctx context.Context, owner auth.User, input Callback) (Connection, error) {
	if service.gateway == nil {
		return Connection{}, ErrUnavailable
	}

	var result Connection

	err := service.repository.WithOwner(ctx, owner, func(store AuthorizationStore) error {
		saved, err := store.Load(ctx)
		if err != nil {
			return err
		}

		attempt, found := saved.Get()
		if !found || !matches(attempt, input) {
			return ErrAuthorization
		}

		if attempt.Completed {
			return service.savedConnection(ctx, owner, &result)
		}

		if !attempt.ExpiresAt.After(time.Now()) {
			return ErrAuthorization
		}

		result, err = service.gateway.Finish(ctx, owner.PID, input)
		if err != nil {
			return err
		}

		if result.LinkID == [16]byte{} || result.ConnectionID == [16]byte{} ||
			result.AthleteID <= 0 || result.Generation <= 0 {
			return ErrGateway
		}

		return store.Connect(ctx, result)
	})

	return result, err
}

func (service *Service) savedConnection(ctx context.Context, owner auth.User, result *Connection) error {
	current, err := service.repository.Current(ctx, owner)
	if err != nil {
		return err
	}

	if current.Connection == nil {
		return ErrAuthorization
	}

	*result = *current.Connection

	return nil
}

func digest(value string) string {
	sum := sha256.Sum256([]byte(value))

	return hex.EncodeToString(sum[:])
}

func matches(attempt Attempt, input Callback) bool {
	return input.CompletionProof != "" && len(input.CompletionProof) <= 512 &&
		attempt.AuthorizationID == input.AuthorizationID &&
		subtle.ConstantTimeCompare([]byte(attempt.StateHash), []byte(digest(input.State))) == 1 &&
		subtle.ConstantTimeCompare([]byte(attempt.BrowserHash), []byte(digest(input.BrowserVerifier))) == 1
}
