package strava

import (
	"net/http"
	"time"
)

type ConnectURL struct {
	URL string `json:"url" format:"uri"`
}

type ConnectResponse struct {
	CacheControl string      `header:"Cache-Control" example:"no-store"`
	SetCookie    http.Cookie `header:"Set-Cookie"`
	Body         ConnectURL
}

type CallbackRequest struct {
	AuthorizationID string `query:"strava_authorization" format:"uuid"`
	State           string `query:"state"                maxLength:"512"`
	CompletionProof string `query:"completion_proof"     maxLength:"512"`
	BrowserVerifier string `cookie:"__Host-move-strava"`
}

type ReturnToAccount struct {
	Location       string      `header:"Location"`
	CacheControl   string      `header:"Cache-Control"   example:"no-store"`
	ReferrerPolicy string      `header:"Referrer-Policy" example:"no-referrer"`
	SetCookie      http.Cookie `header:"Set-Cookie"`
}

// BrowserCookie correlates the Strava return; the gateway access token authenticates the user.
func BrowserCookie(value string, expires time.Time) http.Cookie {
	// #nosec G124 -- OAuth returns require Lax; this is a browser challenge, not an authentication cookie.
	cookie := http.Cookie{
		Name: "__Host-move-strava", Value: value, Path: "/", Expires: expires,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	}
	if value == "" {
		cookie.MaxAge = -1
	}

	return cookie
}
