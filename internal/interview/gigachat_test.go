package interview

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"skillsprint_back/internal/model"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func reply(code int, v any) *http.Response {
	b, _ := json.Marshal(v)
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(string(b))), Header: make(http.Header)}
}

func completion(content string) any {
	return map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": content}}}}
}

func TestGigaChatOAuthRefreshAndStructuredEvaluation(t *testing.T) {
	oauth, calls := 0, 0
	client := &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/oauth" {
			oauth++
			if r.Header.Get("Authorization") != "Basic secret" || len(r.Header.Get("RqUID")) != 36 {
				t.Error("invalid OAuth headers")
			}
			b, _ := io.ReadAll(r.Body)
			if string(b) != "scope=GIGACHAT_API_PERS" {
				t.Errorf("scope body=%s", b)
			}
			expires := time.Now().Add(30 * time.Minute)
			expiresAt := expires.UnixMilli()
			if oauth == 2 {
				expiresAt = expires.Unix()
			}
			return reply(200, map[string]any{"access_token": "token", "expires_at": expiresAt}), nil
		}
		calls++
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer token" {
			t.Error("invalid completion request")
		}
		var payload completionRequest
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode completion request: %v", err)
		}
		if payload.Model != "GigaChat-2" {
			t.Errorf("default model = %q, want GigaChat-2", payload.Model)
		}
		format := payload.ResponseFormat
		if format == nil || format.Type != "json_schema" || !format.Strict || !strings.Contains(string(format.Schema), `"score"`) {
			t.Errorf("expected a strict evaluation schema, got %+v", format)
		}
		if calls == 1 {
			return reply(401, map[string]string{"error": "expired"}), nil
		}
		var input evaluationInput
		if err := json.Unmarshal([]byte(payload.Messages[1].Content), &input); err != nil {
			t.Fatal(err)
		}
		if len(input.Documentation) != 1 || input.Documentation[0].ID != "js-closures" ||
			strings.Contains(payload.Messages[1].Content, "https://") {
			t.Fatalf("unexpected documentation input: %s", payload.Messages[1].Content)
		}
		return reply(200, completion("```json\n"+`{
			"feedback":"Уточни, где создаётся окружение.","score":82,"verdict":"partial",
			"topic":"Замыкания в JavaScript","explanation":"Замыкание сохраняет доступ к окружению функции.",
			"code":"", "source_ids":["js-closures","https://example.com/fake","js-closures","go-context"]
		}`+"\n```")), nil
	})}
	provider, err := NewGigaChat(GigaChatConfig{Credentials: "secret", OAuthURL: "http://test/oauth", Client: client})
	if err != nil {
		t.Fatal(err)
	}
	result, err := provider.Evaluate(context.Background(), "Как работают замыкания?", "Здесь указан context")
	if err != nil || result.Score == nil || *result.Score != 82 || result.Review == nil ||
		result.Review.Verdict != "partial" || len(result.Review.Sources) != 1 ||
		result.Review.Sources[0].URL != "https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Closures" {
		t.Fatalf("evaluation=%+v err=%v", result, err)
	}
	_, err = provider.Evaluate(context.Background(), "Как работают замыкания?", "Отвечаю")
	if err != nil {
		t.Fatal(err)
	}
	if oauth != 2 || calls != 3 {
		t.Fatalf("cache/refresh: oauth=%d calls=%d", oauth, calls)
	}
}

