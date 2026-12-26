package student

import (
	"dashlearn/internal/models"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openStudentSessionTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite db: %v", err)
	}
	if err := db.AutoMigrate(&models.StudentSession{}); err != nil {
		t.Fatalf("migrate student_sessions: %v", err)
	}
	return db
}

func ptr(s string) *string { return &s }

func TestWebAndAppSessionsCoexistAndReplaceWithinChannel(t *testing.T) {
	db := openStudentSessionTestDB(t)

	// 1. Student logs in on Web browser A.
	webA, err := replaceStudentSession(db, 1, 42, studentSessionInput{
		DeviceID:   "web-browser-a-1111",
		DeviceName: ptr("Chrome on Windows"),
		ClientType: ptr("web"),
		UserAgent:  "Mozilla/5.0 Chrome/130.0",
	})
	if err != nil {
		t.Fatalf("webA login failed: %v", err)
	}

	// 2. Same student logs in on Mobile App A (without explicit client_type — legacy app build).
	appA, err := replaceStudentSession(db, 1, 42, studentSessionInput{
		DeviceID:   "app-phone-a-2222",
		DeviceName: ptr("Minar Academy on Samsung SM-S918B"),
		UserAgent:  "okhttp/4.12.0",
	})
	if err != nil {
		t.Fatalf("appA login failed: %v", err)
	}

	// Both Web A and App A must stay active at the same time.
	if _, err := validateStudentSession(db, 42, webA); err != nil {
		t.Fatalf("expected webA to remain active after app login, got %v", err)
	}
	if _, err := validateStudentSession(db, 42, appA); err != nil {
		t.Fatalf("expected appA to be active, got %v", err)
	}

	// 3. Second Web browser B logs in -> replaces Web A, keeps App A active.
	webB, err := replaceStudentSession(db, 1, 42, studentSessionInput{
		DeviceID:   "web-browser-b-3333",
		DeviceName: ptr("Safari on macOS"),
		ClientType: ptr("web"),
	})
	if err != nil {
		t.Fatalf("webB login failed: %v", err)
	}
	if _, err := validateStudentSession(db, 42, webA); err == nil {
		t.Fatalf("expected webA to be invalidated by webB")
	}
	if _, err := validateStudentSession(db, 42, webB); err != nil {
		t.Fatalf("expected webB to be active, got %v", err)
	}
	if _, err := validateStudentSession(db, 42, appA); err != nil {
		t.Fatalf("expected appA to remain active after webB login, got %v", err)
	}

	// 4. Second Mobile Phone B logs in -> replaces App A, keeps Web B active.
	appB, err := replaceStudentSession(db, 1, 42, studentSessionInput{
		DeviceID:   "app-phone-b-4444",
		DeviceName: ptr("Minar Academy on Pixel 9"),
		ClientType: ptr("app"),
	})
	if err != nil {
		t.Fatalf("appB login failed: %v", err)
	}
	if _, err := validateStudentSession(db, 42, appA); err == nil {
		t.Fatalf("expected appA to be invalidated by appB")
	}
	if _, err := validateStudentSession(db, 42, appB); err != nil {
		t.Fatalf("expected appB to be active, got %v", err)
	}
	if _, err := validateStudentSession(db, 42, webB); err != nil {
		t.Fatalf("expected webB to remain active after appB login, got %v", err)
	}

	// 5. Logging out of Web B invalidates ONLY Web B; App B stays logged in.
	if err := invalidateStudentSessionByID(db, 42, webB); err != nil {
		t.Fatalf("logout webB failed: %v", err)
	}
	if _, err := validateStudentSession(db, 42, webB); err == nil {
		t.Fatalf("expected webB to be logged out")
	}
	if _, err := validateStudentSession(db, 42, appB); err != nil {
		t.Fatalf("expected appB to stay active when webB logs out, got %v", err)
	}

	// 6. Password reset invalidates all sessions (both web and app).
	webC, err := replaceStudentSession(db, 1, 42, studentSessionInput{
		DeviceID:   "web-browser-c-5555",
		ClientType: ptr("web"),
	})
	if err != nil {
		t.Fatalf("webC login failed: %v", err)
	}
	if err := invalidateStudentSession(db, 42); err != nil {
		t.Fatalf("invalidate all failed: %v", err)
	}
	if _, err := validateStudentSession(db, 42, webC); err == nil {
		t.Fatalf("expected webC invalidated on password reset")
	}
	if _, err := validateStudentSession(db, 42, appB); err == nil {
		t.Fatalf("expected appB invalidated on password reset")
	}
}

func TestWebLoginDoesNotKickMislabelledAppSession(t *testing.T) {
	db := openStudentSessionTestDB(t)

	appSession := models.StudentSession{
		SessionID:  "legacy-app-session",
		StudentID:  42,
		ClientType: models.StudentSessionClientWeb,
		TenantID:   1,
		DeviceID:   "app-phone-legacy",
		DeviceName: ptr("Minar Academy on Samsung SM-S918B"),
		UserAgent:  ptr("okhttp/4.12.0"),
	}
	if err := db.Create(&appSession).Error; err != nil {
		t.Fatalf("seed mislabelled app session: %v", err)
	}

	webSession, err := replaceStudentSession(db, 1, 42, studentSessionInput{
		DeviceID:   "web-browser-a-1111",
		DeviceName: ptr("Chrome on Windows"),
		ClientType: ptr("web"),
		UserAgent:  "Mozilla/5.0 Chrome/130.0",
	})
	if err != nil {
		t.Fatalf("web login failed: %v", err)
	}

	if _, err := validateStudentSession(db, 42, "legacy-app-session"); err != nil {
		t.Fatalf("expected mislabelled app session to survive web login, got %v", err)
	}
	if _, err := validateStudentSession(db, 42, webSession); err != nil {
		t.Fatalf("expected web session to be active, got %v", err)
	}

	var stored models.StudentSession
	if err := db.Where("session_id = ?", "legacy-app-session").First(&stored).Error; err != nil {
		t.Fatalf("reload app session: %v", err)
	}
	if stored.ClientType != models.StudentSessionClientApp {
		t.Fatalf("expected app session reclassified to app, got %q", stored.ClientType)
	}
}

func TestResolveClientType(t *testing.T) {
	cases := []struct {
		name       string
		explicit   *string
		deviceName *string
		ua         string
		want       string
	}{
		{"explicit app", ptr("app"), ptr("Chrome on Windows"), "Mozilla/5.0 Chrome/130.0", "app"},
		{"explicit mobile", ptr("mobile"), nil, "", "app"},
		{"explicit web", ptr("web"), ptr("Minar Academy on Samsung"), "okhttp/4.12.0", "web"},
		{"legacy app by device name", nil, ptr("Minar Academy on Xiaomi Redmi Note 12"), "", "app"},
		{"legacy app by okhttp UA", nil, ptr("Samsung"), "okhttp/4.12.0", "app"},
		{"legacy app by CFNetwork UA", nil, nil, "MinarAcademy/1.0 CFNetwork/1496.0.7 Darwin/23.5.0", "app"},
		{"mobile browser stays web", nil, ptr("Chrome on Android"), "Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 Chrome/130.0 Mobile Safari/537.36", "web"},
		{"desktop browser stays web", nil, ptr("Safari on macOS"), "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 Safari/605.1.15", "web"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := resolveClientType(tc.explicit, tc.deviceName, tc.ua)
			if got != tc.want {
				t.Fatalf("resolveClientType() = %q, want %q", got, tc.want)
			}
		})
	}
}
