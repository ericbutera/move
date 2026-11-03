package activity

// Type distinguishes a training activity from a race without changing its sport.
type Type string

const (
	Training Type = "training"
	Race     Type = "race"
)
