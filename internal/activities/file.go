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
	hash := hex.EncodeToString(digest[:])

	return ActivityFile{
		ID: uuid.NewSHA1(userID, digest[:]), UserID: userID, Filename: filename, SHA256: hash, Size: int64(len(data)),
		ObjectKey: path.Join(userID.String(), hash[:2], hash),
	}
}
