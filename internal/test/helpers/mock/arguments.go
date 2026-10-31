package mock

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/mock"
)

func Result[T any](tb testing.TB, arguments mock.Arguments) T {
	tb.Helper()

	return Argument[T](arguments, 0)
}

func Argument[T any](arguments mock.Arguments, index int) T {
	value, ok := arguments.Get(index).(T)
	lo.Assert(ok, "mock argument must match its declared type")

	return value
}
