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
