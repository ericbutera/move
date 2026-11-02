package recordings

import "github.com/ericbutera/move/internal/activity"

// Identify exposes publication identity rules to external unit tests.
func Identify(value activity.Recording) (activity.Reference, error) { return identify(value) }
