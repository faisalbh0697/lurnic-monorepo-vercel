package student

import (
	"dashlearn/internal/models"
	"dashlearn/internal/utils"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type studentSessionInput struct {
	DeviceID   string
	DeviceName *string
	ClientType *string
	UserAgent  string
	IPAddress  string
}

func replaceStudentSession(db *gorm.DB, tenantID, studentID uint, input studentSessionInput) (string, error) {
	sessionID := cuid.New()
	now := time.Now()
	deviceName := resolveDeviceName(input.DeviceName, input.UserAgent)
	clientType := resolveClientType(input.ClientType, input.DeviceName, input.UserAgent)

	session := models.StudentSession{
		SessionID:  sessionID,
		StudentID:  studentID,
		ClientType: clientType,
		TenantID:   tenantID,
		DeviceID:   input.DeviceID,
		DeviceName: &deviceName,
		LastSeenAt: now,
	}
	if input.UserAgent != "" {
		ua := truncateString(input.UserAgent, 512)
		session.UserAgent = &ua
	}
	if input.IPAddress != "" {
		ip := truncateString(input.IPAddress, 45)
		session.IPAddress = &ip
	}

	// Only replace the same channel (`web` or `app`) so a student can stay
	// logged in on 1 website browser and 1 mobile app at the same time.
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := reclassifyMislabelledAppSessions(tx, studentID); err != nil {
			return err
		}
		if err := tx.Where("student_id = ? AND client_type = ?", studentID, clientType).
			Delete(&models.StudentSession{}).Error; err != nil {
			return err
		}
		return tx.Create(&session).Error
	})
	if err != nil {
		return "", err
	}

	return sessionID, nil
}

func invalidateStudentSession(db *gorm.DB, studentID uint) error {
	return db.Where("student_id = ?", studentID).Delete(&models.StudentSession{}).Error
}

func invalidateStudentSessionByID(db *gorm.DB, studentID uint, sessionID string) error {
	if strings.TrimSpace(sessionID) == "" {
		return nil
	}
	return db.Where("student_id = ? AND session_id = ?", studentID, sessionID).
		Delete(&models.StudentSession{}).Error
}

// reclassifyMislabelledAppSessions moves native-app rows off the web channel
// so a later website login cannot SESSION_REPLACE the phone app.
func reclassifyMislabelledAppSessions(db *gorm.DB, studentID uint) error {
	var sessions []models.StudentSession
	if err := db.Where("student_id = ?", studentID).Find(&sessions).Error; err != nil {
		return err
	}

	hasApp := false
	for _, session := range sessions {
		if session.ClientType == models.StudentSessionClientApp {
			hasApp = true
			break
		}
	}

	for _, session := range sessions {
		if session.ClientType == models.StudentSessionClientApp {
			continue
		}
		deviceName := ""
		if session.DeviceName != nil {
			deviceName = *session.DeviceName
		}
		userAgent := ""
		if session.UserAgent != nil {
			userAgent = *session.UserAgent
		}
		if !utils.StudentRequestLooksLikeApp(deviceName, userAgent) {
			continue
		}
		if hasApp {
			continue
		}
		if err := db.Model(&models.StudentSession{}).
			Where("id = ?", session.ID).
			Update("client_type", models.StudentSessionClientApp).Error; err != nil {
			return err
		}
		hasApp = true
	}
	return nil
}

func validateStudentSession(db *gorm.DB, studentID uint, sessionID string) (*models.StudentSession, error) {
	var session models.StudentSession
	err := db.Where("student_id = ? AND session_id = ?", studentID, sessionID).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func touchStudentSession(db *gorm.DB, sessionID string) {
	_ = db.Model(&models.StudentSession{}).
		Where("session_id = ?", sessionID).
		Update("last_seen_at", time.Now()).Error
}

func getStudentSessionsForAdmin(db *gorm.DB, studentID uint) []models.StudentSession {
	var sessions []models.StudentSession
	if err := db.Where("student_id = ?", studentID).
		Order("last_seen_at DESC").
		Find(&sessions).Error; err != nil {
		return nil
	}
	return sessions
}

func sessionInputFromRequest(c *gin.Context, deviceID string, deviceName *string, clientType *string) studentSessionInput {
	ua := strings.TrimSpace(c.GetHeader("User-Agent"))
	return studentSessionInput{
		DeviceID:   deviceID,
		DeviceName: deviceName,
		ClientType: clientType,
		UserAgent:  ua,
		IPAddress:  strings.TrimSpace(c.ClientIP()),
	}
}

// resolveClientType classifies a student login into "web" or "app".
// Supports explicit client_type from updated clients and auto-detects already-installed
// mobile app builds from their device_name / native HTTP User-Agent.
func resolveClientType(explicit *string, deviceName *string, userAgent string) string {
	if explicit != nil {
		switch strings.ToLower(strings.TrimSpace(*explicit)) {
		case models.StudentSessionClientApp, "mobile", "android", "ios":
			return models.StudentSessionClientApp
		case models.StudentSessionClientWeb, "browser":
			return models.StudentSessionClientWeb
		}
	}

	name := ""
	if deviceName != nil {
		name = *deviceName
	}
	if utils.StudentRequestLooksLikeApp(name, userAgent) {
		return models.StudentSessionClientApp
	}

	return models.StudentSessionClientWeb
}

func resolveDeviceName(deviceName *string, userAgent string) string {
	if deviceName != nil {
		name := strings.TrimSpace(*deviceName)
		if name != "" {
			return truncateString(name, 255)
		}
	}
	return truncateString(describeUserAgent(userAgent), 255)
}

func describeUserAgent(userAgent string) string {
	ua := strings.ToLower(userAgent)
	if ua == "" {
		return "Unknown device"
	}

	platform := "Unknown"
	switch {
	case strings.Contains(ua, "iphone"):
		platform = "iPhone"
	case strings.Contains(ua, "ipad"):
		platform = "iPad"
	case strings.Contains(ua, "android"):
		platform = "Android"
	case strings.Contains(ua, "windows"):
		platform = "Windows"
	case strings.Contains(ua, "mac os") || strings.Contains(ua, "macintosh"):
		platform = "Mac"
	case strings.Contains(ua, "linux"):
		platform = "Linux"
	}

	browser := "Browser"
	switch {
	case strings.Contains(ua, "edg/"):
		browser = "Edge"
	case strings.Contains(ua, "chrome/") && !strings.Contains(ua, "edg/"):
		browser = "Chrome"
	case strings.Contains(ua, "safari/") && !strings.Contains(ua, "chrome/"):
		browser = "Safari"
	case strings.Contains(ua, "firefox/"):
		browser = "Firefox"
	}

	return browser + " on " + platform
}

func truncateString(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}
