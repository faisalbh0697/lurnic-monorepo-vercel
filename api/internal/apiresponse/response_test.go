package apiresponse

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestUnauthorizedIncludesBothErrorAndCode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)

	Unauthorized(ctx, "Your account was logged in on another device. Please sign in again.", "SESSION_REPLACED")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}

	var payload map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode JSON response: %v", err)
	}

	if payload["error"] != "SESSION_REPLACED" {
		t.Fatalf("expected error=SESSION_REPLACED, got %q", payload["error"])
	}
	if payload["code"] != "SESSION_REPLACED" {
		t.Fatalf("expected code=SESSION_REPLACED, got %q", payload["code"])
	}
	if payload["message"] == "" {
		t.Fatalf("expected non-empty message")
	}
}
