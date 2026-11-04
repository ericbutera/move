package recordings

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
)

func Source(row *ent.Recording) activity.Source { return fromHeader(row).Source }
