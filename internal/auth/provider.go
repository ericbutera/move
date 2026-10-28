package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/golang-jwt/jwt/v5"
	"github.com/samber/lo"
)

var ErrInvalidTokenSettings = errors.New("OIDC issuer, audience and API scope are required")

type TokenConfig struct {
	IssuerURL     string
	Audience      string
	RequiredScope string
	Timeout       time.Duration
}

func (settings TokenConfig) Validate() error {
	if settings.IssuerURL == "" || settings.Audience == "" || settings.RequiredScope == "" {
		return ErrInvalidTokenSettings
	}

	return nil
}

type TokenVerifier struct {
	keys     keyfunc.Keyfunc
	issuer   string
	audience string
	scope    string
}

type accessClaims struct {
	jwt.RegisteredClaims

	Scope         string `json:"scope"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Username      string `json:"preferred_username"`
}

func NewTokenVerifier(ctx context.Context, settings TokenConfig) *TokenVerifier {
	lo.Must0(settings.Validate())
	client := &http.Client{Timeout: settings.Timeout}
	provider := lo.Must(oidc.NewProvider(oidc.ClientContext(ctx, client), settings.IssuerURL))

	var metadata struct {
		JWKSURL string `json:"jwks_uri"`
	}
	lo.Must0(provider.Claims(&metadata))
	keys := lo.Must(keyfunc.NewDefaultOverrideCtx(ctx, []string{metadata.JWKSURL},
		keyfunc.Override{Client: client, HTTPTimeout: settings.Timeout},
	))

	return &TokenVerifier{
		keys: keys, issuer: settings.IssuerURL, audience: settings.Audience, scope: settings.RequiredScope,
	}
}

func (verifier *TokenVerifier) Verify(ctx context.Context, raw string) (Identity, error) {
	claims := &accessClaims{}

	_, err := jwt.ParseWithClaims(raw, claims, verifier.keys.KeyfuncCtx(ctx),
		jwt.WithIssuer(verifier.issuer), jwt.WithAudience(verifier.audience), jwt.WithExpirationRequired(),
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}))
	if err != nil {
		return Identity{}, ErrUnauthenticated
	}

	if claims.Subject == "" || !claims.EmailVerified || claims.Email == "" ||
		!lo.Contains(strings.Fields(claims.Scope), verifier.scope) {
		return Identity{}, ErrUnauthenticated
	}

	return Identity{
		Issuer: claims.Issuer, Subject: claims.Subject, Email: claims.Email,
		Name: lo.CoalesceOrEmpty(claims.Name, claims.Username, claims.Email),
	}, nil
}
