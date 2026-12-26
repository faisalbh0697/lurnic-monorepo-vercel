package course

import (
	"bytes"
	"mime/multipart"
	"net/textproto"
	"testing"
)

func TestInferResourceMIME_FromPDFFilename(t *testing.T) {
	got := InferResourceMIME("application/octet-stream", "notes.pdf", "https://cdn.example.com/notes.pdf")
	if got != "application/pdf" {
		t.Fatalf("expected application/pdf, got %q", got)
	}
}

func TestDetectUploadedFileMIME_UsesExtensionAfterUpload(t *testing.T) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="sheet.pdf"`)
	header.Set("Content-Type", "application/pdf")
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("%PDF-1.4 test")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	reader := multipart.NewReader(body, writer.Boundary())
	form, err := reader.ReadForm(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	fileHeader := form.File["file"][0]
	file, err := fileHeader.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	// Simulate UploadToBunny consuming the stream before MIME detection.
	buf := make([]byte, 64)
	_, _ = file.Read(buf)

	got := DetectUploadedFileMIME(file, fileHeader)
	if got != "application/pdf" {
		t.Fatalf("expected application/pdf, got %q", got)
	}
}

func TestResourceDownloadFileName_KeepsOriginalTitle(t *testing.T) {
	got := resourceDownloadFileName("ইসলামের ইতিহাস (1).pdf", "https://cdn.example.com/x.pdf")
	if got != "ইসলামের ইতিহাস (1).pdf" {
		t.Fatalf("unexpected filename %q", got)
	}
}

func TestContentDispositionAttachment_IncludesUTF8Name(t *testing.T) {
	got := contentDispositionAttachment("নোট.pdf")
	if got == "" || !containsAll(got, []string{"attachment;", "filename*=UTF-8''"}) {
		t.Fatalf("unexpected disposition %q", got)
	}
}

func TestContentDispositionInline_UsesInlineKind(t *testing.T) {
	got := contentDispositionInline("notes.pdf")
	if got == "" || !containsAll(got, []string{"inline;", `filename="notes.pdf"`}) {
		t.Fatalf("unexpected disposition %q", got)
	}
}

func containsAll(value string, parts []string) bool {
	for _, part := range parts {
		if !bytes.Contains([]byte(value), []byte(part)) {
			return false
		}
	}
	return true
}
