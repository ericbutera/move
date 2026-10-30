package api

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/models/strava"
)

func (handler *accountHandler) status(
	ctx context.Context, _ *models.EmptyRequest,
) (*strava.ConnectionStatusResponse, error) {
	owner, err := handler.owner(ctx)
	if err != nil {
		return nil, problem(err)
	}

	value, err := handler.service.Status(ctx, owner)
	if err != nil {
		return nil, problem(err)
	}

	return &strava.ConnectionStatusResponse{
		CacheControl: "no-store", Body: strava.NewConnectionStatus(value),
	}, nil
}

func (handler *accountHandler) connect(
	ctx context.Context, _ *models.EmptyRequest,
) (*strava.ConnectResponse, error) {
	owner, err := handler.owner(ctx)
	if err != nil {
		return nil, problem(err)
	}

	verifier := rand.Text()

	launch, err := handler.service.Connect(ctx, owner, verifier)
	if err != nil {
		return nil, problem(err)
	}

	return &strava.ConnectResponse{
		CacheControl: "no-store", SetCookie: strava.BrowserCookie(verifier, launch.ExpiresAt),
		Body: strava.ConnectURL{URL: launch.StartURL},
	}, nil
}

func (handler *accountHandler) callback(
	ctx context.Context, input *strava.CallbackRequest,
) (*strava.ReturnToAccount, error) {
	owner, err := handler.owner(ctx)
	if err != nil {
		return nil, problem(err)
	}

	_, err = handler.service.Finish(ctx, owner, account.Callback{
		AuthorizationID: input.AuthorizationID, State: input.State,
		BrowserVerifier: input.BrowserVerifier, CompletionProof: input.CompletionProof,
	})

	location := "/account"
	if err != nil {
		location += "?strava=error"
	}

	return &strava.ReturnToAccount{
		Location: location, CacheControl: "no-store", ReferrerPolicy: "no-referrer",
		SetCookie: strava.BrowserCookie("", time.Unix(1, 0)),
	}, nil
}

func (handler *accountHandler) disconnect(
	ctx context.Context, _ *models.EmptyRequest,
) (*strava.DisconnectResponse, error) {
	owner, err := handler.owner(ctx)
	if err != nil {
		return nil, problem(err)
	}

	if err := handler.service.Disconnect(ctx, owner); err != nil {
		return nil, problem(err)
	}

	return &strava.DisconnectResponse{CacheControl: "no-store"}, nil
}
