package importer_test

import (
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestImportWorkflowAwaitsMetadataPublication(t *testing.T) {
	factory := fixtures.New(fixtures.DefaultSeed)
	command := factory.ImportCommand()
	metadata := factory.ImportMetadata()
	expected := fixtures.ImportedResult(command)
	environment := helpers.ImportWorkflow(t)
	environment.OnActivity(importer.ExtractActivity, mock.Anything, command).Return(metadata, nil).Once()
	environment.OnActivity(importer.PublishActivity, mock.Anything,
		importer.Publication{Command: command, Metadata: metadata}).Return(expected, nil).Once()

	environment.ExecuteWorkflow(importer.Workflow, command)
	require.NoError(t, environment.GetWorkflowError())

	var result importer.Result
	require.NoError(t, environment.GetWorkflowResult(&result))
	assert.Equal(t, expected, result)
}
