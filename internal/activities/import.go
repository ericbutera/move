package activities

// DecideImport ignores duplicates without replacing the saved activity.
func DecideImport(command Command, duplicates []Duplicate) Result {
	result := Result{Status: Ignored, Duplicates: duplicates}
	if len(duplicates) == 0 {
		result.Status = Imported
		result.ActivityID = &command.ID
	}

	return result
}
