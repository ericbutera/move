package models

import "github.com/ericbutera/move/internal/auth"

type Profile struct {
	UnitSystem string `json:"unit_system" enum:"metric,imperial,mixed"                   doc:"Preferred display units."`
	PID        string `json:"pid"         example:"00000000-0000-4000-8000-000000000002" format:"uuid"`
	Email      string `json:"email"       example:"rider@example.test"                   doc:"Verified identity email."`
	Name       string `json:"name"        example:"Alex Rider"                           doc:"Display name."`
	IsAdmin    bool   `json:"is_admin"    example:"false"                                doc:"Administrator access."`
	Verified   bool   `json:"verified"    example:"true"                                 doc:"Email verification flag."`
}

type ProfileResponse struct {
	CacheControl string `header:"Cache-Control" example:"no-store"`
	Body         Profile
}

type NullableProfile struct {
	Profile

	_ struct{} `nullable:"true"`
}

type CurrentProfileResponse struct {
	CacheControl string `header:"Cache-Control" example:"no-store"`
	Body         *NullableProfile
}

func NewProfile(user auth.User) Profile {
	units := user.UnitSystem
	if units == "" {
		units = "imperial"
	}

	return Profile{
		UnitSystem: units, PID: user.PID, Email: user.Email, Name: user.Name,
		IsAdmin: user.IsAdmin, Verified: user.Verified,
	}
}
