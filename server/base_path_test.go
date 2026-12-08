package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/usememos/memos/internal/profile"
	"github.com/usememos/memos/proto/gen/api/apiconnect"
	teststore "github.com/usememos/memos/store/test"
)

func TestMountAtBasePath(t *testing.T) {
	handler, err := mountAtBasePath("/team/%E7%AC%94%E8%AE%B0", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Test-Path", r.URL.RequestURI())
		w.WriteHeader(http.StatusNoContent)
	}))
	require.NoError(t, err)
	tests := []struct {
		request     string
		status      int
		location    string
		mountedPath string
	}{
		{"/team/%E7%AC%94%E8%AE%B0?next=1", http.StatusPermanentRedirect, "/team/%E7%AC%94%E8%AE%B0/?next=1", ""},
		{"/team/%e7%ac%94%e8%ae%b0/api", http.StatusPermanentRedirect, "/team/%E7%AC%94%E8%AE%B0/api", ""},
		{"/team/%E7%AC%94%E8%AE%B0/", http.StatusNoContent, "", "/"},
		{"/team/%E7%AC%94%E8%AE%B0/file/attachments/id/a%2Fb?thumbnail=true", http.StatusNoContent, "", "/file/attachments/id/a%2Fb?thumbnail=true"},
		{"/team/%E7%AC%94%E8%AE%B0-other/api", http.StatusNotFound, "", ""},
		{"/team%2F%E7%AC%94%E8%AE%B0/api", http.StatusNotFound, "", ""},
		{"/api", http.StatusNotFound, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.request, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.request, nil))
			require.Equal(t, tt.status, rec.Code)
			require.Equal(t, tt.location, rec.Header().Get("Location"))
			require.Equal(t, tt.mountedPath, rec.Header().Get("X-Test-Path"))
		})
	}
}

func TestMountAtBasePathRejectsInvalidEscape(t *testing.T) {
	_, err := mountAtBasePath("/team/%zz", http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	require.ErrorContains(t, err, "invalid base path")
}

func TestServerRoutesUnderBasePath(t *testing.T) {
	ctx := context.Background()
	p := &profile.Profile{Data: t.TempDir(), BasePath: "/tools/notes", InstanceURL: "https://example.com"}
	require.NoError(t, p.Validate())
	s, err := NewServer(ctx, p, teststore.NewTestingStore(ctx, t))
	require.NoError(t, err)
	t.Cleanup(func() { s.apiService.CloseUploads(); s.apiService.SSEHub.Close() })

	tests := []struct {
		method, path, body string
		status             int
		responseContains   string
	}{
		{http.MethodGet, "/tools/notes/memos/a-memo", "", 200, "<title>Memos</title>"},
		{http.MethodGet, "/tools/notes/healthz", "", 200, "Service ready."},
		{http.MethodGet, "/tools/notes/api/instance/profile", "", 200, "https://example.com/tools/notes"},
		{http.MethodPost, "/tools/notes" + apiconnect.InstanceServiceGetInstanceProfileProcedure, "{}", 200, "https://example.com/tools/notes"},
		{http.MethodGet, "/tools/notes/file/attachments/missing", "", 404, ""},
		{http.MethodGet, "/api/instance/profile", "", 404, ""},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if tt.body != "" {
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Connect-Protocol-Version", "1")
			}
			rec := httptest.NewRecorder()
			s.handler.ServeHTTP(rec, req)
			require.Equal(t, tt.status, rec.Code, rec.Body.String())
			require.Contains(t, rec.Body.String(), tt.responseContains)
		})
	}
}
