package handler

import (
	"strings"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/dto"
	"skillsprint_back/internal/httpx"
)

func (h *Handler) StartPractice(c *gin.Context) {
	var input dto.StartPracticeRequest
	if !httpx.BindJSON(c, &input) {
		return
	}
	if input.Count == 0 {
		input.Count = 3
	}
	input.Topic = strings.TrimSpace(input.Topic)
	input.Difficulty = strings.TrimSpace(input.Difficulty)
	if input.Count < 1 || input.Count > 20 || len(input.Topic) > 100 || len(input.Difficulty) > 30 {
		httpx.Error(c, 400, "Invalid practice options; count must be 1..20")
		return
	}
	session, err := h.Store.StartPractice(c.Request.Context(), httpx.CurrentUser(c), input.Topic, input.Difficulty, input.Count)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(201, session)
}

func (h *Handler) GetPractice(c *gin.Context) {
	id, ok := httpx.PositiveID(c)
	if !ok {
		return
	}
	session, err := h.Store.Practice(c.Request.Context(), httpx.CurrentUser(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(200, session)
}
