package archive

import (
	"io"
	"time"
)

func ProgressReader(source io.Reader, pulse func() error) io.Reader {
	return &progressReader{source: source, pulse: pulse}
}

type progressReader struct {
	source io.Reader
	pulse  func() error
	next   time.Time
}

func (reader *progressReader) Read(buffer []byte) (int, error) {
	if time.Now().After(reader.next) {
		if err := reader.pulse(); err != nil {
			return 0, err
		}

		reader.next = time.Now().Add(time.Second)
	}

	return reader.source.Read(buffer)
}
