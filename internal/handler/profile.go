package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/httpx"
	"skillsprint_back/internal/model"
)

func (h *Handler) Me(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	c.JSON(200, httpx.CurrentUser(c))
}

func (h *Handler) MeBrowser(c *gin.Context) {
	writeBrowserUser(c, http.StatusOK, httpx.CurrentUser(c))
}

type browserUser struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Headline string `json:"headline"`
	Timezone string `json:"timezone"`
	Email    string `json:"email,omitempty"`
}

func writeBrowserUser(c *gin.Context, status int, user model.User) {
	c.JSON(status, browserUser{
		ID:       user.ID,
		Name:     user.Name,
		Headline: user.Headline,
		Timezone: user.Timezone,
		Email:    user.Email,
	})
}
