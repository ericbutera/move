package importer

// DecidePublication applies duplicate permission without performing persistence.
func DecidePublication(command Command, duplicates []Duplicate) Result {
	result := Result{Command: command, Status: RejectedDuplicate, Duplicates: duplicates}
	if len(duplicates) == 0 || command.AllowDuplicates {
		result.Status = Imported
		result.ActivityID = &command.ID
	}

	return result
}
