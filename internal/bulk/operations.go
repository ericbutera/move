package bulk

const (
	BeginActivity        = "bulk.begin.v1"
	ScanGarminActivity   = "bulk.garmin.inventory.v1"
	ScanStravaActivity   = "bulk.strava.inventory.v1"
	PageActivity         = "bulk.pending.v1"
	RetainGarminActivity = "bulk.garmin.retain.v1"
	RetainStravaActivity = "bulk.strava.retain.v1"
	SaveActivity         = "bulk.save-outcome.v1"
	FinishActivity       = "bulk.finish.v1"
)

type Page struct {
	Progress Progress
	Items    []Item
}
