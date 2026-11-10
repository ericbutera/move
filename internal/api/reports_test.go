package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/reports"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type reportService struct {
	owner    uuid.UUID
	received *models.ReportRequest
}

func (service reportService) Read(_ context.Context, owner uuid.UUID, request models.ReportRequest) (models.ReportData, error) {
	if owner != service.owner {
		return models.ReportData{}, auth.ErrAccessDenied
	}

	*service.received = request

	return models.ReportData{Totals: reports.Totals{Activities: 25}, Years: []reports.Year{}, Points: []reports.ReportPoint{}, Entries: []reports.Entry{}}, nil
}

func (service reportService) Export(ctx context.Context, owner uuid.UUID, request models.ReportRequest) ([]byte, error) {
	_, err := service.Read(ctx, owner, request)

	return []byte("Year,Activities\n2026,25\n"), err
}

func TestReportsAndExportUseAuthenticatedOwnerAndRepeatedSports(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	credentials := authentication{owner: owner}

	var received models.ReportRequest

	server := api.NewServer(api.Options{Auth: auth.NewService(credentials, credentials), Reports: reportService{owner: owner, received: &received}})

	for _, path := range []string{"/api/reports", "/api/reports/export"} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path+"?sports=mountain_bike&sports=run", nil)
		request.Header.Set("Authorization", "Bearer fixture")

		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		require.Equal(t, []string{"mountain_bike", "run"}, received.Sports)
		require.Equal(t, "no-store", response.Header().Get("Cache-Control"))

		if path == "/api/reports/export" {
			require.Contains(t, response.Header().Get("Content-Type"), "text/csv")
			require.Contains(t, response.Body.String(), "2026,25")
		}

		anonymous := httptest.NewRecorder()
		server.ServeHTTP(anonymous, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		require.Equal(t, http.StatusUnauthorized, anonymous.Code)
	}
}
