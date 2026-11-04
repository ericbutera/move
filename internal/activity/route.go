package activity

const (
	MaxRouteDisplayPoints = 100000
	MaxRouteDisplayParts  = 1000
)

// Route contains separate saved GPS parts; it does not include observations or sensors.
type Route struct {
	Status            string      `json:"status"                       enum:"ready,empty,unavailable"`
	UnavailableReason string      `json:"unavailable_reason,omitempty" enum:"point_limit,part_limit"`
	Simplified        bool        `json:"simplified"`
	Parts             []RoutePart `json:"parts"                        nullable:"false"`
}

type RoutePart struct {
	Points []Coordinate `json:"points" nullable:"false"`
}

type Coordinate struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// NewRouteDisplay distinguishes absent GPS from a retained route that exceeds display bounds.
func NewRouteDisplay(partCount, pointCount int) Route {
	result := Route{Status: "ready", Parts: []RoutePart{}}

	switch {
	case partCount == 0:
		result.Status = "empty"
	case partCount > MaxRouteDisplayParts:
		result.Status, result.UnavailableReason = "unavailable", "part_limit"
	case pointCount > MaxRouteDisplayPoints:
		result.Status, result.UnavailableReason = "unavailable", "point_limit"
	}

	return result
}
