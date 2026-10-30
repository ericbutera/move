// Package tcx defines the Training Center Database v2 recording vocabulary.
package tcx

// Sport is the Sport_t token from Garmin's TrainingCenterDatabasev2.xsd.
// https://www8.garmin.com/xmlschemas/TrainingCenterDatabasev2.xsd
type Sport string

const (
	Running Sport = "Running"
	Biking  Sport = "Biking"
	Other   Sport = "Other"
)
