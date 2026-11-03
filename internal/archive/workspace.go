package archive

import (
	"archive/zip"
	"context"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"golang.org/x/sys/unix"
)

var ErrDirectoryRequired = errors.New("ARCHIVE_DIRECTORY is required")

// workspacePath derives a deletion-safe path without accepting a caller-supplied filesystem path.
func (extractor *Extractor) workspacePath(source activity.Import, workspace activity.ArchiveWorkspace) (string, error) {
	if extractor.directory == "" {
		return "", ErrDirectoryRequired
	}

	if source.UserID == uuid.Nil || !digest(source.SHA256) || !digest(workspace.ID) {
		return "", activity.ErrInvalidReference
	}

	return filepath.Join(extractor.directory, "v1", source.UserID.String(), source.SHA256, workspace.ID), nil
}

func digest(value string) bool {
	data, err := hex.DecodeString(value)

	return err == nil && len(data) == 32
}

// Prepare builds privately and publishes a complete immutable directory once.
// Each workflow owns its workspace; Activity retries reuse only that workspace.
func (extractor *Extractor) Prepare(ctx context.Context, source activity.Import,
	workspace activity.ArchiveWorkspace, nested func(string) bool,
) (resultErr error) {
	directory, err := extractor.workspacePath(source, workspace)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}

	unlock, err := lockWorkspace(ctx, directory)
	if err != nil {
		return err
	}

	defer func() { resultErr = errors.Join(resultErr, unlock()) }()

	ready := filepath.Join(directory, "ready")
	if info, err := os.Stat(ready); err == nil && info.IsDir() {
		return ctx.Err()
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	if err := removeInterruptedAttempts(directory); err != nil {
		return err
	}

	staging, err := os.MkdirTemp(directory, ".building-")
	if err != nil {
		return err
	}

	defer func() { resultErr = errors.Join(resultErr, os.RemoveAll(staging)) }()

	files := filepath.Join(staging, "files")
	if err := extractor.extractSource(ctx, source, files, nested); err != nil {
		return err
	}

	if _, err := OpenTree(ctx, files); err != nil {
		return err
	}

	return os.Rename(files, ready)
}

func (extractor *Extractor) extractSource(ctx context.Context, source activity.Import,
	directory string, nested func(string) bool,
) (resultErr error) {
	original, err := extractor.objects.OpenArchive(ctx, source, filepath.Dir(directory))
	if err != nil {
		return err
	}

	defer func() { resultErr = errors.Join(resultErr, original.Close()) }()

	reader, err := zip.NewReader(original, original.Size)
	if err != nil {
		return Invalid("cannot open ZIP")
	}

	unpacker := unpacker{scratch: filepath.Dir(directory), nested: nested}

	return unpacker.extract(ctx, reader, directory, true)
}

// Cleanup removes this execution's extracted directory and interrupted preparation attempts only.
// It never removes the retained ZIP, retained native originals or another execution's workspace.
func (extractor *Extractor) Cleanup(ctx context.Context, source activity.Import,
	workspace activity.ArchiveWorkspace,
) (resultErr error) {
	directory, err := extractor.workspacePath(source, workspace)
	if err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	unlock, err := lockWorkspace(ctx, directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	defer func() { resultErr = errors.Join(resultErr, unlock()) }()

	return os.RemoveAll(directory)
}

// A kernel-released lock serializes retries and cleanup for this one workspace.
// Waiting attempts never recreate the directory after acquiring the lock.
func lockWorkspace(ctx context.Context, directory string) (func() error, error) {
	file, err := os.OpenFile(filepath.Join(directory, ".prepare.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		if err := ctx.Err(); err != nil {
			return nil, errors.Join(err, file.Close())
		}

		if err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err == nil {
			return func() error {
				return errors.Join(unix.Flock(int(file.Fd()), unix.LOCK_UN), file.Close())
			}, nil
		} else if !errors.Is(err, unix.EWOULDBLOCK) {
			return nil, errors.Join(err, file.Close())
		}

		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}
}

func removeInterruptedAttempts(directory string) error {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), ".building-") {
			if err := os.RemoveAll(filepath.Join(directory, entry.Name())); err != nil {
				return err
			}
		}
	}

	return nil
}
