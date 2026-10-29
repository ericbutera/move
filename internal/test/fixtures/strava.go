package fixtures

import (
	"bytes"
	"embed"
	"fmt"
	"io"
	"net/http"

	"github.com/samber/lo"
)

const (
	StravaRateLimitHeader = "X-Ratelimit-Limit"
	StravaRateUsageHeader = "X-Ratelimit-Usage"
)

type StravaFixture string

const StravaDailyLimited StravaFixture = "daily-rate-limited"

const (
	StravaManual         StravaFixture = "manual"
	StravaMissingStreams StravaFixture = "missing-streams"
)

const (
	StravaActivity            StravaFixture = "activity"
	StravaStreams             StravaFixture = "streams"
	StravaActivityList        StravaFixture = "activities"
	StravaAthlete             StravaFixture = "athlete"
	StravaAuthorization       StravaFixture = "authorization"
	StravaRefresh             StravaFixture = "refresh"
	StravaDeauthorization     StravaFixture = "deauthorization"
	StravaSubscription        StravaFixture = "subscription"
	StravaSubscriptions       StravaFixture = "subscriptions"
	StravaDeleted             StravaFixture = "deleted"
	StravaRateLimited         StravaFixture = "rate-limited"
	StravaOrigin                            = "https://strava.example.test"
	StravaCallback                          = "https://move.example.test/api/webhooks/strava"
	StravaActivityID          int64         = 9007199254740993
	StravaAthleteID           int64         = 7001
	StravaSubscriptionID      int64         = 41
	StravaAccessToken                       = "synthetic-access"
	StravaRefreshToken                      = "synthetic-refresh"
	StravaRotatedAccessToken                = "synthetic-access-rotated"
	StravaRotatedRefreshToken               = "synthetic-refresh-rotated"
	StravaClientID                          = "1234"
	StravaClientSecret                      = "synthetic-client-secret"
	StravaCode                              = "synthetic-authorization-code"
	StravaVerifyToken                       = "synthetic-verification"
)

//go:embed strava/*.json
var stravaData embed.FS

func StravaBody(fixture StravaFixture) []byte {
	if fixture == StravaDeleted {
		return nil
	}

	return lo.Must(stravaData.ReadFile("strava/" + string(fixture) + ".json"))
}

func StravaResponse(fixture StravaFixture) *http.Response {
	status := http.StatusOK
	headers := http.Header{"Content-Type": {"application/json"}}

	switch fixture {
	case StravaMissingStreams:
		status = http.StatusNotFound
	case StravaSubscription:
		status = http.StatusCreated
	case StravaDeleted:
		status = http.StatusNoContent
	case StravaRateLimited, StravaDailyLimited:
		status = http.StatusTooManyRequests

		headers.Set("Retry-After", "180")
		headers.Set(StravaRateLimitHeader, "200,2000")
		headers.Set(StravaRateUsageHeader, "200,350")

		if fixture == StravaDailyLimited {
			headers.Set(StravaRateUsageHeader, "100,2000")
		}
	default:
	}

	return &http.Response{
		StatusCode: status,
		Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Header:     headers,
		Body:       io.NopCloser(bytes.NewReader(StravaBody(fixture))),
	}
}
