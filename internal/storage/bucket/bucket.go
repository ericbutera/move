// Package bucket stores RawActivity bytes in object storage.
package bucket

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"

	"gocloud.dev/blob"
	"gocloud.dev/blob/fileblob"
)

var ErrDirectoryRequired = errors.New("UPLOAD_DIRECTORY is required")

// Bucket wraps Go CDK object storage and the base URI used for saved file references.
type Bucket struct {
	bucket *blob.Bucket
	uri    *url.URL
}

// OpenLocal opens persistent file-backed object storage rooted at directory.
func OpenLocal(directory string) (*Bucket, error) {
	if directory == "" {
		return nil, ErrDirectoryRequired
	}

	directory, err := filepath.Abs(directory)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, err
	}

	storage, err := fileblob.OpenBucket(directory, &fileblob.Options{DirFileMode: 0o700, NoTempDir: true})
	if err != nil {
		return nil, err
	}

	return &Bucket{bucket: storage, uri: &url.URL{Scheme: "file", Path: directory + "/"}}, nil
}

// Close releases the Go CDK bucket resources.
func (bucket *Bucket) Close() error {
	return bucket.bucket.Close()
}
