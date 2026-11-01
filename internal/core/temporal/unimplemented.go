package temporal

import "go.temporal.io/sdk/temporal"

func Unimplemented() error {
	return temporal.NewNonRetryableApplicationError("unimplemented", "unimplemented", nil)
}
