package service

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

type fakeStorage struct {
	trace    *[]string
	filename string
	content  []byte
	err      error
}

func (s *fakeStorage) Save(_ context.Context, filename string, content []byte) (string, error) {
	if s.trace != nil {
		*s.trace = append(*s.trace, "store")
	}
	s.filename = filename
	s.content = content
	if s.err != nil {
		return "", s.err
	}
	return "s3://resumes/" + filename, nil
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

	result, err := svc.Upload(context.Background(), "../resume.pdf", bytes.NewReader(content))
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}

	if len(trace) != 2 || trace[0] != "store" || trace[1] != "publish" {
		t.Errorf("order = %v, want [store publish]", trace)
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
	if len(publisher.events) != 1 {
		t.Fatalf("published %d events, want 1", len(publisher.events))
	}
	event := publisher.events[0]
	if !bytes.Equal(event.Content, content) {
		t.Errorf("published content = %q, want %q", event.Content, content)
	}
	if event.Location != "s3://resumes/resume.pdf" {
		t.Errorf("published location = %q, want s3://resumes/resume.pdf", event.Location)
	}
}

func TestUploadRejectsNonPDF(t *testing.T) {
	var trace []string
	store := &fakeStorage{trace: &trace}
	publisher := &capturePublisher{trace: &trace}
	svc := NewResumeService(store, publisher)

	_, err := svc.Upload(context.Background(), "notes.txt", bytes.NewReader([]byte("hello")))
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
	store := &fakeStorage{trace: &trace, err: storeErr}
	publisher := &capturePublisher{trace: &trace}
	svc := NewResumeService(store, publisher)

	_, err := svc.Upload(context.Background(), "resume.pdf", bytes.NewReader([]byte("%PDF-1.7\n")))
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

func TestUploadFailsWhenPublishFails(t *testing.T) {
	publishErr := errors.New("kafka unavailable")
	store := &fakeStorage{}
	svc := NewResumeService(store, &capturePublisher{err: publishErr})

	_, err := svc.Upload(context.Background(), "resume.pdf", bytes.NewReader([]byte("%PDF-1.7\n")))
	if !errors.Is(err, publishErr) {
		t.Fatalf("Upload error = %v, want %v", err, publishErr)
	}
	if store.content == nil {
		t.Error("expected the PDF to be stored before the failed publish")
	}
}
