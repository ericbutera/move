package archive

import (
	"errors"

	"github.com/ericbutera/move/internal/activity"
)

var errBatchFull = errors.New("archive batch is full")

func ValidatePosition(position activity.ArchivePosition) error {
	if position.Part < 0 || position.Part > MaxEntries || position.Index < 0 || position.Index > MaxEntries ||
		position.Members < 0 || position.Members > MaxEntries {
		return Invalid("invalid archive cursor")
	}

	return nil
}

func (extraction *Extraction) Full() bool { return extraction.visited >= BatchSize }

// Advance consumes one logical record only after its original/metadata or failure is retained in this batch.
func (extraction *Extraction) Advance(index int) {
	extraction.batch.Next.Index = index
	extraction.visited++
}

func (extraction *Extraction) CompletePart(entries int) {
	extraction.batch.Next.Members += entries
	extraction.batch.Next.Part++
	extraction.batch.Next.Index = 0

	if entries == 0 {
		extraction.visited++
	}
}

func (extraction *Extraction) Complete() { extraction.batch.Done = true }

// Emit bounds actual encoded bytes as well as entry counts. An overflowing entry
// stays at the current cursor and is reread in the next batch.
func (extraction *Extraction) Emit(entry activity.ArchiveEntry) error {
	if len(entry.Filename) > 255 {
		entry.Filename = entry.Filename[:255]
	}

	entry.Index = extraction.batch.Next.Members + extraction.batch.Next.Index
	candidate := extraction.batch
	candidate.Entries = append(candidate.Entries, entry)

	size, err := activity.ArchivePayloadSize(candidate)
	if err != nil {
		return err
	}

	// Reserve half the wire budget for import failures/recording IDs and report arguments.
	if size > activity.MaxArchivePayloadBytes/2 {
		if len(extraction.batch.Entries) == 0 {
			return activity.ErrArchivePayloadTooLarge
		}

		return errBatchFull
	}

	extraction.batch = candidate

	return nil
}
