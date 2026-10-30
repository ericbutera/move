package models_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPageRequestSuppliesSharedNumericParams(t *testing.T) {
	request := models.PageRequest{Page: 2, PerPage: 25}
	assert.Equal(t, pagination.New(2, 25), request.Params())
}

func TestCursorRequestResolvesAnOpaqueContinuation(t *testing.T) {
	key := fixtures.PageCursor{ID: 3}
	token, err := pagination.EncodeCursor(key)
	require.NoError(t, err)

	request := models.CursorRequest[fixtures.PageCursor]{Cursor: token, PerPage: 25}
	require.Empty(t, request.Resolve(nil))
	assert.Equal(t, pagination.CursorParams[fixtures.PageCursor]{After: &key, PerPage: 25}, request.Params())
}

func TestCursorRequestStartsWithoutAContinuation(t *testing.T) {
	request := models.CursorRequest[fixtures.PageCursor]{PerPage: 50}
	require.Empty(t, request.Resolve(nil))
	assert.Equal(t, pagination.CursorParams[fixtures.PageCursor]{PerPage: 50}, request.Params())
}
