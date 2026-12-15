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
			"review_topic":" Интерфейсы в Go ","source_ids":["go-interfaces","go-interfaces","https://example.org"],"correct_options":[
			{"text":"A","explanation":"Верно"},
			{"text":"C","explanation":"Верно"}],"incorrect_options":[
			{"text":"B","explanation":"Ошибочно"},
			{"text":"D","explanation":"Ошибочно"}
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
	for _, opt := range questions[0].Options {
		if *opt.Correct != (opt.Text == "A" || opt.Text == "C") {
			t.Fatalf("incorrect mapping: %s", opt.Text)
		}
	}
	questions[0].Options[2].Correct = nil
	if err := ValidateGeneratedPractice(questions, 1); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("missing answer key returned %v", err)
	}
}

func TestPracticeRetriesOnlyMissingQuestions(t *testing.T) {
	const valid = `{"text":"First","explanation":"Explanation","correct_options":[
		{"text":"A","explanation":"Yes"},
		{"text":"C","explanation":"Yes"}],"incorrect_options":[
		{"text":"B","explanation":"No"},
		{"text":"D","explanation":"No"}]}`
	const invalid = `{"text":"First","explanation":"Explanation","correct_options":[
		{"text":"A","explanation":"Yes"}],"incorrect_options":[
		{"text":"C","explanation":"No"},
		{"text":"B","explanation":"No"},
		{"text":"D","explanation":"No"}]}`
	second := strings.Replace(valid, "First", "Second", 1)
	for _, tc := range []struct {
		name    string
		last    string
		success bool
	}{
		{"recover", second, true},
		{"exhaust attempts", invalid, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			batches := []string{invalid + "," + valid, strings.Replace(valid, "First", " FIRST ", 1), tc.last}
			client := &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				var req completionRequest
				var input struct {
					Count    int
					Excluded []string `json:"exclude_questions"`
				}
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(req.Messages[1].Content), &input); err != nil {
					t.Fatal(err)
				}
				if calls == 0 {
					if input.Count != 2 || len(input.Excluded) != 0 {
						t.Fatalf("first request: %+v", input)
					}
				} else if input.Count != 1 || len(input.Excluded) != 1 || input.Excluded[0] != "First" {
					t.Fatalf("retry: %+v", input)
				}
				if calls >= len(batches) {
					t.Fatal("too many attempts")
				}
				batch := batches[calls]
				calls++
				return reply(200, completion(`{"questions":[`+batch+`]}`)), nil
			})}
			g, err := NewGigaChat(GigaChatConfig{CloudAPIKey: "test", Client: client})
			if err != nil {
				t.Fatal(err)
			}
			got, err := g.GeneratePractice(context.Background(), "Go", "middle", 2)
			if calls != 3 {
				t.Fatalf("calls=%d, err=%v", calls, err)
			}
			if tc.success {
				if err != nil || len(got) != 2 || got[0].Text != "First" || got[1].Text != "Second" {
					t.Fatalf("got %+v, %v", got, err)
				}
			} else if !errors.Is(err, ErrUnavailable) || got != nil {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}
