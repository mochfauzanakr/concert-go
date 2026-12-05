package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"concert-go/internal/util"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestOptionalAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "test-secret-key"

	roleID := 2
	userID := uuid.New()
	validToken, err := util.GenerateJWT(secret, util.JWTClaims{
		UserID:    userID,
		Email:     "organizer@example.com",
		RoleID:    &roleID,
		IssuedAt:  time.Now().Unix(),
		ExpiresAt: time.Now().Add(time.Hour).Unix(),
	})
	if err != nil {
		t.Fatalf("failed to generate JWT: %v", err)
	}

	wrongSecretToken, err := util.GenerateJWT("different-secret", util.JWTClaims{
		UserID:    userID,
		Email:     "organizer@example.com",
		RoleID:    &roleID,
		IssuedAt:  time.Now().Unix(),
		ExpiresAt: time.Now().Add(time.Hour).Unix(),
	})
	if err != nil {
		t.Fatalf("failed to generate wrong-secret JWT: %v", err)
	}

	newRouter := func() *gin.Engine {
		r := gin.New()
		r.GET("/test", OptionalAuthMiddleware(secret), func(c *gin.Context) {
			sess, ok := GetUserSession(c)
			if !ok {
				c.JSON(http.StatusOK, gin.H{"authenticated": false})
				return
			}
			c.JSON(http.StatusOK, gin.H{
				"authenticated": true,
				"userId":        sess.UserID.String(),
			})
		})
		return r
	}

	tests := []struct {
		name     string
		header   string
		wantBody string
	}{
		{
			name:     "no authorization header",
			header:   "",
			wantBody: `{"authenticated":false}`,
		},
		{
			name:     "malformed authorization header",
			header:   "Basic abc123",
			wantBody: `{"authenticated":false}`,
		},
		{
			name:     "invalid token ignored gracefully",
			header:   "Bearer not.a.valid.jwt",
			wantBody: `{"authenticated":false}`,
		},
		{
			name:     "wrong signature token ignored gracefully",
			header:   "Bearer " + wrongSecretToken,
			wantBody: `{"authenticated":false}`,
		},
		{
			name:     "valid bearer token sets session",
			header:   "Bearer " + validToken,
			wantBody: `{"authenticated":true,"userId":"` + userID.String() + `"}`,
		},
		{
			name:     "lowercase bearer scheme sets session",
			header:   "bearer " + validToken,
			wantBody: `{"authenticated":true,"userId":"` + userID.String() + `"}`,
		},
		{
			name:     "uppercase BEARER scheme sets session",
			header:   "BEARER " + validToken,
			wantBody: `{"authenticated":true,"userId":"` + userID.String() + `"}`,
		},
		{
			name:     "bearer with extra parts ignored gracefully",
			header:   "Bearer " + validToken + " extra",
			wantBody: `{"authenticated":false}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			newRouter().ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected 200 OK, got %d", rec.Code)
			}
			if rec.Body.String() != tc.wantBody {
				t.Fatalf("expected body %s, got %s", tc.wantBody, rec.Body.String())
			}
		})
	}
}
