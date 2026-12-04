// Package handler translates HTTP requests into application operations.
package handler

import (
	"skillsprint_back/internal/auth"
	"skillsprint_back/internal/interview"
	"skillsprint_back/internal/repository/postgres"
)

type Handler struct {
	Store                postgres.Store
	DefaultInterviewMode string
	GigaChat             interview.Provider
	browserSessions      auth.BrowserSessions
}

func New(store postgres.Store, mode string, provider interview.Provider, browserSessions auth.BrowserSessions) *Handler {
	return &Handler{
		Store:                store,
		DefaultInterviewMode: mode,
		GigaChat:             provider,
		browserSessions:      browserSessions,
	}
}
