// Package auth validates access tokens and owns issuer-scoped Move profiles.
package auth

import (
	"context"
	"errors"
)

var (
	ErrAccessDenied    = errors.New("account access is disabled")
	ErrUnauthenticated = errors.New("valid access token required")
)

type User struct {
	UnitSystem string `json:"unit_system"`
	ID         int    `json:"-"`
	PID        string `json:"pid"`
	Email      string `json:"email"`
	Name       string `json:"name"`
	IsAdmin    bool   `json:"is_admin"`
	Verified   bool   `json:"verified"`
	Disabled   bool   `json:"-"`
}

type Identity struct{ Issuer, Subject, Email, Name string }

type Verifier interface {
	Verify(context.Context, string) (Identity, error)
}
type Users interface {
	Resolve(context.Context, Identity) (User, error)
	Find(context.Context, Identity) (User, error)
}
