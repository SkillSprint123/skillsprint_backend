package router

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/interview"
)

// Config contains dependencies and HTTP integration settings, not environment parsing.
type Config struct {
	DevelopmentUserID    int64
	DefaultInterviewMode string
	GigaChat             interview.Provider
	AllowedOrigins       []string
	// Authenticate must verify credentials and establish the model.User principal.
	// Keep nil to use the built-in Bearer authentication middleware.
	Authenticate gin.HandlerFunc
}
