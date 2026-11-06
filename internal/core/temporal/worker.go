package temporal

import (
	"time"

	"go.temporal.io/sdk/contrib/sysinfo"
	"go.temporal.io/sdk/worker"
)

// WorkerOptions enables container-aware host resource reporting for every worker.
func WorkerOptions(shutdown time.Duration) worker.Options {
	return worker.Options{
		WorkerStopTimeout: shutdown,
		SysInfoProvider:   sysinfo.SysInfoProvider(),
	}
}
