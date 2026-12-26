package course

import (
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
)

func mimeFromFilename(name string) string {
	switch strings.ToLower(filepath.Ext(strings.TrimSpace(name))) {
	case ".pdf":
		return "application/pdf"
	case ".doc":
		return "application/msword"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".zip":
		return "application/zip"
	default:
		return ""
	}
}

// DetectUploadedFileMIME reads the file header after rewinding. Upload consumes
// the stream, so DetectContentType on the leftover bytes always looked empty.
func DetectUploadedFileMIME(file multipart.File, header *multipart.FileHeader) string {
	if file != nil {
		if seeker, ok := file.(io.Seeker); ok {
			_, _ = seeker.Seek(0, io.SeekStart)
		}
	}

	detected := ""
	if file != nil {
		buf := make([]byte, 512)
		n, _ := file.Read(buf)
		if n > 0 {
			detected = http.DetectContentType(buf[:n])
		}
		if seeker, ok := file.(io.Seeker); ok {
			_, _ = seeker.Seek(0, io.SeekStart)
		}
	}

	if header != nil {
		if extMime := mimeFromFilename(header.Filename); extMime != "" {
			return extMime
		}
		headerType := strings.TrimSpace(header.Header.Get("Content-Type"))
		if headerType != "" && !strings.EqualFold(headerType, "application/octet-stream") {
			return headerType
		}
	}

	if detected != "" && !strings.EqualFold(detected, "application/octet-stream") {
		return detected
	}
	return "application/octet-stream"
}

// InferResourceMIME repairs stored octet-stream values using the original filename or URL.
func InferResourceMIME(stored, title, filePath string) string {
	stored = strings.TrimSpace(stored)
	if stored != "" && !strings.EqualFold(stored, "application/octet-stream") {
		return stored
	}
	if mime := mimeFromFilename(title); mime != "" {
		return mime
	}
	if mime := mimeFromFilename(filePath); mime != "" {
		return mime
	}
	if stored != "" {
		return stored
	}
	return "application/octet-stream"
}
