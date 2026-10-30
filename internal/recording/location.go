// Package recording extracts only publication metadata from retained recordings.
package recording

import (
	"math"
	"strings"

	geodecode "github.com/sdwillbrand/GeoDecode"
)

type Locator interface{ Locate(float64, float64) string }

type OfflineLocator struct{ geocoder *geodecode.RGeocoder }

func NewOfflineLocator() *OfflineLocator {
	return &OfflineLocator{geocoder: geodecode.GetRGeocoder(false)}
}

func (locator *OfflineLocator) Locate(latitude, longitude float64) string {
	if !validPoint(latitude, longitude) {
		return ""
	}

	records := locator.geocoder.Query([2]float64{latitude, longitude})
	if len(records) == 0 {
		return ""
	}

	record := records[0]

	city := strings.TrimSpace(record.City)
	if city == "" {
		return ""
	}

	for _, part := range []string{record.Admin1, record.CC} {
		part = strings.TrimSpace(part)
		if part != "" && !strings.EqualFold(part, city) {
			return city + ", " + part
		}
	}

	return city
}

func validPoint(lat, lon float64) bool {
	finite := !math.IsNaN(lat) && !math.IsNaN(lon) && !math.IsInf(lat, 0) && !math.IsInf(lon, 0)

	return finite && lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}
