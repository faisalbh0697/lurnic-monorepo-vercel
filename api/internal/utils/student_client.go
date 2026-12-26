package utils

import "strings"

// StudentRequestLooksLikeApp reports whether a student client is the native
// mobile app. Browser sessions and server-side axios logins must stay "web".
func StudentRequestLooksLikeApp(deviceName, userAgent string) bool {
	dn := strings.ToLower(strings.TrimSpace(deviceName))
	if dn != "" && (strings.Contains(dn, "minar academy") ||
		strings.Contains(dn, "mobile app") ||
		strings.Contains(dn, "android app") ||
		strings.Contains(dn, "ios app")) {
		return true
	}

	ua := strings.ToLower(strings.TrimSpace(userAgent))
	if ua == "" {
		return false
	}
	if studentUserAgentLooksLikeBrowser(ua) {
		return false
	}
	return strings.Contains(ua, "okhttp") ||
		strings.Contains(ua, "expo") ||
		strings.Contains(ua, "reactnative") ||
		strings.Contains(ua, "dalvik") ||
		strings.Contains(ua, "cfnetwork") ||
		strings.Contains(ua, "minaracademy")
}

func studentUserAgentLooksLikeBrowser(ua string) bool {
	return strings.Contains(ua, "mozilla/") &&
		(strings.Contains(ua, "chrome/") ||
			strings.Contains(ua, "safari/") ||
			strings.Contains(ua, "firefox/") ||
			strings.Contains(ua, "edg/"))
}
