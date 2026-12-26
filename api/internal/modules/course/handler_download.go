package course

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"dashlearn/internal/apiresponse"
	"dashlearn/internal/utils"

	"github.com/gin-gonic/gin"
)

func (h *CourseHandler) DownloadLesson(c *gin.Context) {
	slug := c.Param("slug")
	tenantID := c.GetUint("tenant_id")
	studentID := c.GetUint("user_id")

	lessonID, err := strconv.ParseUint(c.Param("lessonId"), 10, 64)
	if err != nil || lessonID == 0 {
		apiresponse.Error(c, http.StatusNotFound, "Lesson not found", "LESSON_NOT_FOUND")
		return
	}

	result, err := h.downloadService.ResolveLessonDownload(tenantID, studentID, slug, uint(lessonID))
	if err != nil {
		switch err {
		case ErrDownloadCourseNotFound, ErrDownloadLessonNotFound:
			apiresponse.Error(c, http.StatusNotFound, "Lesson not found", "LESSON_NOT_FOUND")
		case ErrDownloadNotEnrolled:
			apiresponse.Forbidden(c, "You must be enrolled in this course", "NOT_ENROLLED")
		case ErrDownloadNotDownloadable:
			apiresponse.Error(c, http.StatusUnprocessableEntity, "This lesson cannot be downloaded offline", "NOT_DOWNLOADABLE")
		default:
			apiresponse.Error(c, http.StatusInternalServerError, "Failed to prepare download", "INTERNAL_ERROR")
		}
		return
	}

	if c.Query("format") == "json" {
		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"download_url": result.RedirectURL,
				"file_name":    result.FileName,
				"content_type": result.ContentType,
			},
		})
		return
	}

	c.Header("Content-Disposition", "attachment; filename=\""+result.FileName+"\"")
	c.Redirect(http.StatusFound, result.RedirectURL)
}

func (h *CourseHandler) DownloadLessonResource(c *gin.Context) {
	slug := c.Param("slug")
	tenantID := c.GetUint("tenant_id")
	studentID := c.GetUint("user_id")

	lessonID, err := strconv.ParseUint(c.Param("lessonId"), 10, 64)
	if err != nil || lessonID == 0 {
		apiresponse.Error(c, http.StatusNotFound, "Lesson not found", "LESSON_NOT_FOUND")
		return
	}
	resourceID, err := strconv.ParseUint(c.Param("resourceId"), 10, 64)
	if err != nil || resourceID == 0 {
		apiresponse.Error(c, http.StatusNotFound, "Resource not found", "RESOURCE_NOT_FOUND")
		return
	}

	result, err := h.downloadService.ResolveLessonResourceDownload(
		tenantID, studentID, slug, uint(lessonID), uint(resourceID),
	)
	if err != nil {
		switch err {
		case ErrDownloadCourseNotFound, ErrDownloadLessonNotFound:
			apiresponse.Error(c, http.StatusNotFound, "Lesson not found", "LESSON_NOT_FOUND")
		case ErrDownloadResourceNotFound:
			apiresponse.Error(c, http.StatusNotFound, "Resource not found", "RESOURCE_NOT_FOUND")
		case ErrDownloadNotEnrolled:
			apiresponse.Forbidden(c, "You must be enrolled in this course", "NOT_ENROLLED")
		default:
			apiresponse.Error(c, http.StatusInternalServerError, "Failed to prepare download", "INTERNAL_ERROR")
		}
		return
	}

	if c.Query("format") == "json" {
		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"download_url": result.FileURL,
				"file_name":    result.FileName,
				"content_type": result.ContentType,
			},
		})
		return
	}

	obj, err := utils.OpenStoredObject(result.FileURL)
	if err != nil {
		apiresponse.Error(c, http.StatusInternalServerError, "Failed to download file", "INTERNAL_ERROR")
		return
	}
	defer obj.Body.Close()

	contentType := result.ContentType
	if contentType == "" || strings.EqualFold(contentType, "application/octet-stream") {
		if obj.ContentType != "" {
			contentType = obj.ContentType
		}
	}

	disposition := contentDispositionAttachment(result.FileName)
	if strings.EqualFold(c.Query("disposition"), "inline") {
		disposition = contentDispositionInline(result.FileName)
	}
	c.Header("Content-Disposition", disposition)
	c.Header("Content-Type", contentType)
	c.Header("X-Content-Type-Options", "nosniff")
	if obj.ContentLength > 0 {
		c.Header("Content-Length", strconv.FormatInt(obj.ContentLength, 10))
	}
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, obj.Body)
}
