package fixtures

import "github.com/google/uuid"

// UploadFixture keeps the recording and authenticated profile under the same owner.
type UploadFixture struct {
	Session   AuthSession
	Recording RecordingFixture
}

func (factory *Factory) Upload() UploadFixture {
	session := factory.AuthSession()
	recording := factory.Recording([]byte(GPXRecording),
		WithRecordingOwner(uuid.MustParse(session.User.PID)), WithRecordingFilename(UploadFilename))

	return UploadFixture{Session: session, Recording: recording}
}
