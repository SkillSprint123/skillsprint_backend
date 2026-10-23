package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateQuestionRejectsWhitespace(t *testing.T) {
	body := strings.NewReader(`{"text":"   ","topic":"Go","difficulty":"1"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/questions", body)

	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	questionRoutes(nil)(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d; body: %s",
			http.StatusBadRequest,
			rec.Code,
			rec.Body.String(),
		)

	}
}
