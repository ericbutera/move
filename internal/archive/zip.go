package archive

import (
	"archive/zip"
	"compress/gzip"
	"errors"
	"io"
	"os"
)

type entryReader struct {
	io.Reader

	close func() error
}

func (reader entryReader) Close() error { return reader.close() }

func OpenEntry(file *File, wrapped bool) (io.ReadCloser, error) {
	reader, err := file.Open()
	if err != nil {
		return nil, err
	}

	if !wrapped {
		return reader, nil
	}

	decoded, err := gzip.NewReader(reader)
	if err != nil {
		return nil, errors.Join(err, reader.Close())
	}

	return entryReader{Reader: decoded, close: func() error { return errors.Join(decoded.Close(), reader.Close()) }}, nil
}

// Nested uses bounded temporary disk for compressed ZIP parts, not a giant byte slice.
func Nested(file *zip.File, directory string, visit func(*zip.Reader) error) (resultErr error) {
	if file.UncompressedSize64 > maxNestedBytes {
		return Invalid("nested uploaded-file ZIP exceeds its limit")
	}

	reader, err := file.Open()
	if err != nil {
		return Invalid("cannot open uploaded-file ZIP")
	}

	temporary, err := os.CreateTemp(directory, "nested-*.zip")
	if err != nil {
		return errors.Join(err, reader.Close())
	}

	defer func() { resultErr = errors.Join(resultErr, temporary.Close(), os.Remove(temporary.Name())) }()

	n, readErr := io.Copy(temporary, io.LimitReader(reader, maxNestedBytes+1))

	readErr = errors.Join(readErr, reader.Close())
	if readErr != nil || n > maxNestedBytes {
		return Invalid("corrupt or oversized uploaded-file ZIP")
	}

	archive, err := zip.NewReader(temporary, n)
	if err != nil {
		return Invalid("cannot decode uploaded-file ZIP")
	}

	return visit(archive)
}
