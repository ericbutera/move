package segment

// ProcessingStatus is the outcome of matching a definition against saved history.
type ProcessingStatus string

const (
	ProcessingPending   ProcessingStatus = "pending"
	ProcessingReady     ProcessingStatus = "ready"
	ProcessingFailed    ProcessingStatus = "failed"
	ProcessingCancelled ProcessingStatus = "cancelled"
)
