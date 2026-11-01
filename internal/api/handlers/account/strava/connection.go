// Package strava handles the authenticated account connection to Strava.
package strava

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/api/identity"
	sharedmodels "github.com/ericbutera/move/internal/api/models"
	models "github.com/ericbutera/move/internal/api/models/strava"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/integrations/strava/account"
)

func (handler *Handler) Status(
	ctx context.Context, user identity.Principal, _ *sharedmodels.EmptyRequest,
) (*models.ConnectionStatusResponse, error) {
	value, err := handler.service.Status(ctx, user.Profile)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ConnectionStatusResponse{
		CacheControl: "no-store", Body: models.NewConnectionStatus(value),
	}, nil
}

func (handler *Handler) Connect(
	ctx context.Context, user identity.Principal, _ *sharedmodels.EmptyRequest,
) (*models.ConnectResponse, error) {
	verifier := rand.Text()

	launch, err := handler.service.Connect(ctx, user.Profile, verifier)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ConnectResponse{
		CacheControl: "no-store", SetCookie: models.BrowserCookie(verifier, launch.ExpiresAt),
		Body: models.ConnectURL{URL: launch.StartURL},
	}, nil
}

func (handler *Handler) Callback(
	ctx context.Context, user identity.Principal, input *models.CallbackRequest,
) (*models.ReturnToAccount, error) {
	_, err := handler.service.Finish(ctx, user.Profile, account.Callback{
		AuthorizationID: input.AuthorizationID, State: input.State,
		BrowserVerifier: input.BrowserVerifier, CompletionProof: input.CompletionProof,
	})

	location := "/account"
	if err != nil {
		location += "?strava=error"
	}

	return &models.ReturnToAccount{
		Location: location, CacheControl: "no-store", ReferrerPolicy: "no-referrer",
		SetCookie: models.BrowserCookie("", time.Unix(1, 0)),
	}, nil
}

func (handler *Handler) Disconnect(
	ctx context.Context, user identity.Principal, _ *sharedmodels.EmptyRequest,
) (*models.DisconnectResponse, error) {
	if err := handler.service.Disconnect(ctx, user.Profile); err != nil {
		return nil, problem.From(err)
	}

	return &models.DisconnectResponse{CacheControl: "no-store"}, nil
}

type Service interface {
	Status(context.Context, auth.User) (account.Status, error)
	Connect(context.Context, auth.User, string) (account.Launch, error)
	Finish(context.Context, auth.User, account.Callback) (account.Connection, error)
	Disconnect(context.Context, auth.User) error
}

type Handler struct {
	service Service
	api     huma.API
}

func New(service Service, contract huma.API) *Handler {
	return &Handler{service: service, api: contract}
}

func (handler *Handler) RequireAvailable(ctx huma.Context, next func(huma.Context)) {
	if handler.service == nil {
		problem.Write(handler.api, ctx, account.ErrUnavailable)

		return
	}

	next(ctx)
}
