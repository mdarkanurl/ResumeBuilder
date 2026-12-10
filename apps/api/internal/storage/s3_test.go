package storage

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestSaveUsesUniqueKeyAndPathStylePut(t *testing.T) {
	var (
		gotMethod      string
		gotPath        string
		gotBody        string
		gotContentType string
		gotFilename    string
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotContentType = r.Header.Get("Content-Type")
		gotFilename = r.Header.Get("X-Amz-Meta-Original-Filename")
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		gotBody = string(body)
		w.Header().Set("ETag", `"test-etag"`)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	store, err := NewS3(context.Background(), Config{
		Endpoint:        server.URL,
		Region:          "us-east-1",
		Bucket:          "resumes",
		AccessKeyID:     "test-key",
		SecretAccessKey: "test-secret",
		ForcePathStyle:  true,
	})
	if err != nil {
		t.Fatalf("NewS3: %v", err)
	}

	content := []byte("%PDF-1.7\nresume\n")
	key, location, err := store.Save(context.Background(), "my resume.pdf", content)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}

	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if !strings.HasPrefix(gotPath, "/resumes/") || !strings.HasSuffix(gotPath, ".pdf") {
		t.Errorf("path = %q, want /resumes/<uuid>.pdf", gotPath)
	}
	id := strings.TrimSuffix(strings.TrimPrefix(gotPath, "/resumes/"), ".pdf")
	if _, err := uuid.Parse(id); err != nil {
		t.Errorf("object key %q is not a UUID: %v", id, err)
	}
	if gotContentType != "application/pdf" {
		t.Errorf("content type = %q, want application/pdf", gotContentType)
	}
	if gotFilename != "my resume.pdf" {
		t.Errorf("original filename metadata = %q, want %q", gotFilename, "my resume.pdf")
	}
	if gotBody != string(content) {
		t.Errorf("body = %q, want %q", gotBody, content)
	}
	if location != "s3://resumes/"+key {
		t.Errorf("location = %q, want s3://resumes/%s", location, key)
	}
}

func TestSaveGeneratesDifferentKeys(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"test-etag"`)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	store, err := NewS3(context.Background(), Config{
		Endpoint:        server.URL,
		Region:          "us-east-1",
		Bucket:          "resumes",
		AccessKeyID:     "test-key",
		SecretAccessKey: "test-secret",
		ForcePathStyle:  true,
	})
	if err != nil {
		t.Fatalf("NewS3: %v", err)
	}

	first, _, err := store.Save(context.Background(), "resume.pdf", []byte("%PDF-1.7\n"))
	if err != nil {
		t.Fatalf("first Save: %v", err)
	}
	second, _, err := store.Save(context.Background(), "resume.pdf", []byte("%PDF-1.7\n"))
	if err != nil {
		t.Fatalf("second Save: %v", err)
	}
	if first == second {
		t.Errorf("both uploads got key %q, want unique keys", first)
	}
}

func TestPresignedURL(t *testing.T) {
	store, err := NewS3(context.Background(), Config{
		Endpoint:        "https://example.supabase.co/storage/v1/s3",
		Region:          "us-east-1",
		Bucket:          "resumes",
		AccessKeyID:     "test-key",
		SecretAccessKey: "test-secret",
		ForcePathStyle:  true,
	})
	if err != nil {
		t.Fatalf("NewS3: %v", err)
	}

	url, err := store.PresignedURL(context.Background(), "abc.pdf")
	if err != nil {
		t.Fatalf("PresignedURL: %v", err)
	}

	if !strings.HasPrefix(url, "https://example.supabase.co/storage/v1/s3/resumes/abc.pdf?") {
		t.Errorf("url = %q, want a presigned path-style URL", url)
	}
	if !strings.Contains(url, "X-Amz-Signature=") {
		t.Errorf("url = %q, want an X-Amz-Signature query parameter", url)
	}
}

func TestNewS3ValidatesConfig(t *testing.T) {
	if _, err := NewS3(context.Background(), Config{Bucket: "resumes", AccessKeyID: "only-key"}); err == nil {
		t.Error("expected an error for a missing secret key")
	}
	if _, err := NewS3(context.Background(), Config{}); err == nil {
		t.Error("expected an error for a missing bucket")
	}
}
