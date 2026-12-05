package storage

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestObjectKey(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{in: "resume.pdf", want: "resume.pdf"},
		{in: "  resume.pdf  ", want: "resume.pdf"},
		{in: "../resume.pdf", want: "resume.pdf"},
		{in: `..\resume.pdf`, want: "resume.pdf"},
		{in: "folder/resume.pdf", want: "resume.pdf"},
		{in: "", wantErr: true},
		{in: ".", wantErr: true},
		{in: "..", wantErr: true},
		{in: "/", wantErr: true},
	}

	for _, tt := range tests {
		got, err := objectKey(tt.in)
		if tt.wantErr {
			if err == nil {
				t.Errorf("objectKey(%q) = %q, want an error", tt.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("objectKey(%q): %v", tt.in, err)
			continue
		}
		if got != tt.want {
			t.Errorf("objectKey(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestSaveUsesPathStylePut(t *testing.T) {
	var (
		gotMethod      string
		gotPath        string
		gotBody        string
		gotContentType string
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotContentType = r.Header.Get("Content-Type")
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
	location, err := store.Save(context.Background(), "../my resume.pdf", content)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}

	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if want := "/resumes/my resume.pdf"; gotPath != want {
		t.Errorf("path = %q, want %q", gotPath, want)
	}
	if gotContentType != "application/pdf" {
		t.Errorf("content type = %q, want application/pdf", gotContentType)
	}
	if gotBody != string(content) {
		t.Errorf("body = %q, want %q", gotBody, content)
	}
	if want := "s3://resumes/my resume.pdf"; location != want {
		t.Errorf("location = %q, want %q", location, want)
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
