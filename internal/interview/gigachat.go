package interview

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"skillsprint_back/internal/model"
)

type GigaChat struct {
	config  GigaChatConfig
	client  *http.Client
	mu      sync.Mutex
	token   string
	expires time.Time
}

func NewGigaChat(c GigaChatConfig) (*GigaChat, error) {
	if c.Credentials == "" {
		return nil, fmt.Errorf("GIGACHAT_CREDENTIALS is required")
	}
	if c.Scope == "" {
		c.Scope = "GIGACHAT_API_PERS"
	}
	if c.Model == "" {
		c.Model = "GigaChat"
	}
	if c.BaseURL == "" {
		c.BaseURL = "https://api.giga.chat/v1"
	}
	if c.OAuthURL == "" {
		c.OAuthURL = "https://ngw.devices.sberbank.ru:9443/api/v2/oauth"
	}
	for _, raw := range []string{c.BaseURL, c.OAuthURL} {
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || (u.Scheme != "https" && c.Client == nil) {
			return nil, fmt.Errorf("GigaChat URLs must use HTTPS")
		}
	}
	client := c.Client
	if client == nil {
		transport := http.DefaultTransport.(*http.Transport).Clone()
		if c.CAFile != "" {
			pem, err := os.ReadFile(c.CAFile)
			if err != nil {
				return nil, err
			}
			roots, err := x509.SystemCertPool()
			if err != nil {
				return nil, err
			}
			if !roots.AppendCertsFromPEM(pem) {
				return nil, fmt.Errorf("invalid GIGACHAT_CA_FILE")
			}
			transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots}
		}
		client = &http.Client{Timeout: 40 * time.Second, Transport: transport, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	}
	return &GigaChat{config: c, client: client}, nil
}
func (g *GigaChat) complete(ctx context.Context, system, user string, target any) error {
	payload, _ := json.Marshal(completionRequest{Model: g.config.Model, Stream: false, Temperature: 0.3, MaxTokens: 1500, Messages: []chatMessage{{Role: "system", Content: system}, {Role: "user", Content: user}}})
	for attempt := 0; attempt < 2; attempt++ {
		token, err := g.accessToken(ctx)
		if err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(g.config.BaseURL, "/")+"/chat/completions", bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := g.client.Do(req)
		if err != nil {
			return fmt.Errorf("%w: completion connection failed", ErrUnavailable)
		}
		if resp.StatusCode == 401 && attempt == 0 {
			resp.Body.Close()
			g.mu.Lock()
			if g.token == token {
				g.token = ""
			}
			g.mu.Unlock()
			continue
		}
		if resp.StatusCode != 200 {
			resp.Body.Close()
			return fmt.Errorf("%w: completion HTTP %d", ErrUnavailable, resp.StatusCode)
		}
		var result completionResponse
		err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result)
		resp.Body.Close()
		if err != nil || len(result.Choices) == 0 {
			return fmt.Errorf("%w: invalid completion response", ErrUnavailable)
		}
		content := strings.TrimSpace(result.Choices[0].Message.Content)
		if strings.HasPrefix(content, "```") {
			lines := strings.Split(content, "\n")
			if len(lines) >= 3 && strings.TrimSpace(lines[len(lines)-1]) == "```" {
				content = strings.Join(lines[1:len(lines)-1], "\n")
			}
		}
		if err = json.Unmarshal([]byte(content), target); err != nil {
			return fmt.Errorf("%w: model did not return valid JSON", ErrUnavailable)
		}
		return nil
	}
	return ErrUnavailable
}
func (g *GigaChat) Questions(ctx context.Context, goal model.GoalSettings) ([]string, error) {
	var result generatedQuestions
	user, _ := json.Marshal(goal)
	err := g.complete(ctx, questionPrompt, string(user), &result)
	if err != nil {
		return nil, err
	}
	if len(result.Questions) != 3 {
		return nil, ErrUnavailable
	}
	for i := range result.Questions {
		result.Questions[i] = strings.TrimSpace(result.Questions[i])
		if result.Questions[i] == "" || len([]rune(result.Questions[i])) > 2000 {
			return nil, ErrUnavailable
		}
	}
	return result.Questions, nil
}
func (g *GigaChat) Evaluate(ctx context.Context, question, answer string) (Evaluation, error) {
	var result Evaluation
	user, _ := json.Marshal(evaluationInput{Question: question, Answer: answer})
	err := g.complete(ctx, evaluationPrompt, string(user), &result)
	if err != nil {
		return result, err
	}
	if result.Score == nil || *result.Score < 0 || *result.Score > 100 || strings.TrimSpace(result.Feedback) == "" || len([]rune(result.Feedback)) > 8000 {
		return Evaluation{}, ErrUnavailable
	}
	return result, nil
}
