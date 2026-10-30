package fixtures

import "github.com/ericbutera/move/internal/auth"

func (factory *Factory) AuthIdentity() auth.Identity {
	row := factory.User()

	return auth.Identity{Issuer: row.OidcIssuer, Subject: row.OidcSubject, Email: row.Email, Name: row.Name}
}

func (factory *Factory) AuthUser(id int, options ...UserOption) auth.User {
	row := factory.User(options...)

	return auth.User{
		ID: id, PID: row.Pid.String(), Email: row.Email, Name: row.Name,
		Verified: true, Disabled: row.Disabled,
	}
}

// AuthSession links a synthetic bearer identity to its persisted Move profile.
type AuthSession struct {
	Identity auth.Identity
	User     auth.User
}

func (factory *Factory) AuthSession() AuthSession {
	row := factory.User()

	return AuthSession{
		Identity: auth.Identity{Issuer: row.OidcIssuer, Subject: row.OidcSubject, Email: row.Email, Name: row.Name},
		User:     auth.User{ID: 1, PID: row.Pid.String(), Email: row.Email, Name: row.Name, Verified: true},
	}
}
