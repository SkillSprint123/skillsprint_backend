package tests

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Invalid input must be rejected before any attempt to use the database.
func TestQuestionHandlersRejectInvalidInput(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"empty body", ""},
		{"invalid JSON", `{"text":`},
		{"null", `null`},
		{"empty object", `{}`},
		{"missing text", `{"topic":"Go","difficulty":"1"}`},
		{"missing topic", `{"text":"Question","difficulty":"1"}`},
		{"missing difficulty", `{"text":"Question","topic":"Go"}`},
		{"empty text", `{"text":"","topic":"Go","difficulty":"1"}`},
		{"empty topic", `{"text":"Question","topic":"","difficulty":"1"}`},
		{"empty difficulty", `{"text":"Question","topic":"Go","difficulty":""}`},
		{"whitespace text", `{"text":"   \t\n","topic":"Go","difficulty":"1"}`},
		{"whitespace topic", `{"text":"Question","topic":"   \t\n","difficulty":"1"}`},
		{"whitespace difficulty", `{"text":"Question","topic":"Go","difficulty":"   \t\n"}`},
		{"wrong field type", `{"text":"Question","topic":"Go","difficulty":1}`},
	}
	handlers := []struct {
		name   string
		method string
		path   string
		handle http.HandlerFunc
	}{
		{"create", http.MethodPost, "/api/questions", questionRoutes(nil)},
		{"update", http.MethodPut, "/api/questions/1", questionRoutes(nil)},
	}
	for _, handler := range handlers {
		t.Run(handler.name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					recorder := performRequest(handler.method, handler.path, tc.body, handler.handle)
					assertStatus(t, recorder, http.StatusBadRequest)
				})
			}
		})
	}
}

func TestQuestionHandlersRejectInvalidID(t *testing.T) {
	routes := questionRoutes(nil)
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			for _, id := range []string{"abc", "1.5", "9223372036854775808"} {
				t.Run("id="+id, func(t *testing.T) {
					recorder := performRequest(method, "/api/questions/"+id, "", routes)
					assertStatus(t, recorder, http.StatusBadRequest)
					assertJSONContentType(t, recorder)
					var response map[string]string
					if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
						t.Fatal(err)
					}
					if response["error"] != "Invalid question ID" {
						t.Fatalf("unexpected error response: %s", recorder.Body.String())
					}
				})
			}
		})
	}
}

func TestQuestionHandlersReturnDatabaseErrors(t *testing.T) {
	// Closing a pool causes a real database/sql error without opening a connection.
	db, err := sql.Open("pgx", "host=localhost user=unused dbname=unused sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	validBody := `{"text":"Question","topic":"Go","difficulty":"1"}`
	routes := questionRoutes(db)
	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"get", http.MethodGet, "/api/questions/1", ""},
		{"list", http.MethodGet, "/api/questions", ""},
		{"create", http.MethodPost, "/api/questions", validBody},
		{"update", http.MethodPut, "/api/questions/1", validBody},
		{"delete", http.MethodDelete, "/api/questions/1", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := performRequest(tc.method, tc.path, tc.body, routes)
			assertStatus(t, recorder, http.StatusInternalServerError)
			assertJSONContentType(t, recorder)
			var response map[string]string
			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatalf("invalid JSON error response: %v", err)
			}
			if response["error"] != "Internal Server Error" {
				t.Fatalf("unexpected error response: %q", recorder.Body.String())
			}
		})
	}
}

func performRequest(method, path, body string, handle http.HandlerFunc) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	handle(recorder, request)
	return recorder
}

func assertStatus(t *testing.T, recorder *httptest.ResponseRecorder, want int) {
	t.Helper()
	if recorder.Code != want {
		t.Fatalf("expected status %d, got %d; body: %s", want, recorder.Code, recorder.Body.String())
	}
}
