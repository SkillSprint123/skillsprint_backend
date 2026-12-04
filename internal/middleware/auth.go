package middleware

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/auth"
	"skillsprint_back/internal/httpx"
	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository"
	"skillsprint_back/internal/repository/postgres"
)

// Authenticate resolves a session header, API token or explicit local development user.
func Authenticate(store postgres.Store, developmentUserID int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		sessionToken := auth.SessionToken(header)
		ctx := c.Request.Context()
		var user model.User
		var err error
		switch {
		case header == "" && developmentUserID > 0:
			user, err = store.User(ctx, developmentUserID, "")
		case sessionToken != "":
			user, err = store.UserBySession(ctx, sessionToken)
		default:
			parts := strings.Fields(header)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				httpx.Abort(c, 401, "Authentication required")
				return
			}
			user, err = store.User(ctx, 0, parts[1])
		}
		completeAuthentication(c, user, err)
	}
}

func AuthenticateBrowser(store postgres.Store, sessions auth.BrowserSessions) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := sessions.Token(c.Request)
		if token == "" {
			httpx.Abort(c, 401, "Authentication required")
			return
		}
		user, err := store.UserBySession(c.Request.Context(), token)
		completeAuthentication(c, user, err)
	}
}

func completeAuthentication(c *gin.Context, user model.User, err error) {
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