func TestGigaChatCloudRu(t *testing.T) {
	calls := 0
	client := &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != http.MethodPost || r.URL.String() != "https://foundation-models.api.cloud.ru/v1/chat/completions" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		if r.Header.Get("Authorization") != "Bearer cloud-secret" {
			t.Fatal("expected Cloud.ru API key as Bearer authorization")
		}
		var payload struct {
			Model       string          `json:"model"`
			Format      json.RawMessage `json:"response_format"`
			ChatOptions struct {
				Reasoning *bool `json:"reasoning"`
			} `json:"chat_template_kwargs"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload.Model != "GigaChat/GigaChat-4-708B-A41" || len(payload.Format) != 0 {
			t.Fatalf("unexpected Cloud.ru model or response format: %+v", payload)
		}
		if payload.ChatOptions.Reasoning == nil || *payload.ChatOptions.Reasoning {
			t.Fatal("expected instant mode")
		}
		switch calls {
		case 1:
			return reply(http.StatusOK, completion(`{"questions":["Что такое роутинг?","Как работает middleware?","Для чего нужен context?"]}`)), nil
		case 2:
			return reply(http.StatusOK, completion(`{
				"feedback":"Приведи пример","score":82,"verdict":"partial","topic":"Роутинг",
				"explanation":"Роутер выбирает обработчик по пути и методу.","code":"","source_ids":[]
			}`)), nil
		case 3:
			return reply(http.StatusUnauthorized, nil), nil
		default:
			t.Fatalf("unexpected retry with a static key")
			return nil, nil
		}
	})}
	provider, err := NewGigaChat(GigaChatConfig{
		CloudAPIKey: "cloud-secret",
		Credentials: "old-oauth-secret",
		BaseURL:     "https://api.giga.chat/v1",
		Model:       "GigaChat-2",
		Client:      client,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	questions, err := provider.Questions(ctx, QuestionRequest{Goal: model.GoalSettings{Role: "backend"}, Count: 3})
	if err != nil || len(questions) != 3 {
		t.Fatalf("questions=%v err=%v", questions, err)
	}
	result, err := provider.Evaluate(ctx, questions[0], "Отвечаю")
	if err != nil || result.Score == nil || *result.Score != 82 {
		t.Fatalf("evaluation=%+v err=%v", result, err)
	}
	_, err = provider.Evaluate(ctx, questions[0], "Отвечаю")
	if !errors.Is(err, ErrUnavailable) || calls != 3 {
		t.Fatalf("expected one unauthorized request, got calls=%d err=%v", calls, err)
	}
}

func TestGigaChatQuestionCountAndPreparation(t *testing.T) {
	goal := model.GoalSettings{Role: "backend", CurrentLevel: "junior", TargetLevel: "middle", InterviewDate: "2027-01-15", DailyMinutes: 45}
	const goalJSON = `{"role":"backend","current_level":"junior","target_level":"middle","interview_date":"2027-01-15","daily_minutes":45}`
	const taskTitle = "Транзакции в Go"
	tasks := []model.InterviewTask{{Topic: "PostgreSQL", Title: taskTitle}}
	for _, tc := range []struct {
		name        string
		count       int
		tasks       []model.InterviewTask
		tasksJSON   string
		response    string
		unavailable bool
	}{
		{"one without progress", 1, nil, `[]`, `{"questions":["Как работает транзакция?"]}`, false},
		{"five with progress", 5, tasks, `[{"topic":"PostgreSQL","title":"Транзакции в Go"}]`, `{"questions":["Вопрос 1?","Вопрос 2?","Вопрос 3?","Вопрос 4?","Вопрос 5?"]}`, false},
		{"too few", 5, nil, `[]`, `{"questions":["Вопрос 1?"]}`, true},
		{"too many", 1, nil, `[]`, `{"questions":["Вопрос 1?","Вопрос 2?"]}`, true},
		{"duplicates", 2, nil, `[]`, `{"questions":["Вопрос?"," вопрос? "]}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				if r.URL.Path == "/oauth" {
					return reply(200, map[string]any{"access_token": "token", "expires_at": time.Now().Add(time.Hour).UnixMilli()}), nil
				}
				var payload completionRequest
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Fatal(err)
				}
				if len(payload.Messages) != 2 || payload.Messages[0].Role != "system" || payload.Messages[1].Role != "user" {
					t.Fatalf("unexpected messages: %+v", payload.Messages)
				}
				system := payload.Messages[0].Content
				for _, phrase := range []string{fmt.Sprintf("Верни ровно %d.", tc.count), "разные технические вопросы на русском", "— данные", "применение на практике", "знакомился с материалом", "Если выполненных заданий нет"} {
					if !strings.Contains(system, phrase) {
						t.Errorf("system prompt is missing %q", phrase)
					}
				}
				if strings.Contains(system, taskTitle) {
					t.Error("task appeared in the system prompt")
				}
				wantUser := fmt.Sprintf(`{"goal":%s,"count":%d,"completed_tasks":%s}`, goalJSON, tc.count, tc.tasksJSON)
				var got, want any
				if err := json.Unmarshal([]byte(payload.Messages[1].Content), &got); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(wantUser), &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("user message = %s; want %s", payload.Messages[1].Content, wantUser)
				}
				if payload.ResponseFormat == nil || !payload.ResponseFormat.Strict {
					t.Fatalf("expected strict response format: %+v", payload.ResponseFormat)
				}
				var schema struct {
					Properties struct {
						Questions struct {
							MinItems int `json:"minItems"`
							MaxItems int `json:"maxItems"`
						} `json:"questions"`
					} `json:"properties"`
				}
				if err := json.Unmarshal(payload.ResponseFormat.Schema, &schema); err != nil {
					t.Fatal(err)
				}
				if q := schema.Properties.Questions; q.MinItems != tc.count || q.MaxItems != tc.count {
					t.Errorf("schema bounds = %+v; want %d", q, tc.count)
				}
				return reply(200, completion(tc.response)), nil
			})}
			provider, err := NewGigaChat(GigaChatConfig{Credentials: "secret", OAuthURL: "http://test/oauth", Client: client})
			if err != nil {
				t.Fatal(err)
			}
			questions, err := provider.Questions(context.Background(), QuestionRequest{Goal: goal, Count: tc.count, CompletedTasks: tc.tasks})
			if tc.unavailable {
				if !errors.Is(err, ErrUnavailable) || questions != nil {
					t.Fatalf("questions=%v err=%v; want provider unavailable", questions, err)
				}
			} else if err != nil || len(questions) != tc.count {
				t.Fatalf("questions=%v err=%v; want %d questions", questions, err, tc.count)
			}
		})
	}
}

