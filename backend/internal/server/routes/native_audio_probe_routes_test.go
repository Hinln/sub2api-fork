package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type nativeAudioRouteRepo struct {
	service.AccountRepository
	lookups int
}

func (r *nativeAudioRouteRepo) GetByID(ctx context.Context, id int64) (*service.Account, error) {
	r.lookups++
	if id != 1 {
		return nil, service.ErrAccountNotFound
	}
	return &service.Account{ID: id, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Credentials: map[string]any{"api_key": "hidden-fixture"}}, nil
}

func TestNativeAudioAdminRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	repo := &nativeAudioRouteRepo{}
	// Any attempt to send real traffic or write account data in this test would panic.
	noTransport := &struct{ service.HTTPUpstream }{}
	svc := service.NewAccountTestService(repo, nil, nil, nil, nil, noTransport, nil, nil)
	accounts := adminhandler.NewAccountHandler(nil, nil, nil, nil, nil, nil, nil, nil, svc, nil, nil, nil, nil, nil)
	handlers := &handler.Handlers{Admin: &handler.AdminHandlers{Account: accounts}}
	auth := middleware.AdminAuthMiddleware(func(c *gin.Context) {
		switch c.GetHeader("Authorization") {
		case "Bearer admin":
			c.Next()
		case "":
			c.AbortWithStatus(http.StatusUnauthorized)
		default:
			c.AbortWithStatus(http.StatusForbidden)
		}
	})
	audit := middleware.AuditLogMiddleware(func(c *gin.Context) { c.Next() })
	stepUp := middleware.StepUpAuthMiddleware(func(c *gin.Context) { c.Next() })
	RegisterAdminRoutes(router.Group("/api/v1"), handlers, auth, audit, stepUp, nil, nil)
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		status, want := http.StatusOK, "unknown"
		if method == http.MethodPost {
			status, want = http.StatusBadRequest, "NATIVE_AUDIO_INELIGIBLE"
		}
		for _, tc := range []struct {
			auth, id string
			status   int
			want     string
			lookups  int
		}{
			{"", "1", http.StatusUnauthorized, "", 0},
			{"Bearer user", "1", http.StatusForbidden, "", 0},
			{"Bearer admin", "x", http.StatusBadRequest, "Invalid account ID", 0},
			{"Bearer admin", "0", http.StatusBadRequest, "Invalid account ID", 0},
			{"Bearer admin", "2", http.StatusNotFound, "", 1},
			{"Bearer admin", "1", status, want, 1},
		} {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(method, "/api/v1/admin/accounts/"+tc.id+"/native-audio", nil)
			req.Header.Set("Authorization", tc.auth)
			repo.lookups = 0
			router.ServeHTTP(rec, req)
			require.Equal(t, tc.status, rec.Code, rec.Body.String())
			require.Equal(t, tc.lookups, repo.lookups)
			require.Contains(t, rec.Body.String(), tc.want)
			require.NotContains(t, rec.Body.String(), "hidden-fixture")
		}
	}
}
