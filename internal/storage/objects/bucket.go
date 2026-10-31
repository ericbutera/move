// Package objects opens provider-independent object storage.
package objects

import (
	"os"

	"gocloud.dev/blob"
	"gocloud.dev/blob/fileblob"
)

// OpenLocal keeps originals on persistent disk using the same bucket API as S3/GCS drivers.
func OpenLocal(directory string) (*blob.Bucket, error) {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, err
	}

	return fileblob.OpenBucket(directory, &fileblob.Options{DirFileMode: 0o700, NoTempDir: true})
}
