package tests

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"skillsprint_back/internal/database"
	"skillsprint_back/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestQuestionCRUDIntegration(t *testing.T) {
	db := newTestDatabase(t)
	created := createTestQuestion(t, db,
		`{"text":"  What is a goroutine?  ","topic":" Go ","difficulty":" 1 "}`)
	want := model.Question{ID: created.ID, Text: "What is a goroutine?", Topic: "Go", Difficulty: "1"}
	if created.ID <= 0 || created != want {
		t.Fatalf("unexpected created question: %+v", created)
	}

	recorder := getTestQuestion(db, created.ID)
	assertStatus(t, recorder, http.StatusOK)
	if got := decodeQuestion(t, recorder); got != want {
		t.Fatalf("saved question: got %+v, want %+v", got, want)
	}

	// A different ID in JSON must not change which record the URL selects.
	updatedBody := `{"id":999999,"text":"  What is a channel?  ","topic":" Concurrency ","difficulty":" 2 "}`
	recorder = performRequest(http.MethodPut, questionPath(created.ID), updatedBody,
		questionRoutes(db))
	assertStatus(t, recorder, http.StatusOK)
	want = model.Question{ID: created.ID, Text: "What is a channel?", Topic: "Concurrency", Difficulty: "2"}
	if got := decodeQuestion(t, recorder); got != want {
		t.Fatalf("updated question: got %+v, want %+v", got, want)
	}
	recorder = getTestQuestion(db, created.ID)
	assertStatus(t, recorder, http.StatusOK)
	if got := decodeQuestion(t, recorder); got != want {
		t.Fatalf("update was not saved: got %+v, want %+v", got, want)
	}

	recorder = deleteTestQuestion(db, created.ID)
	assertStatus(t, recorder, http.StatusNoContent)
	if recorder.Body.Len() != 0 {
		t.Fatalf("204 response must be empty, got %q", recorder.Body.String())
	}
	assertStatus(t, getTestQuestion(db, created.ID), http.StatusNotFound)
	assertStatus(t, deleteTestQuestion(db, created.ID), http.StatusNotFound)
}

func TestMissingQuestionIntegration(t *testing.T) {
	db := newTestDatabase(t)
	assertStatus(t, getTestQuestion(db, 1), http.StatusNotFound)
	recorder := performRequest(http.MethodPut, questionPath(1),
		`{"text":"Question","topic":"Go","difficulty":"1"}`,
		questionRoutes(db))
	assertStatus(t, recorder, http.StatusNotFound)
	assertStatus(t, deleteTestQuestion(db, 1), http.StatusNotFound)
}

func TestQuestionFilteringIntegration(t *testing.T) {
	db := newTestDatabase(t)
	first := createTestQuestion(t, db, `{"text":"First Go question","topic":"Go","difficulty":"1"}`)
	second := createTestQuestion(t, db, `{"text":"Geography question","topic":"Geography","difficulty":"2"}`)
	third := createTestQuestion(t, db, `{"text":"Second Go question","topic":"Go","difficulty":"3"}`)
	cases := []struct {
		name string
		path string
		want []model.Question
	}{
		{"all ordered by ID", "/api/questions", []model.Question{first, second, third}},
		{"matching topic", "/api/questions?topic=Go", []model.Question{first, third}},
		{"no matches", "/api/questions?topic=Unknown", []model.Question{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := performRequest(http.MethodGet, tc.path, "",
				questionRoutes(db))
			assertStatus(t, recorder, http.StatusOK)
			assertJSONContentType(t, recorder)
			var got []model.Question
			if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("list: got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestEmptyQuestionListIntegration(t *testing.T) {
	db := newTestDatabase(t)
	recorder := performRequest(http.MethodGet, "/api/questions", "",
		questionRoutes(db))
	assertStatus(t, recorder, http.StatusOK)
	assertJSONContentType(t, recorder)
	if got := strings.TrimSpace(recorder.Body.String()); got != "[]" {
		t.Fatalf("expected an empty JSON array, got %q", got)
	}
}

func createTestQuestion(t *testing.T, db *sql.DB, body string) model.Question {
	t.Helper()
	recorder := performRequest(http.MethodPost, "/api/questions", body,
		questionRoutes(db))
	assertStatus(t, recorder, http.StatusCreated)
	return decodeQuestion(t, recorder)
}

func getTestQuestion(db *sql.DB, id int64) *httptest.ResponseRecorder {
	return performRequest(http.MethodGet, questionPath(id), "", questionRoutes(db))
}

func deleteTestQuestion(db *sql.DB, id int64) *httptest.ResponseRecorder {
	return performRequest(http.MethodDelete, questionPath(id), "",
		questionRoutes(db))
}

func questionPath(id int64) string {
	return "/api/questions/" + strconv.FormatInt(id, 10)
}

func decodeQuestion(t *testing.T, recorder *httptest.ResponseRecorder) model.Question {
	t.Helper()
	assertJSONContentType(t, recorder)
	var question model.Question
	if err := json.Unmarshal(recorder.Body.Bytes(), &question); err != nil {
		t.Fatalf("invalid JSON response: %v; body: %s", err, recorder.Body.String())
	}
	return question
}

func assertJSONContentType(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()
	got := recorder.Header().Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(got)
	if err != nil || mediaType != "application/json" {
		t.Fatalf("expected application/json, got %q", got)
	}
}

// Each test gets a NEW database. No application tables are cleared or reused.
func newTestDatabase(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("integration test: use bash scripts/test-integration.sh or set TEST_DATABASE_URL")
	}
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid TEST_DATABASE_URL configuration")
	}
	admin := stdlib.OpenDB(*config)
	t.Cleanup(func() { _ = admin.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := admin.PingContext(ctx); err != nil {
		t.Fatalf("test PostgreSQL connection failed: %v", err)
	}
	databaseName := fmt.Sprintf("skillsprint_test_%d", time.Now().UnixNano())
	identifier := pgx.Identifier{databaseName}.Sanitize()
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+identifier+" TEMPLATE template0"); err != nil {
		t.Fatalf("cannot create isolated test database (CREATEDB permission required): %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if _, err := admin.ExecContext(cleanupCtx, "DROP DATABASE "+identifier); err != nil {
			t.Errorf("cannot drop test database %s: %v", databaseName, err)
		}
	})
	config.Database = databaseName
	db := stdlib.OpenDB(*config)
	t.Cleanup(func() { _ = db.Close() })
	err = database.Migrate(ctx, db)
	if err == nil {
		_, err = db.ExecContext(ctx, `INSERT INTO users(id,name,is_admin) VALUES (1,'Test',TRUE),(2,'Other',FALSE)`)
	}
	if err != nil {
		t.Fatalf("cannot create test table: %v", err)
	}
	return db
}
