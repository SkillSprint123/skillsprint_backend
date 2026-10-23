package handler

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/dto"
	"skillsprint_back/internal/httpx"
)

func (h *Handler) GetAnswerStats(c *gin.Context) {
	totalAttempts, correctAttempts, err := h.Store.CountAnswerAttempts(c.Request.Context(), httpx.CurrentUser(c).ID)
	if err != nil {
		httpx.Error(c, 500, "Failed to retrieve answer statistics")
		return
	}

	c.JSON(200, dto.AnswerStatsResponse{
		TotalAttempts:   totalAttempts,
		CorrectAttempts: correctAttempts,
	})
}
