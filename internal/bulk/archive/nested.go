package archive

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func nestedLocation(original string, outer int) string {
	return fmt.Sprintf("%s-%d.nested.zip", original, outer)
}

func RetainNested(original string, outer int, member *zip.File, pulse func() error) (*zip.ReadCloser, error) {
	location := nestedLocation(original, outer)

	retained, err := Open(location)
	if err == nil {
		return retained, nil
	}

	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	if member.UncompressedSize64 > uint64(MaxUploadSize) {
		return nil, ErrArchive
	}

	source, err := member.Open()
	if err != nil {
		return nil, errors.Join(ErrArchive, err)
	}
	defer source.Close()

	if err = PersistStream(location, ProgressReader(source, pulse), MaxUploadSize); err != nil {
		return nil, err
	}

	retained, err = Open(location)
	if err != nil {
		return nil, errors.Join(ErrArchive, err)
	}

	return retained, nil
}

func PersistStream(location string, source io.Reader, limit int64) error {
	temporary, err := os.CreateTemp(filepath.Dir(location), ".extract-")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())

	size, err := io.Copy(temporary, io.LimitReader(source, limit+1))
	if err != nil {
		return errors.Join(err, temporary.Close())
	}

	if size > limit {
		return errors.Join(ErrArchive, temporary.Close())
	}

	if err = temporary.Sync(); err != nil {
		return errors.Join(err, temporary.Close())
	}

	if err = temporary.Chmod(0o400); err != nil {
		return errors.Join(err, temporary.Close())
	}

	if err = temporary.Close(); err != nil {
		return err
	}

	if err = os.Rename(temporary.Name(), location); err != nil {
		return err
	}

	parent, err := os.Open(filepath.Dir(location))
	if err != nil {
		return err
	}

	return errors.Join(parent.Sync(), parent.Close())
}
