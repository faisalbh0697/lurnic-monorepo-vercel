package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestStudentAuthMiddleware_InvalidBearerReturns401(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/student/details", StudentAuthMiddleware(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/student/details", nil)
	req.Header.Set("Authorization", "Bearer aaa.bbb.ccc")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid bearer token, got %d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() == 0 {
		t.Fatal("expected JSON error body for invalid bearer token")
	}
}

func TestStudentAuthMiddleware_MissingHeaderReturns401(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/student/details", StudentAuthMiddleware(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/student/details", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing Authorization, got %d body=%s", rec.Code, rec.Body.String())
	}
}
