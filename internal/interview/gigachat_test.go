package interview

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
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
		if calls == 1 {
			return reply(401, map[string]string{"error": "expired"}), nil
		}
		return reply(200, completion("```json\n{\"feedback\":\"Хороший пример; уточни ограничения.\",\"score\":82}\n```")), nil
	})}
	provider, err := NewGigaChat(GigaChatConfig{Credentials: "secret", BaseURL: "http://test/v1", OAuthURL: "http://test/oauth", Client: client})
	if err != nil {
		t.Fatal(err)
	}
	result, err := provider.Evaluate(context.Background(), "question", "answer")
	if err != nil || result.Score == nil || *result.Score != 82 {
		t.Fatalf("evaluation=%+v err=%v", result, err)
	}
	_, err = provider.Evaluate(context.Background(), "question", "answer")
	if err != nil {
		t.Fatal(err)
	}
	if oauth != 2 || calls != 3 {
		t.Fatalf("cache/refresh: oauth=%d calls=%d", oauth, calls)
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
