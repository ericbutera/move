package activities

// Temporal identifiers remain stable for existing workflow histories.
const (
	ExtractMetadataActivity  = "recording.extract-metadata"
	SaveActivityName         = "activity.publish-metadata"
	InvalidActivityErrorType = "invalid_recording"
)

type SaveActivityInput struct {
	Command  Command
	Metadata Metadata
}
