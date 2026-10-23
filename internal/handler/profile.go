package handler

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/httpx"
)

func (h *Handler) Me(c *gin.Context) { c.JSON(200, httpx.CurrentUser(c)) }
