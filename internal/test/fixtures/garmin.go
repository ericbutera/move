package fixtures

import (
	"embed"
	"encoding/json"

	"github.com/ericbutera/move/internal/activitytypes"
	garmin "github.com/ericbutera/move/internal/integrations/garmin/activitytype"
	"github.com/samber/lo"
)

//go:embed garmin/activity-types.json
var garminTypeData embed.FS

type GarminActivityMapping struct {
	ProviderType garmin.Type        `json:"provider_type"`
	MoveType     activitytypes.Type `json:"move_type"`
}

// GarminActivityMappings contains only observed enum values and synthetic mapping expectations.
func GarminActivityMappings() []GarminActivityMapping {
	var values []GarminActivityMapping
	lo.Must0(json.Unmarshal(lo.Must(garminTypeData.ReadFile("garmin/activity-types.json")), &values))

	return values
}
