package httpx

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/model"
)

const userContextKey = "user"

// SetUser is used only after the authentication middleware verifies credentials.
func SetUser(c *gin.Context, user model.User) { c.Set(userContextKey, user) }

func CurrentUser(c *gin.Context) model.User {
	value, _ := c.Get(userContextKey)
	u, _ := value.(model.User)
	return u
}
