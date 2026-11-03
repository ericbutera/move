package archive

import (
	"archive/zip"
	"compress/flate"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// MaxExpandedBytes bounds one workspace in addition to compressed ZIP/member limits.
const MaxExpandedBytes int64 = 16 * 1024 * 1024 * 1024

type unpacker struct {
	entries int
	bytes   int64
	scratch string
	nested  func(string) bool
}

func (unpacker *unpacker) extract(ctx context.Context, archive *zip.Reader,
	directory string, allowNested bool,
) error {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}

	names := map[string]bool{}

	for _, file := range archive.File {
		if err := ctx.Err(); err != nil {
			return err
		}

		unpacker.entries++

		name := strings.TrimSuffix(file.Name, "/")
		if unpacker.entries > MaxEntries || !safeMember(name) || names[name] ||
			(!file.Mode().IsRegular() && !file.Mode().IsDir()) {
			return Invalid("unsafe, duplicate or excessive ZIP entries")
		}

		names[name] = true

		target := filepath.Join(directory, filepath.FromSlash(name))
		if err := unpacker.member(ctx, file, target, allowNested); err != nil {
			return err
		}
	}

	return nil
}

func (unpacker *unpacker) member(ctx context.Context, file *zip.File, target string, allowNested bool) error {
	if file.FileInfo().IsDir() {
		return os.MkdirAll(target, 0o700)
	}

	if allowNested && unpacker.nested != nil && unpacker.nested(file.Name) {
		return Nested(file, unpacker.scratch, func(part *zip.Reader) error {
			return unpacker.extract(ctx, part, target, false)
		})
	}

	return unpacker.copyMember(ctx, file, target)
}

func safeMember(name string) bool {
	return name != "." && fs.ValidPath(name) && !strings.Contains(name, "\\") && !strings.ContainsRune(name, 0) &&
		len(name) <= 4096
}

func (unpacker *unpacker) copyMember(ctx context.Context, file *zip.File, target string) (resultErr error) {
	if file.UncompressedSize64 > uint64(MaxExpandedBytes-unpacker.bytes) {
		return Invalid("expanded archive exceeds its limit")
	}

	reader, err := file.Open()
	if err != nil {
		return Invalid("cannot open ZIP member")
	}

	defer func() { resultErr = errors.Join(resultErr, reader.Close()) }()

	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}

	output, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o400)
	if err != nil {
		return err
	}

	defer func() { resultErr = errors.Join(resultErr, output.Close()) }()

	n, err := io.Copy(output, io.LimitReader(contextReader(ctx, reader), MaxExpandedBytes-unpacker.bytes+1))
	unpacker.bytes += n

	if err != nil {
		_, corrupt := errors.AsType[flate.CorruptInputError](err)
		if corrupt || errors.Is(err, zip.ErrChecksum) || errors.Is(err, zip.ErrFormat) ||
			errors.Is(err, io.ErrUnexpectedEOF) {
			return Invalid("corrupt ZIP member")
		}

		return err
	}

	if unpacker.bytes > MaxExpandedBytes || n != int64(file.UncompressedSize64) {
		return Invalid("corrupt or oversized ZIP member")
	}

	return nil
}

type readerFunc func([]byte) (int, error)

func (read readerFunc) Read(buffer []byte) (int, error) { return read(buffer) }

func contextReader(ctx context.Context, reader io.Reader) io.Reader {
	return readerFunc(func(buffer []byte) (int, error) {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		return reader.Read(buffer)
	})
}