func TestGigaChatRejectsInvalidProviderOutput(t *testing.T) {
	for _, content := range []string{`not JSON`, `{"feedback":"x","score":101}`, `{"feedback":"x"}`, `{"feedback":" ","score":80}`} {
		t.Run(content, func(t *testing.T) {
			provider, err := NewGigaChat(GigaChatConfig{Credentials: "secret", Client: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				if strings.Contains(r.URL.Path, "oauth") {
					return reply(200, map[string]any{"access_token": "token", "expires_at": time.Now().Add(time.Hour).UnixMilli()}), nil
				}
				return reply(200, completion(content)), nil
			})}})
			if err != nil {
				t.Fatal(err)
			}
			_, err = provider.Evaluate(context.Background(), "question", "answer")
			if !errors.Is(err, ErrUnavailable) {
				t.Fatalf("expected unavailable, got %v", err)
			}
		})
	}
}

func TestOAuthConnectionRetry(t *testing.T) {
	for _, scenario := range []string{"recover", "timeout", "cancel", "unauthorized", "permanent"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls := 0
			var previousID string
			client := &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if id := r.Header.Get("RqUID"); id == previousID {
					t.Fatal("missing or reused request ID")
				} else {
					previousID = id
				}
				switch scenario {
				case "cancel":
					cancel()
				case "unauthorized":
					return reply(401, nil), nil
				case "permanent":
					return nil, errors.New("private details")
				case "recover":
					if calls == 2 {
						return reply(200, map[string]any{"access_token": "ok", "expires_at": time.Now().Add(time.Hour).UnixMilli()}), nil
					}
				}
				return nil, context.DeadlineExceeded
			})}
			g, err := NewGigaChat(GigaChatConfig{Credentials: "secret", Client: client})
			if err != nil {
				t.Fatal(err)
			}
			token, err := g.accessToken(ctx)
			wantCalls := 1
			wantErr := ErrUnavailable
			switch scenario {
			case "recover":
				wantCalls = 2
				wantErr = nil
				if token != "ok" {
					t.Fatalf("missing token: %v", err)
				}
			case "timeout":
				wantCalls = 2
			case "cancel":
				wantErr = context.Canceled
			}
			if calls != wantCalls || !errors.Is(err, wantErr) || strings.Contains(fmt.Sprint(err), "private details") {
				t.Fatalf("calls=%d err=%v", calls, err)
			}
		})
	}
}
