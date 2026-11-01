package activities

const (
	ParseActivityFileActivity = "activity.parse-file"
	SaveActivityName          = "activity.save"
	FailImportActivity        = "activity.fail-import"
	InvalidActivityErrorType  = "invalid_activity_file"
)

// SaveActivityInput saves the ParsedActivity produced by ActivityFile parsing.
type SaveActivityInput struct {
	Command        Command        `json:"command"`
	ParsedActivity ParsedActivity `json:"parsed_activity"`
}
