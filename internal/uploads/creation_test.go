package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	uploadhelpers "github.com/ericbutera/move/internal/test/helpers/upload"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestUploadCreationReservesAnOwnerScopedImport(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	reserved := setup.ExpectUploadCreation()
	created, _ := setup.Service.CreateUpload(t.Context(), setup.Fixture.Source.OwnerID, setup.Fixture.Source.Filename)
	assert.Equal(t, activities.NewCommand(setup.Fixture.Source.OwnerID, uuid.MustParse(created.ID), false), *reserved)
}

func TestUploadCreationBindsTheAcceptedFileToItsOwner(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	setup.ExpectUploadCreation()
	created, _ := setup.Service.CreateUpload(t.Context(), setup.Fixture.Source.OwnerID, setup.Fixture.Source.Filename)
	assert.Equal(t, setup.Fixture.Source.OwnerID.String(), created.MetaData["owner"])
}
