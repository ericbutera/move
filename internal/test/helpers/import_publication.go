package helpers

import (
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/stretchr/testify/require"
)

type publicationResult struct {
	Result importer.Result
	Err    error
}

// PublishConcurrently releases all calls together and joins them before asserting from the test goroutine.
func (setup *ImportRepositoryTest) PublishConcurrently(
	tb testing.TB, inputs ...importer.Publication,
) []importer.Result {
	tb.Helper()

	completed := make(chan publicationResult, len(inputs))
	start := make(chan struct{})
	ctx := tb.Context()

	for _, input := range inputs {
		go func() {
			<-start

			result, err := setup.Repository.Publish(ctx, input.Command, input.Metadata)
			completed <- publicationResult{Result: result, Err: err}
		}()
	}

	close(start)

	calls := make([]publicationResult, 0, len(inputs))
	for range inputs {
		calls = append(calls, <-completed)
	}

	results := make([]importer.Result, 0, len(calls))
	for _, call := range calls {
		require.NoError(tb, call.Err)
		results = append(results, call.Result)
	}

	return results
}
