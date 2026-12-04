package router

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/interview"
)

// Config contains dependencies and HTTP integration settings, not environment parsing.
type Config struct {
	DevelopmentUserID        int64
	DefaultInterviewMode     string
	GigaChat                 interview.Provider
	AllowedOrigins           []string
	PartitionBrowserSessions bool
	// Authenticate must verify credentials and establish the model.User principal.
	// This applies to /api; /api/browser always uses the session cookie.
	Authenticate gin.HandlerFunc
}
