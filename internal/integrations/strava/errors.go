package strava

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.temporal.io/sdk/temporal"
)

const (
	invalidInput     = "StravaInvalidInput"
	invalidSource    = "StravaInvalidSource"
	unavailable      = "StravaUnavailable"
	rejected         = "StravaRejected"
	rateLimited      = "StravaRateLimited"
	rateLimitHeader  = "X-Ratelimit-Limit"
	rateUsageHeader  = "X-Ratelimit-Usage"
	readLimitHeader  = "X-Readratelimit-Limit"
	readUsageHeader  = "X-Readratelimit-Usage"
	retryAfterHeader = "Retry-After"
)

func terminal(message, category string) error {
	return temporal.NewNonRetryableApplicationError(message, category, nil)
}

func providerError(status int, headers http.Header, now time.Time) error {
	if status == http.StatusTooManyRequests {
		return temporal.NewApplicationErrorWithOptions("Strava request rate limited", rateLimited,
			temporal.ApplicationErrorOptions{NextRetryDelay: retryDelay(headers, now)})
	}

	if status >= http.StatusBadRequest && status < http.StatusInternalServerError {
		return terminal("Strava rejected the request", rejected)
	}

	return temporal.NewApplicationError("Strava request unavailable", unavailable)
}

func retryDelay(headers http.Header, now time.Time) time.Duration {
	delay := 15 * time.Minute
	if seconds, err := strconv.Atoi(headers.Get(retryAfterHeader)); err == nil && seconds > 0 {
		delay = time.Duration(seconds) * time.Second
	} else if at, parseErr := http.ParseTime(headers.Get(retryAfterHeader)); parseErr == nil && at.After(now) {
		delay = at.Sub(now)
	}

	for _, names := range [][2]string{{rateLimitHeader, rateUsageHeader}, {readLimitHeader, readUsageHeader}} {
		if dailyExhausted(headers.Get(names[0]), headers.Get(names[1])) {
			utc := now.UTC()
			midnight := time.Date(utc.Year(), utc.Month(), utc.Day()+1, 0, 0, 0, 0, time.UTC)
			delay = max(delay, midnight.Sub(now))
		}
	}

	return delay
}

func dailyExhausted(limitHeader, usageHeader string) bool {
	limits := strings.Split(limitHeader, ",")

	usages := strings.Split(usageHeader, ",")
	if len(limits) != 2 || len(usages) != 2 {
		return false
	}

	limit, limitErr := strconv.Atoi(strings.TrimSpace(limits[1]))
	usage, usageErr := strconv.Atoi(strings.TrimSpace(usages[1]))

	return limitErr == nil && usageErr == nil && limit > 0 && usage >= limit
}
