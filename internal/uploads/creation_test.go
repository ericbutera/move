package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	uploadhelpers "github.com/ericbutera/move/internal/test/helpers/upload"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestUploadCreationReservesAnUserScopedImport(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	reserved := setup.ExpectUploadCreation()
	created, _ := setup.Service.CreateUpload(t.Context(), setup.Fixture.File.UserID, setup.Fixture.File.Filename)
	assert.Equal(t, activities.NewCommand(setup.Fixture.File.UserID, uuid.MustParse(created.ID), false), *reserved)
}

func TestUploadCreationBindsTheAcceptedFileToItsUser(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	setup.ExpectUploadCreation()
	created, _ := setup.Service.CreateUpload(t.Context(), setup.Fixture.File.UserID, setup.Fixture.File.Filename)
	assert.Equal(t, setup.Fixture.File.UserID.String(), created.MetaData["user"])
}
