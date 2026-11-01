package activities

import (
	"crypto/sha256"
	"encoding/hex"
	"path"

	"github.com/google/uuid"
)

// NewActivityFile addresses identical bytes once per user. A hash prefix distributes objects across directories.
func NewActivityFile(userID uuid.UUID, filename string, data []byte) ActivityFile {
	digest := sha256.Sum256(data)

	return newActivityFile(userID, filename, digest[:], int64(len(data)))
}

// NewActivityFileFromHash identifies an ActivityFile by the hash and size verified when its bytes are saved.
func NewActivityFileFromHash(userID uuid.UUID, filename, hash string, size int64) (ActivityFile, error) {
	digest, err := hex.DecodeString(hash)
	if err != nil || len(digest) != sha256.Size || size <= 0 {
		return ActivityFile{}, ErrInvalidActivityFile
	}

	return newActivityFile(userID, filename, digest, size), nil
}

func newActivityFile(userID uuid.UUID, filename string, digest []byte, size int64) ActivityFile {
	hash := hex.EncodeToString(digest)

	return ActivityFile{
		ID: uuid.NewSHA1(userID, digest), UserID: userID, Filename: filename, SHA256: hash, Size: size,
		ObjectKey: path.Join(userID.String(), hash[:2], hash),
	}
}
