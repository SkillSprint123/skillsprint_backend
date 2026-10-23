package middleware

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/httpx"
	"skillsprint_back/internal/repository"
	"skillsprint_back/internal/repository/postgres"
)

// Authenticate resolves the principal from a token, or the explicit local development user.
func Authenticate(store postgres.Store, developmentUserID int64) gin.HandlerFunc {
	return func(c *gin.Context) {

		header := c.GetHeader("Authorization")
		token := ""
		if header != "" {
			parts := strings.Fields(header)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				httpx.Abort(c, 401, "Bearer token required")
				return
			}
			token = parts[1]
		}
		if token == "" && developmentUserID == 0 {
			httpx.Abort(c, 401, "Bearer token required")
			return
		}
		user, err := store.User(c.Request.Context(), developmentUserID, token)
		if errors.Is(err, repository.ErrNotFound) {
			httpx.Abort(c, 401, "Invalid credentials")
			return
		}
		if err != nil {
			httpx.Fail(c, err)
			c.Abort()
			return
		}
		httpx.SetUser(c, user)
		c.Next()

	}
}

func RequireAdmin(c *gin.Context) {
	if !httpx.CurrentUser(c).IsAdmin {
		httpx.Abort(c, 403, "Administrator access required")
		return
	}
	c.Next()
}

func RequireUser(c *gin.Context) {
	if httpx.CurrentUser(c).ID <= 0 {
		httpx.Abort(c, 401, "Authenticated user required")
		return
	}
	c.Next()
}
