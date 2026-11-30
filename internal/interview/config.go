package interview

import "net/http"

type GigaChatConfig struct {
	Credentials, Scope, Model, BaseURL, OAuthURL, CAFile string
	CloudAPIKey                                          string
	Client                                               *http.Client
}
