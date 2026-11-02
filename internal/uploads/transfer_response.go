package uploads

import (
	"net/http"
	"net/url"
)

// Use relative upload URLs so a proxy's internal host never replaces the public
// API endpoint used by the tus client. ResponseController can still unwrap this.
type transferResponse struct{ http.ResponseWriter }

func (response transferResponse) Unwrap() http.ResponseWriter { return response.ResponseWriter }

func (response transferResponse) WriteHeader(status int) {
	if location := response.Header().Get("Location"); location != "" {
		if parsed, err := url.Parse(location); err == nil {
			response.Header().Set("Location", parsed.RequestURI())
		}
	}

	response.ResponseWriter.WriteHeader(status)
}
