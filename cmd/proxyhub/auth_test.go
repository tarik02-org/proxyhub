package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAPITokenAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	config := Config{APITokens: []string{"token1"}}

	for name, tc := range map[string]struct {
		authorization string
		status        int
	}{
		"missing":      {"", http.StatusUnauthorized},
		"empty":        {"Bearer ", http.StatusUnauthorized},
		"unknown":      {"Bearer other", http.StatusUnauthorized},
		"wrong scheme": {"Basic token1", http.StatusUnauthorized},
		"known":        {"Bearer token1", http.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
			reached := false
			r := gin.New()
			r.GET("/", apiTokenAuth(config.FindAPIToken), func(c *gin.Context) {
				reached = true
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.authorization != "" {
				req.Header.Set("Authorization", tc.authorization)
			}
			res := httptest.NewRecorder()
			r.ServeHTTP(res, req)

			if res.Code != tc.status {
				t.Errorf("status = %d, want %d", res.Code, tc.status)
			}
			if want := tc.status == http.StatusOK; reached != want {
				t.Errorf("handler reached = %v, want %v", reached, want)
			}
		})
	}
}
