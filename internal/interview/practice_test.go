package interview

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestGigaChatGeneratesMultiSelectPractice(t *testing.T) {
	client := &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		var request completionRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		var input struct {
			Topic         string          `json:"topic"`
			Difficulty    string          `json:"difficulty"`
			Count         int             `json:"count"`
			Documentation []documentation `json:"documentation"`
		}
		if len(request.Messages) != 2 || !strings.Contains(request.Messages[0].Content, "два или три") ||
			json.Unmarshal([]byte(request.Messages[1].Content), &input) != nil ||
			input.Topic != "Go" || input.Difficulty != "senior" || input.Count != 1 ||
			len(input.Documentation) == 0 || strings.Contains(request.Messages[1].Content, "https://") {
			t.Fatalf("unexpected practice prompt or settings: %+v", request.Messages)
		}
		return reply(200, completion(`{"questions":[{"text":"Какие варианты верны?","explanation":"Смотри на набор методов.",
			"review_topic":" Интерфейсы в Go ","source_ids":["go-interfaces","go-interfaces","https://example.org"],"options":[
			{"text":"A","is_correct":true,"explanation":"Верно"},
			{"text":"B","is_correct":false,"explanation":"Ошибочно"},
			{"text":"C","is_correct":true,"explanation":"Верно"},
			{"text":"D","is_correct":false,"explanation":"Ошибочно"}
		]}]}`)), nil
	})}
	provider, err := NewGigaChat(GigaChatConfig{CloudAPIKey: "test-key", Client: client})
	if err != nil {
		t.Fatal(err)
	}
	questions, err := provider.GeneratePractice(context.Background(), "Go", "senior", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateGeneratedPractice(questions, 1); err != nil {
		t.Fatal(err)
	}
	if q := questions[0]; q.ReviewTopic != "Интерфейсы в Go" || len(q.SourceIDs) != 1 || q.SourceIDs[0] != "go-interfaces" {
		t.Fatalf("unexpected normalized review metadata: %+v", q)
	}
	questions[0].Options[2].Correct = nil
	if err := ValidateGeneratedPractice(questions, 1); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("missing answer key returned %v", err)
	}
}
