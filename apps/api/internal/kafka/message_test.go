package kafka

import (
	"bytes"
	"testing"
	"time"

	"github.com/mdarkanurl/ResumeBuilder/apps/api/internal/service"
)

func TestMessageRoundTrip(t *testing.T) {
	uploadedAt := time.Date(2026, 12, 5, 10, 30, 0, 0, time.UTC)
	content := []byte("%PDF-1.7\nresume bytes\n")
	event := service.ResumeUploadedEvent{
		Filename:       "resume.pdf",
		Location:       "s3://resumes/resume.pdf",
		JobDescription: "senior backend engineer, Go and Kafka",
		Content:        content,
		UploadedAt:     uploadedAt,
	}

	decoded, err := decodeMessage(encodeMessage(event))
	if err != nil {
		t.Fatalf("decodeMessage: %v", err)
	}

	if decoded.Filename != event.Filename {
		t.Errorf("filename = %q, want %q", decoded.Filename, event.Filename)
	}
	if decoded.Location != event.Location {
		t.Errorf("location = %q, want %q", decoded.Location, event.Location)
	}
	if decoded.JobDescription != event.JobDescription {
		t.Errorf("job description = %q, want %q", decoded.JobDescription, event.JobDescription)
	}
	if !bytes.Equal(decoded.Content, content) {
		t.Errorf("content = %q, want %q", decoded.Content, content)
	}
	if !decoded.UploadedAt.Equal(uploadedAt) {
		t.Errorf("uploaded at = %s, want %s", decoded.UploadedAt, uploadedAt)
	}
	if decoded.Size() != int64(len(content)) {
		t.Errorf("size = %d, want %d", decoded.Size(), len(content))
	}
}

func TestDecodeMessageRejectsMissingMetadata(t *testing.T) {
	valid := encodeMessage(service.ResumeUploadedEvent{
		Filename:   "resume.pdf",
		Content:    []byte("%PDF-1.7"),
		UploadedAt: time.Now().UTC(),
	})

	noContent := valid
	noContent.Value = nil
	if _, err := decodeMessage(noContent); err == nil {
		t.Error("expected an error for an empty payload")
	}

	noFilename := valid
	noFilename.Headers = valid.Headers[1:]
	if _, err := decodeMessage(noFilename); err == nil {
		t.Error("expected an error for a missing filename header")
	}
}
