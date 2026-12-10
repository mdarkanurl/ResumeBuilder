package service

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func validJobDescription() string {
	return strings.Repeat("job description ", 39) + "job description"
}

type fakeStorage struct {
	trace    *[]string
	filename string
	content  []byte
	saveErr  error
	url      string
	urlErr   error
}

func (s *fakeStorage) Save(_ context.Context, filename string, content []byte) (string, string, error) {
	if s.trace != nil {
		*s.trace = append(*s.trace, "store")
	}
	s.filename = filename
	s.content = content
	if s.saveErr != nil {
		return "", "", s.saveErr
	}
	key := "generated-key.pdf"
	return key, "s3://resumes/" + key, nil
}

func (s *fakeStorage) PresignedURL(_ context.Context, key string) (string, error) {
	if s.trace != nil {
		*s.trace = append(*s.trace, "presign")
	}
	if s.urlErr != nil {
		return "", s.urlErr
	}
	if s.url != "" {
		return s.url, nil
	}
	return "https://storage.example/" + key, nil
}

type capturePublisher struct {
	trace  *[]string
	events []ResumeUploadedEvent
	err    error
}

func (p *capturePublisher) PublishResumeUploaded(_ context.Context, event ResumeUploadedEvent) error {
	if p.trace != nil {
		*p.trace = append(*p.trace, "publish")
	}
	p.events = append(p.events, event)
	return p.err
}

func TestUploadStoresPDFThenPublishes(t *testing.T) {
	var trace []string
	store := &fakeStorage{trace: &trace}
	publisher := &capturePublisher{trace: &trace}
	svc := NewResumeService(store, publisher)
	content := []byte("%PDF-1.7\nresume bytes\n")
	jobDescription := validJobDescription()

	result, err := svc.Upload(context.Background(), "../resume.pdf", jobDescription, bytes.NewReader(content))
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}

	wantTrace := []string{"store", "presign", "publish"}
	if len(trace) != len(wantTrace) {
		t.Fatalf("order = %v, want %v", trace, wantTrace)
	}
	for i := range wantTrace {
		if trace[i] != wantTrace[i] {
			t.Fatalf("order = %v, want %v", trace, wantTrace)
		}
	}
	if store.filename != "resume.pdf" {
		t.Errorf("stored filename = %q, want %q", store.filename, "resume.pdf")
	}
	if !bytes.Equal(store.content, content) {
		t.Errorf("stored content = %q, want %q", store.content, content)
	}
	if result.Filename != "resume.pdf" {
		t.Errorf("filename = %q, want %q", result.Filename, "resume.pdf")
	}
	if result.Size != int64(len(content)) {
		t.Errorf("size = %d, want %d", result.Size, len(content))
	}
	if result.ResumeURL != "https://storage.example/generated-key.pdf" {
		t.Errorf("resume url = %q, want https://storage.example/generated-key.pdf", result.ResumeURL)
	}
	if len(publisher.events) != 1 {
		t.Fatalf("published %d events, want 1", len(publisher.events))
	}
	event := publisher.events[0]
	if !bytes.Equal(event.Content, content) {
		t.Errorf("published content = %q, want %q", event.Content, content)
	}
	if event.Location != "s3://resumes/generated-key.pdf" {
		t.Errorf("published location = %q, want s3://resumes/generated-key.pdf", event.Location)
	}
	if event.JobDescription != jobDescription {
		t.Errorf("published job description = %q, want %q", event.JobDescription, jobDescription)
	}
}

func TestUploadRequiresJobDescription(t *testing.T) {
	var trace []string
	svc := NewResumeService(&fakeStorage{trace: &trace}, &capturePublisher{trace: &trace})

	_, err := svc.Upload(context.Background(), "resume.pdf", "   ", bytes.NewReader([]byte("%PDF-1.7\n")))
	if !errors.Is(err, ErrJobDescriptionRequired) {
		t.Fatalf("Upload error = %v, want ErrJobDescriptionRequired", err)
	}
	if len(trace) != 0 {
		t.Errorf("side effects = %v, want none", trace)
	}
}

