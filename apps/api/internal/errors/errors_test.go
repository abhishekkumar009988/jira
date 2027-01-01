package errors

import (
	stderrors "errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteErrorNeverLeaksCause(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, Internal(stderrors.New("pq: password authentication failed for superuser")), "req-1")
	if rec.Code != 500 {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "superuser") || strings.Contains(body, "pq:") {
		t.Fatalf("error envelope leaked internal cause: %s", body)
	}
	if !strings.Contains(body, "req-1") {
		t.Fatalf("missing requestId in envelope: %s", body)
	}
}
