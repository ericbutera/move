package activitytypes_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/assert"
)

func TestFITContractSportMapping(t *testing.T) {
	for _, example := range fixtures.FITMappings() {
		t.Run(example.Name, func(t *testing.T) {
			assert.Equal(t, example.Expected, activitytypes.FromFIT(example.Sport, example.SubSport))
		})
	}
}

func TestTCXSchemaSportMapping(t *testing.T) {
	for _, example := range fixtures.TCXMappings() {
		t.Run(string(example.Sport), func(t *testing.T) {
			assert.Equal(t, example.Expected, activitytypes.FromTCX(example.Sport))
		})
	}
}
