package handler

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/httpx"
)

func (h *Handler) Me(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	c.JSON(200, httpx.CurrentUser(c))
}
