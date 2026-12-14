package interview

import "encoding/json"

type oauthResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresAt   int64  `json:"expires_at"`
}
type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type completionRequest struct {
	Model          string               `json:"model"`
	Stream         bool                 `json:"stream"`
	Temperature    float64              `json:"temperature"`
	MaxTokens      int                  `json:"max_tokens"`
	Messages       []chatMessage        `json:"messages"`
	ResponseFormat *completionFormat    `json:"response_format,omitempty"`
	ChatTemplate   *chatTemplateOptions `json:"chat_template_kwargs,omitempty"`
}

type chatTemplateOptions struct {
	Reasoning bool `json:"reasoning"`
}

type completionFormat struct {
	Type   string          `json:"type"`
	Schema json.RawMessage `json:"schema"`
	Strict bool            `json:"strict"`
}

type completionChoice struct {
	Message chatMessage `json:"message"`
}
type completionResponse struct {
	Choices []completionChoice `json:"choices"`
}
type generatedQuestions struct {
	Questions []string `json:"questions"`
}
type evaluationInput struct {
	Question      string          `json:"question"`
	Answer        string          `json:"answer"`
	Documentation []documentation `json:"documentation"`
}

type generatedEvaluation struct {
	Feedback    string   `json:"feedback"`
	Score       *int     `json:"score"`
	Verdict     string   `json:"verdict"`
	Topic       string   `json:"topic"`
	Explanation string   `json:"explanation"`
	Code        string   `json:"code"`
	SourceIDs   []string `json:"source_ids"`
}
