package course

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"
	"unicode"

	"dashlearn/internal/models"

	"gorm.io/gorm"
)

var ErrDownloadResourceNotFound = errors.New("resource not found")

type LessonResourceDownload struct {
	FileURL     string
	FileName    string
	ContentType string
}

func (s *DownloadService) ResolveLessonResourceDownload(
	tenantID, studentID uint,
	slug string,
	lessonID, resourceID uint,
) (*LessonResourceDownload, error) {
	course, err := s.loadCourseForResourceDownload(tenantID, studentID, slug, lessonID)
	if err != nil {
		return nil, err
	}

	if _, err := s.loadPublishedLesson(course.ID, lessonID); err != nil {
		return nil, err
	}

	var resource models.LessonResource
	if err := s.db.
		Where("id = ? AND course_id = ? AND lesson_id = ?", resourceID, course.ID, lessonID).
		First(&resource).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDownloadResourceNotFound
		}
		return nil, err
	}

	fileURL := strings.TrimSpace(resource.FilePath)
	if fileURL == "" {
		return nil, ErrDownloadResourceNotFound
	}

	return &LessonResourceDownload{
		FileURL:     fileURL,
		FileName:    resourceDownloadFileName(resource.Title, fileURL),
		ContentType: InferResourceMIME(resource.MimeType, resource.Title, fileURL),
	}, nil
}

func (s *DownloadService) loadCourseForResourceDownload(
	tenantID, studentID uint,
	slug string,
	lessonID uint,
) (*models.CourseDetails, error) {
	var course models.CourseDetails
	if err := s.db.Where("tenant_id = ? AND slug = ?", tenantID, slug).First(&course).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDownloadCourseNotFound
		}
		return nil, err
	}

	var enrolled int64
	if err := s.db.Model(&models.Enrollment{}).
		Where("tenant_id = ? AND student_id = ? AND course_id = ?", tenantID, studentID, course.ID).
		Count(&enrolled).Error; err != nil {
		return nil, err
	}
	if enrolled > 0 {
		return &course, nil
	}

	var publicCount int64
	if err := s.db.Table("course_lessons AS l").
		Joins("JOIN course_chapters AS ch ON ch.id = l.chapter_id").
		Where(
			"l.id = ? AND ch.course_id = ? AND l.is_published = ? AND l.is_public = ?",
			lessonID, course.ID, true, true,
		).
		Count(&publicCount).Error; err != nil {
		return nil, err
	}
	if publicCount == 0 {
		return nil, ErrDownloadNotEnrolled
	}
	return &course, nil
}

func resourceDownloadFileName(title, fileURL string) string {
	name := strings.TrimSpace(title)
	if name == "" {
		if parsed, err := url.Parse(fileURL); err == nil {
			name = path.Base(parsed.Path)
		}
	}
	name = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		if unicode.IsSpace(r) {
			return ' '
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == "/" {
		return "lesson-material"
	}
	return name
}

func contentDispositionAttachment(fileName string) string {
	return contentDisposition("attachment", fileName)
}

func contentDispositionInline(fileName string) string {
	return contentDisposition("inline", fileName)
}

func contentDisposition(kind, fileName string) string {
	if kind != "inline" {
		kind = "attachment"
	}
	ascii := strings.Map(func(r rune) rune {
		if r > 127 || r < 32 || r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, fileName)
	ascii = strings.TrimSpace(ascii)
	if ascii == "" {
		ascii = "lesson-material"
	}
	return fmt.Sprintf(
		`%s; filename="%s"; filename*=UTF-8''%s`,
		kind,
		ascii,
		url.PathEscape(fileName),
	)
}
