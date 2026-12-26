package utils

import (
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestPasswordResetJWTRoundTrip(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-for-password-reset")
	jwtSecret = []byte(os.Getenv("JWT_SECRET"))

	token, err := GeneratePasswordResetJWT("user_abc", "student@example.com", 7)
	if err != nil {
		t.Fatalf("GeneratePasswordResetJWT: %v", err)
	}

	claims, err := ParsePasswordResetJWT(token)
	if err != nil {
		t.Fatalf("ParsePasswordResetJWT: %v", err)
	}

	if claims.UserID != "user_abc" || claims.Email != "student@example.com" || claims.TenantID != 7 {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestParsePasswordResetJWTRejectsLoginToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-for-password-reset")
	jwtSecret = []byte(os.Getenv("JWT_SECRET"))

	loginToken, err := GenerateJWT("user_abc")
	if err != nil {
		t.Fatalf("GenerateJWT: %v", err)
	}

	if _, err := ParsePasswordResetJWT(loginToken); err == nil {
		t.Fatal("expected login token to be rejected")
	}
}

func TestStudentSessionJWTHasNoExpiry(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-for-student-session")
	jwtSecret = []byte(os.Getenv("JWT_SECRET"))

	token, err := GenerateStudentSessionJWT("student_abc", "session_xyz")
	if err != nil {
		t.Fatalf("GenerateStudentSessionJWT: %v", err)
	}

	parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		return jwtSecret, nil
	})
	if err != nil {
		t.Fatalf("parse generated token: %v", err)
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatal("expected map claims")
	}
	if _, hasExp := claims["exp"]; hasExp {
		t.Fatal("student session token must not include exp")
	}

	userID, sessionID, err := ParseStudentSessionID(token)
	if err != nil {
		t.Fatalf("ParseStudentSessionID: %v", err)
	}
	if userID != "student_abc" || sessionID != "session_xyz" {
		t.Fatalf("unexpected ids: user=%s session=%s", userID, sessionID)
	}
}

func TestParseStudentSessionIDAcceptsExpiredLegacyToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-for-student-session")
	jwtSecret = []byte(os.Getenv("JWT_SECRET"))

	legacy := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":    "student_abc",
		"session_id": "session_xyz",
		"exp":        time.Now().Add(-2 * time.Hour).Unix(),
		"iat":        time.Now().Add(-26 * time.Hour).Unix(),
	})
	token, err := legacy.SignedString(jwtSecret)
	if err != nil {
		t.Fatalf("sign legacy token: %v", err)
	}

	userID, sessionID, err := ParseStudentSessionID(token)
	if err != nil {
		t.Fatalf("expired legacy student token should still parse: %v", err)
	}
	if userID != "student_abc" || sessionID != "session_xyz" {
		t.Fatalf("unexpected ids: user=%s session=%s", userID, sessionID)
	}
}

func TestParseStudentSessionIDRejectsTamperedToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-for-student-session")
	jwtSecret = []byte(os.Getenv("JWT_SECRET"))

	token, err := GenerateStudentSessionJWT("student_abc", "session_xyz")
	if err != nil {
		t.Fatalf("GenerateStudentSessionJWT: %v", err)
	}

	if _, _, err := ParseStudentSessionID(token + "x"); err == nil {
		t.Fatal("expected tampered token to be rejected")
	}
}
