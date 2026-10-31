package activities

import (
	"crypto/sha256"
	"encoding/hex"
	"path"
	"time"

	"github.com/google/uuid"
)

// NewActivityFile addresses identical bytes once per owner, independently of the filename.
func NewActivityFile(ownerID uuid.UUID, filename string, data []byte, recordedAt time.Time) ActivityFile {
	digest := sha256.Sum256(data)
	hash := hex.EncodeToString(digest[:])

	return ActivityFile{
		ID: uuid.NewSHA1(ownerID, digest[:]), OwnerID: ownerID, Filename: filename, SHA256: hash, Size: int64(len(data)),
		ObjectKey: path.Join(ownerID.String(), recordedAt.UTC().Format("2006"), hash),
	}
}
