//go:build integration

package segments_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/segments"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestCatalogIsSharedAndStarsAndManagementBelongToEachRider(t *testing.T) {
	t.Parallel()

	client := teststorage.Client(t)
	creator, rider := teststorage.User(t, client), teststorage.User(t, client)
	repository := segments.New(client)
	saved, err := repository.Create(t.Context(), creator, segmentDefinition(t))
	require.NoError(t, err)

	star := models.SegmentStarRequest{ID: saved.ID}
	star.Body.Starred = true

	_, err = repository.SetStar(t.Context(), rider, star)
	require.NoError(t, err)

	for _, test := range []struct {
		name      string
		isCreator bool
	}{
		{name: "creator", isCreator: true},
		{name: "another rider"},
	} {
		t.Run(test.name, func(t *testing.T) {
			viewer := rider
			if test.isCreator {
				viewer = creator
			}

			page, err := repository.FindPage(t.Context(), viewer, models.SegmentListRequest{Limit: 25})
			require.NoError(t, err)
			require.Len(t, page, 1)
			require.Equal(t, saved.ID, page[0].ID)
			require.Equal(t, test.isCreator, *page[0].CanManage)
			require.Equal(t, !test.isCreator, page[0].Starred)
		})
	}
}
