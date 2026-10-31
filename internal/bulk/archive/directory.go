package archive

import (
	"archive/zip"
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"os"
)

const maxDirectorySize = 32 << 20

// Open bounds central-directory allocations before archive/zip builds its member index.
func Open(location string) (*zip.ReadCloser, error) {
	file, err := os.Open(location)
	if err != nil {
		return nil, err
	}

	info, err := file.Stat()
	if err == nil {
		err = checkDirectory(file, info.Size())
	}

	closeErr := file.Close()
	if err != nil || closeErr != nil {
		return nil, errors.Join(err, closeErr)
	}

	reader, err := zip.OpenReader(location)
	if err != nil {
		return nil, errors.Join(ErrArchive, err)
	}

	return reader, nil
}

func checkDirectory(file io.ReaderAt, size int64) error {
	if size < 22 || size > MaxUploadSize {
		return ErrArchive
	}

	length := min(size, int64(22+65535))

	tail := make([]byte, length)
	if _, err := file.ReadAt(tail, size-length); err != nil {
		return err
	}

	for index := len(tail) - 22; index >= 0; index-- {
		record := tail[index:]

		commentEnd := index + 22 + int(binary.LittleEndian.Uint16(record[20:]))
		if binary.LittleEndian.Uint32(record) != 0x06054b50 || commentEnd != len(tail) {
			continue
		}

		count := uint64(binary.LittleEndian.Uint16(record[10:]))

		directorySize := uint64(binary.LittleEndian.Uint32(record[12:]))
		if count == 0xffff || directorySize == 0xffffffff || binary.LittleEndian.Uint32(record[16:]) == 0xffffffff {
			return checkZip64Directory(file, size-length+int64(index))
		}

		offset := uint64(binary.LittleEndian.Uint32(record[16:]))

		return checkDirectoryEntries(file, offset, directorySize, count, uint64(size-length+int64(index)))
	}

	return ErrArchive
}

func checkZip64Directory(file io.ReaderAt, end int64) error {
	if end < 20 {
		return ErrArchive
	}

	var locator [20]byte
	if _, err := file.ReadAt(locator[:], end-20); err != nil {
		return err
	}

	if binary.LittleEndian.Uint32(locator[:]) != 0x07064b50 {
		return ErrArchive
	}

	offset := binary.LittleEndian.Uint64(locator[8:])
	if offset > uint64(end-20) || uint64(end-20)-offset < 56 {
		return ErrArchive
	}

	var record [56]byte
	if _, err := file.ReadAt(record[:], int64(offset)); err != nil {
		return err
	}

	if binary.LittleEndian.Uint32(record[:]) != 0x06064b50 {
		return ErrArchive
	}

	directoryOffset := binary.LittleEndian.Uint64(record[48:])
	size, count := binary.LittleEndian.Uint64(record[40:]), binary.LittleEndian.Uint64(record[32:])

	return checkDirectoryEntries(file, directoryOffset, size, count, offset)
}

func checkDirectoryEntries(file io.ReaderAt, offset, size, count, end uint64) error {
	if count > MaxArchiveEntries || size > maxDirectorySize || offset > end || end-offset != size {
		return ErrArchive
	}

	source := bufio.NewReader(io.NewSectionReader(file, int64(offset), int64(size)))

	var header [46]byte
	for size > 0 {
		if count == 0 || size < uint64(len(header)) {
			return ErrArchive
		}

		if _, err := io.ReadFull(source, header[:]); err != nil {
			return errors.Join(ErrArchive, err)
		}

		if binary.LittleEndian.Uint32(header[:]) != 0x02014b50 {
			return ErrArchive
		}

		extra := uint64(binary.LittleEndian.Uint16(header[28:])) + uint64(binary.LittleEndian.Uint16(header[30:])) +
			uint64(binary.LittleEndian.Uint16(header[32:]))

		size -= uint64(len(header))
		if extra > size {
			return ErrArchive
		}

		if _, err := source.Discard(int(extra)); err != nil {
			return errors.Join(ErrArchive, err)
		}

		size -= extra
		count--
	}

	if count != 0 {
		return ErrArchive
	}

	return nil
}
