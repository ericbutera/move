package strava

import (
	"bytes"
	"path"
	"testing"

	"github.com/ericbutera/move/internal/activities"
	consumer "github.com/ericbutera/move/internal/integrations/strava/activities"
	"github.com/ericbutera/move/internal/integrations/strava/worker"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	fixtures "github.com/ericbutera/move/internal/test/fixtures/integrations/strava"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/samber/mo"
	"github.com/stretchr/testify/mock"
)

type ProcessorTest struct {
	Processor *worker.Processor
	Input     workflows.ImportInput
	Expected  activities.ImportInput
}

func NewProcessorTest(tb testing.TB) *ProcessorTest {
	tb.Helper()

	incoming := fixtures.New(fixtures.DefaultSeed).Delivery()
	receipt := consumer.NewReceipt(incoming)
	input := workflows.ImportInput{UserID: incoming.UserID, DeliveryID: incoming.ID}
	file := activities.NewActivityFile(incoming.UserID, "original.json", fixtures.ActivityBytes(false))
	file.ObjectKey = path.Join(file.UserID.String(), "2021", file.SHA256)
	command := activities.Command{ID: receipt.ID, UserID: file.UserID, ActivityFileID: file.ID}

	repository := NewReceiptRepositoryMock(tb)
	repository.On("Find", mock.Anything, input.DeliveryID).Return(mo.Some(receipt), nil).Once()
	repository.On("CheckConnection", mock.Anything, mock.Anything).Return(nil).Once()

	imports := helpers.NewImportRepositoryMock(tb)
	imports.On("CreateImport", mock.Anything, command).Return(nil).Once()

	files := NewActivityFilesMock(tb)
	content := bytes.NewReader(fixtures.ActivityBytes(false))
	files.On("Open", mock.Anything, incoming.UserID, incoming.Files.GetActivity()).
		Return(content, nil).Once()
	files.On("PutReader", mock.Anything, mock.Anything, content).Return(file, nil).Once()

	return &ProcessorTest{
		Input: input, Expected: activities.ImportInput{Command: command, ActivityFile: file},
		Processor: worker.NewProcessor(repository, imports, files, files, fixtures.AppID),
	}
}
