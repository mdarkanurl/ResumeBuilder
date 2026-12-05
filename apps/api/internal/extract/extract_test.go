package extract

import (
	"context"
	"testing"
)

func TestTextRejectsInvalidPDF(t *testing.T) {
	if _, err := Text(context.Background(), []byte("not a pdf")); err == nil {
		t.Fatal("expected an error for invalid PDF content")
	}
}
