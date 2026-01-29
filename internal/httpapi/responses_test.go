package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/herobeniyoutube/chat-api/internal/models"
)

func TestRespondOK(t *testing.T) {
	r := httptest.NewRecorder()
	body := map[string]any{"status": "ok"}

	RespondOK(r, body)

	if r.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, r.Code)
	}
	if ct := r.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("unexpected content-type: %q", ct)
	}

	var got map[string]any
	if err := json.Unmarshal(r.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to unmarshal body: %v", err)
	}
	if got["status"] != "ok" {
		t.Fatalf("unexpected body: %#v", got)
	}
}

func TestRespondNoContent(t *testing.T) {
	rec := httptest.NewRecorder()

	RespondNoContent(rec)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("expected empty body, got %q", rec.Body.String())
	}
}

func TestRespondBad(t *testing.T) {
	rec := httptest.NewRecorder()

	RespondBad(rec, "bad request")

	assertErrorResponse(t, rec, http.StatusBadRequest, "bad request")
}

func TestRespondNotFound(t *testing.T) {
	rec := httptest.NewRecorder()

	RespondNotFound(rec, "not found")

	assertErrorResponse(t, rec, http.StatusNotFound, "not found")
}

func TestRespondServerError(t *testing.T) {
	rec := httptest.NewRecorder()

	RespondServerError(rec, "boom")

	assertErrorResponse(t, rec, http.StatusInternalServerError, "boom")
}

func assertErrorResponse(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantMsg string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("expected status %d, got %d", wantStatus, rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("unexpected content-type: %q", ct)
	}

	var got models.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to unmarshal body: %v", err)
	}
	if got.Error != wantMsg {
		t.Fatalf("unexpected error message: %q", got.Error)
	}
}
