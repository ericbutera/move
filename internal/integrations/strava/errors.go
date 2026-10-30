package strava

import "go.temporal.io/sdk/temporal"

const (
	invalidInput  = "StravaInvalidInput"
	invalidSource = "StravaInvalidSource"
)

func terminal(message, category string) error {
	return temporal.NewNonRetryableApplicationError(message, category, nil)
}