func TestUploadRejectsShortJobDescription(t *testing.T) {
	var trace []string
	svc := NewResumeService(&fakeStorage{trace: &trace}, &capturePublisher{trace: &trace})

	_, err := svc.Upload(context.Background(), "resume.pdf", strings.Repeat("a", MinJobDescriptionLength-1), bytes.NewReader([]byte("%PDF-1.7\n")))
	if !errors.Is(err, ErrJobDescriptionTooShort) {
		t.Fatalf("Upload error = %v, want ErrJobDescriptionTooShort", err)
	}
	if len(trace) != 0 {
		t.Errorf("side effects = %v, want none", trace)
	}
}

func TestUploadAcceptsJobDescriptionAtMinimumLength(t *testing.T) {
	var trace []string
	svc := NewResumeService(&fakeStorage{trace: &trace}, &capturePublisher{trace: &trace})

	if _, err := svc.Upload(context.Background(), "resume.pdf", strings.Repeat("a", MinJobDescriptionLength), bytes.NewReader([]byte("%PDF-1.7\n"))); err != nil {
		t.Fatalf("Upload: %v", err)
	}
}

func TestUploadRejectsNonPDF(t *testing.T) {
	var trace []string
	svc := NewResumeService(&fakeStorage{trace: &trace}, &capturePublisher{trace: &trace})

	_, err := svc.Upload(context.Background(), "notes.txt", validJobDescription(), bytes.NewReader([]byte("hello")))
	if !errors.Is(err, ErrNotPDF) {
		t.Fatalf("Upload error = %v, want ErrNotPDF", err)
	}
	if len(trace) != 0 {
		t.Errorf("side effects = %v, want none", trace)
	}
}

func TestUploadDoesNotPublishWhenStorageFails(t *testing.T) {
	storeErr := errors.New("storage unavailable")
	var trace []string
	store := &fakeStorage{trace: &trace, saveErr: storeErr}
	publisher := &capturePublisher{trace: &trace}
	svc := NewResumeService(store, publisher)

	_, err := svc.Upload(context.Background(), "resume.pdf", validJobDescription(), bytes.NewReader([]byte("%PDF-1.7\n")))
	if !errors.Is(err, storeErr) {
		t.Fatalf("Upload error = %v, want %v", err, storeErr)
	}
	if len(trace) != 1 || trace[0] != "store" {
		t.Errorf("side effects = %v, want [store]", trace)
	}
	if len(publisher.events) != 0 {
		t.Errorf("published %d events, want 0", len(publisher.events))
	}
}

func TestUploadDoesNotPublishWhenPresignFails(t *testing.T) {
	urlErr := errors.New("presign failed")
	var trace []string
	store := &fakeStorage{trace: &trace, urlErr: urlErr}
	publisher := &capturePublisher{trace: &trace}
	svc := NewResumeService(store, publisher)

	_, err := svc.Upload(context.Background(), "resume.pdf", validJobDescription(), bytes.NewReader([]byte("%PDF-1.7\n")))
	if !errors.Is(err, urlErr) {
		t.Fatalf("Upload error = %v, want %v", err, urlErr)
	}
	if len(publisher.events) != 0 {
		t.Errorf("published %d events, want 0", len(publisher.events))
	}
}

func TestUploadFailsWhenPublishFails(t *testing.T) {
	publishErr := errors.New("kafka unavailable")
	store := &fakeStorage{}
	svc := NewResumeService(store, &capturePublisher{err: publishErr})

	_, err := svc.Upload(context.Background(), "resume.pdf", validJobDescription(), bytes.NewReader([]byte("%PDF-1.7\n")))
	if !errors.Is(err, publishErr) {
		t.Fatalf("Upload error = %v, want %v", err, publishErr)
	}
	if store.content == nil {
		t.Error("expected the PDF to be stored before the failed publish")
	}
}
