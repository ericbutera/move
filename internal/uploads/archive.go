package uploads

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"io"
	"path"
	"strconv"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	garmin "github.com/ericbutera/move/internal/integrations/garmin/workflows"
	strava "github.com/ericbutera/move/internal/integrations/strava/workflows"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
)

var ErrUnsupportedArchive = errors.New("choose a Garmin or Strava ZIP export")

// ArchiveSummary is public progress without worker-owned original/report references.
type ArchiveSummary struct {
	Total     int                     `json:"total"`
	Processed int                     `json:"processed"`
	Failed    int                     `json:"failed"`
	Skipped   int                     `json:"skipped"`
	Errors    []activity.ArchiveError `json:"errors"    nullable:"false"`
}

type ArchiveStatus struct {
	ID       string            `json:"id"`
	Provider activity.Provider `json:"provider"          enum:"garmin,strava"`
	Filename string            `json:"filename"`
	Status   string            `json:"status"            enum:"running,completed,partial,failed,cancelled,retained"`
	Summary  *ArchiveSummary   `json:"summary,omitempty"`
	Message  string            `json:"message,omitempty"`
}

// UploadArchive streams a retained original before starting its provider-specific import.
func (service *Service) UploadArchive(ctx context.Context, owner uuid.UUID, filename string,
	provider activity.Provider, reader io.Reader,
) (ArchiveStatus, error) {
	if !strings.EqualFold(path.Ext(filename), activity.ExtensionZIP) || !validProvider(provider) {
		return ArchiveStatus{}, ErrUnsupportedArchive
	}

	var prefix [4]byte
	if _, err := io.ReadFull(reader, prefix[:]); err != nil ||
		(!bytes.Equal(prefix[:], []byte{'P', 'K', 3, 4}) && !bytes.Equal(prefix[:], []byte{'P', 'K', 5, 6})) {
		return ArchiveStatus{}, ErrUnsupportedArchive
	}

	source, err := service.bucket.WriteArchive(ctx, owner, filename, io.MultiReader(bytes.NewReader(prefix[:]), reader))
	if err != nil {
		return ArchiveStatus{}, err
	}

	return service.startArchive(ctx, source, provider, enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY)
}

func validProvider(provider activity.Provider) bool {
	return provider == activity.ProviderGarmin || provider == activity.ProviderStrava
}

func archiveID(provider activity.Provider, hash string) string {
	return strings.Join([]string{
		string(provider), hash, strconv.Itoa(activity.ParserVersion), strconv.Itoa(activity.SchemaVersion),
	}, "-")
}

func archiveWorkflowID(owner uuid.UUID, id string) string {
	return "upload.bulk." + owner.String() + "." + id
}

func (service *Service) startArchive(ctx context.Context, source activity.Import, provider activity.Provider,
	reuse enums.WorkflowIdReusePolicy,
) (ArchiveStatus, error) {
	id := archiveID(provider, source.SHA256)

	target := strava.BulkUploadWorkflow
	if provider == activity.ProviderGarmin {
		target = garmin.BulkUploadWorkflow
	}

	_, err := service.temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID: archiveWorkflowID(source.UserID, id), TaskQueue: workflows.TaskQueue,
		WorkflowIDReusePolicy: reuse,
	}, workflows.BulkUploadWorkflow, source, target)

	if _, ok := errors.AsType[*serviceerror.WorkflowExecutionAlreadyStarted](err); ok {
		err = nil
	}

	return ArchiveStatus{ID: id, Provider: provider, Filename: source.OriginalFilename, Status: "running"}, err
}

func parseArchiveID(id string) (activity.Provider, string, error) {
	parts := strings.Split(id, "-")
	if len(parts) != 4 || !validProvider(activity.Provider(parts[0])) {
		return "", "", activity.ErrNotFound
	}

	hash, err := hex.DecodeString(parts[1])
	if err != nil || len(hash) != 32 {
		return "", "", activity.ErrNotFound
	}

	for _, version := range parts[2:] {
		value, err := strconv.Atoi(version)
		if err != nil || value < 1 {
			return "", "", activity.ErrNotFound
		}
	}

	return activity.Provider(parts[0]), parts[1], nil
}

// RetryArchive explicitly starts a full pass from the retained ZIP. Automatic
// worker recovery stays in the current execution and restores its checkpoints.
func (service *Service) RetryArchive(ctx context.Context, owner uuid.UUID, id string) (ArchiveStatus, error) {
	provider, hash, err := parseArchiveID(id)
	if err != nil {
		return ArchiveStatus{}, err
	}

	source, err := service.bucket.ArchiveSource(ctx, owner, hash)
	if err != nil {
		return ArchiveStatus{}, err
	}

	return service.startArchive(ctx, source, provider, enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE)
}
