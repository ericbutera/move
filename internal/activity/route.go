package activity

// Route contains separate saved GPS parts; it does not include observations or sensors.
type Route struct {
	Parts []RoutePart `json:"parts" nullable:"false"`
}

type RoutePart struct {
	Points []Coordinate `json:"points" nullable:"false"`
}

type Coordinate struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
