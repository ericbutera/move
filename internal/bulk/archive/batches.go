package archive

import (
	"archive/zip"
	"context"
)

type BatchWriter struct {
	Path      string
	Reader    *zip.Reader
	kind      string
	committed Checkpoint
	next      Checkpoint
	entries   []Entry
	save      func(Batch) error
}

func NewBatchWriter(request Request, reader *zip.Reader, kind string, save func(Batch) error) *BatchWriter {
	return &BatchWriter{
		Path: request.Path, Reader: reader, kind: kind, committed: request.Resume,
		next: request.Resume, entries: make([]Entry, 0, ActivityBatchSize), save: save,
	}
}

func (writer *BatchWriter) Finish() (Activities, error) {
	if writer.next.Total == 0 {
		return Activities{}, ErrArchive
	}

	if err := writer.flush(); err != nil {
		return Activities{}, err
	}

	return Activities{Kind: writer.kind, Total: writer.next.Total}, nil
}

func (writer *BatchWriter) AddActivity(ctx context.Context, entry Entry, size uint64, next Checkpoint) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if writer.next.Total >= MaxArchiveEntries || size > MaxExpandedSize-writer.next.Expanded {
		return ErrArchive
	}

	next.Total = writer.next.Total + 1
	next.Expanded = writer.next.Expanded + size
	writer.next = next

	writer.entries = append(writer.entries, entry)
	if len(writer.entries) == ActivityBatchSize {
		return writer.flush()
	}

	return nil
}

func (writer *BatchWriter) flush() error {
	if len(writer.entries) == 0 {
		return nil
	}

	batch := Batch{Kind: writer.kind, Start: writer.committed.Total, Entries: writer.entries, Next: writer.next}
	if err := writer.save(batch); err != nil {
		return err
	}

	writer.committed = writer.next
	// The consumer may retain a batch; never mutate its backing slice after commit.
	writer.entries = make([]Entry, 0, ActivityBatchSize)

	return nil
}

func (writer *BatchWriter) Heartbeat(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	return writer.save(Batch{Kind: writer.kind, Next: writer.committed})
}

func (writer *BatchWriter) Checkpoint() Checkpoint { return writer.committed }
