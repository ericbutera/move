package models

// UpdatePreferencesRequest changes presentation only; it never rebuilds activity data.
type UpdatePreferencesRequest struct {
	Body struct {
		UnitSystem string `json:"unit_system" enum:"metric,imperial,mixed"`
	}
}
