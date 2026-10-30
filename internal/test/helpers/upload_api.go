package helpers

import (
	"net/http"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/mock"
)

type UploadAPITest struct {
	Fixture fixtures.UploadFixture
	Service *UploadServiceMock
}

func NewUploadAPITest(tb testing.TB) *UploadAPITest {
	tb.Helper()

	return &UploadAPITest{
		Fixture: fixtures.New(fixtures.DefaultSeed).Upload(), Service: NewUploadServiceMock(tb),
	}
}

func (setup *UploadAPITest) Server(tb testing.TB) http.Handler {
	tb.Helper()

	session := setup.Fixture.Session
	users := NewAuthUsersMock(tb)
	users.On("Find", mock.Anything, session.Identity).Return(session.User, nil).Once()

	return APIServer(api.Options{Uploads: setup.Service, Auth: Authentication(tb, session.Identity, users)})
}
