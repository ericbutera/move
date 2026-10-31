// Package tcx defines the Training Center Database v2 activity vocabulary.
package tcx

import "github.com/ericbutera/move/internal/activitytypes"

// Sport is the Sport_t token from Garmin's TrainingCenterDatabasev2.xsd.
// https://www8.garmin.com/xmlschemas/TrainingCenterDatabasev2.xsd
type Sport string

const (
	Running Sport = "Running"
	Biking  Sport = "Biking"
	Other   Sport = "Other"
)

// ActivityType maps the TCX schema sport token to Move's canonical vocabulary.
func (sport Sport) ActivityType() activitytypes.Type {
	switch sport {
	case Running:
		return activitytypes.Run
	case Biking:
		return activitytypes.Bike
	default:
		return activitytypes.Unknown
	}
}
