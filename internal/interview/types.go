package interview

type oauthResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresAt   int64  `json:"expires_at"`
}
type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type completionRequest struct {
	Model       string        `json:"model"`
	Stream      bool          `json:"stream"`
	Temperature float64       `json:"temperature"`
	MaxTokens   int           `json:"max_tokens"`
	Messages    []chatMessage `json:"messages"`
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
	Question string `json:"question"`
	Answer   string `json:"answer"`
}
