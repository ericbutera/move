package fixtures

import "github.com/google/uuid"

// UploadFixture keeps the recording and authenticated profile under the same user.
type UploadFixture struct {
	Session   AuthSession
	Recording ActivityFileFixture
}

func (factory *Factory) Upload() UploadFixture {
	session := factory.AuthSession()
	recording := factory.ActivityFile([]byte(GPXActivity),
		WithActivityFileUser(uuid.MustParse(session.User.PID)), WithActivityFileFilename(UploadFilename))

	return UploadFixture{Session: session, Recording: recording}
}
