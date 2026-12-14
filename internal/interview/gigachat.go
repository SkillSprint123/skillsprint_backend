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
	config           GigaChatConfig
	client           *http.Client
	structuredOutput bool
	mu               sync.Mutex
	token            string
	expires          time.Time
}

func NewGigaChat(c GigaChatConfig) (*GigaChat, error) {
	var urls []string
	if c.CloudAPIKey != "" {
		c = GigaChatConfig{
			CloudAPIKey: c.CloudAPIKey,
			BaseURL:     "https://foundation-models.api.cloud.ru/v1",
			Model:       "GigaChat/GigaChat-4-708B-A41",
			Client:      c.Client,
		}
		urls = []string{c.BaseURL}
	} else {
		if c.Credentials == "" {
			return nil, fmt.Errorf("CLOUDRU_API_KEY or GIGACHAT_CREDENTIALS is required")
		}
		if c.Scope == "" {
			c.Scope = "GIGACHAT_API_PERS"
		}
		if c.Model == "" {
			c.Model = "GigaChat-2"
		}
		if c.BaseURL == "" {
			c.BaseURL = "https://api.giga.chat/v1"
		}
		if c.OAuthURL == "" {
			c.OAuthURL = "https://ngw.devices.sberbank.ru:9443/api/v2/oauth"
		}
		urls = []string{c.BaseURL, c.OAuthURL}
	}
	structuredOutput := false
	for _, raw := range urls {
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || (u.Scheme != "https" && c.Client == nil) {
			return nil, fmt.Errorf("GigaChat URLs must use HTTPS")
		}
		if raw == c.BaseURL {
			structuredOutput = strings.EqualFold(u.Hostname(), "api.giga.chat")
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
		client = &http.Client{
			Timeout:   40 * time.Second,
			Transport: transport,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}
	return &GigaChat{config: c, client: client, structuredOutput: structuredOutput}, nil
}

func (g *GigaChat) complete(ctx context.Context, system, user, schema string, maxTokens int, target any) error {
	request := completionRequest{
		Model:       g.config.Model,
		Temperature: 0.3,
		MaxTokens:   maxTokens,
		Messages: []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
	}
	if g.structuredOutput {
		request.ResponseFormat = &completionFormat{
			Type:   "json_schema",
			Schema: json.RawMessage(schema),
			Strict: true,
		}
	}
	if g.config.CloudAPIKey != "" {
		request.ChatTemplate = &chatTemplateOptions{Reasoning: false}
	}
	payload, err := json.Marshal(request)
	if err != nil {
		return err
	}
	for attempt := range 2 {
		token, err := g.accessToken(ctx)
		if err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(
			ctx, http.MethodPost,
			strings.TrimRight(g.config.BaseURL, "/")+"/chat/completions",
			bytes.NewReader(payload),
		)
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := g.client.Do(req)
		if err != nil {
			return fmt.Errorf("%w: completion connection failed", ErrUnavailable)
		}
		if resp.StatusCode == 401 && attempt == 0 && g.config.CloudAPIKey == "" {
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

func (g *GigaChat) Questions(ctx context.Context, input QuestionRequest) ([]string, error) {
	var result generatedQuestions
	if input.CompletedTasks == nil {
		input.CompletedTasks = make([]model.InterviewTask, 0)
	}
	user, _ := json.Marshal(input)
	err := g.complete(ctx, fmt.Sprintf(questionPrompt, input.Count), string(user), fmt.Sprintf(questionSchema, input.Count), 1500, &result)
	if err != nil {
		return nil, err
	}
	if len(result.Questions) != input.Count {
		return nil, ErrUnavailable
	}
	seen := make(map[string]bool, len(result.Questions))
	for i := range result.Questions {
		question := strings.TrimSpace(result.Questions[i])
		key := strings.ToLower(question)
		if question == "" || len([]rune(question)) > 2000 || seen[key] {
			return nil, ErrUnavailable
		}
		seen[key] = true
		result.Questions[i] = question
	}
	return result.Questions, nil
}

func (g *GigaChat) Evaluate(ctx context.Context, question, answer string) (Evaluation, error) {
	var result generatedEvaluation
	docs := findDocumentation(question)
	user, _ := json.Marshal(evaluationInput{Question: question, Answer: answer, Documentation: docs})
	err := g.complete(ctx, evaluationPrompt, string(user), evaluationSchema, 1500, &result)
	if err != nil {
		return Evaluation{}, err
	}
	result.Feedback = strings.TrimSpace(result.Feedback)
	result.Explanation = strings.TrimSpace(result.Explanation)
	result.Topic = strings.Join(strings.Fields(result.Topic), " ")
	result.Code = strings.TrimSpace(result.Code)
	if result.Score == nil || *result.Score < 0 || *result.Score > 100 ||
		result.Feedback == "" || len([]rune(result.Feedback)) > 600 ||
		result.Explanation == "" || len([]rune(result.Explanation)) > 2200 ||
		result.Topic == "" || len([]rune(result.Topic)) > 100 ||
		len([]rune(result.Code)) > 1600 || result.SourceIDs == nil {
		return Evaluation{}, fmt.Errorf("%w: invalid evaluation fields", ErrUnavailable)
	}
	switch result.Verdict {
	case "correct", "partial", "incorrect":
	case "ungraded":
		result.Score = nil
	default:
		return Evaluation{}, fmt.Errorf("%w: invalid verdict", ErrUnavailable)
	}

	sources := documentationSources(selectDocumentation(docs, result.SourceIDs))
	return Evaluation{
		Feedback: result.Feedback,
		Score:    result.Score,
		Review: &model.InterviewReview{
			Verdict: result.Verdict, Topic: result.Topic, Explanation: result.Explanation,
			Code: result.Code, Sources: sources,
		},
	}, nil
}
