package handler

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/dto"
)

func (h *Handler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if h.Store.DB == nil || h.Store.DB.PingContext(ctx) != nil {
		c.JSON(503, dto.HealthResponse{Status: "unavailable"})
		return
	}
	c.JSON(200, dto.HealthResponse{Status: "ok"})
}
