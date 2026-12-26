package utils

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"time"

	"gorm.io/datatypes"
)

func EmptyStringToNil(s *string) *string {
	if s != nil && strings.TrimSpace(*s) == "" {
		return nil
	}
	return s
}

// DateOnlyPtr canonicalizes MySQL/TiDB DATE values for JSON.
// With parseTime=true the driver scans DATE into *string as RFC3339
// (e.g. "2026-09-04T00:00:00+06:00"); admin UI validation requires YYYY-MM-DD.
func DateOnlyPtr(v *string) *string {
	if v == nil {
		return nil
	}
	s := strings.TrimSpace(*v)
	if s == "" {
		return nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		out := t.Format("2006-01-02")
		return &out
	}
	if len(s) >= 10 && s[4] == '-' && s[7] == '-' {
		candidate := s[:10]
		if _, err := time.Parse("2006-01-02", candidate); err == nil {
			return &candidate
		}
	}
	return v
}

// TimeOnlyPtr canonicalizes TIME values to HH:MM:SS.
func TimeOnlyPtr(v *string) *string {
	if v == nil {
		return nil
	}
	s := strings.TrimSpace(*v)
	if s == "" {
		return nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		out := t.Format("15:04:05")
		return &out
	}
	for _, layout := range []string{"15:04:05", "15:04"} {
		if t, err := time.Parse(layout, s); err == nil {
			out := t.Format("15:04:05")
			return &out
		}
	}
	if len(s) >= 8 && s[2] == ':' && s[5] == ':' {
		candidate := s[:8]
		if _, err := time.Parse("15:04:05", candidate); err == nil {
			return &candidate
		}
	}
	return v
}

func ZeroToNil[T any](v *T) *T {
	if v == nil {
		return nil
	}

	switch val := any(*v).(type) {
	case string:
		if strings.TrimSpace(val) == "" {
			return nil
		}
	case bool:
		return v
	case float32, float64, int, int64, uint, uint64:
		zero := reflect.Zero(reflect.TypeOf(val)).Interface()
		if reflect.DeepEqual(val, zero) {
			return nil
		}
	case time.Time:
		if val.IsZero() {
			return nil
		}
	case []string:
		if len(val) == 0 {
			return nil
		}
	default:
		// For unsupported types, just return as-is
		return v
	}

	return v
}

func NormalizeTags(rawTags *[]string) (datatypes.JSON, error) {
	if rawTags == nil || len(*rawTags) == 0 {
		return datatypes.JSON([]byte("[]")), nil
	}

	// The first element is a JSON string itself, so unmarshal it:
	var tags []string
	err := json.Unmarshal([]byte((*rawTags)[0]), &tags)
	if err != nil {
		// fallback: marshal rawTags normally if it fails
		b, _ := json.Marshal(rawTags)
		return datatypes.JSON(b), err
	}

	// Now marshal tags back to JSON
	b, err := json.Marshal(tags)
	if err != nil {
		return datatypes.JSON(b), err
	}

	return datatypes.JSON(b), nil
}

func Slugify(title string) string {
	// Lowercase
	slug := strings.ToLower(title)

	// Replace non-alphanumeric characters with hyphens
	reg := regexp.MustCompile(`[^a-z0-9]+`)
	slug = reg.ReplaceAllString(slug, "-")

	// Trim hyphens
	slug = strings.Trim(slug, "-")

	return slug
}
