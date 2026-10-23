package handler

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/dto"
	"skillsprint_back/internal/httpx"
)

func (h *Handler) GetPlan(c *gin.Context) {
	plan, err := h.Store.Plan(c.Request.Context(), httpx.CurrentUser(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(200, plan)
}

func (h *Handler) PatchTask(c *gin.Context) {
	id, ok := httpx.PositiveID(c)
	if !ok {
		return
	}
	var input dto.UpdateTaskRequest
	if !httpx.BindJSON(c, &input) {
		return
	}
	if input.Completed == nil {
		httpx.Error(c, 400, "completed is required")
		return
	}
	task, err := h.Store.SetTaskCompleted(c.Request.Context(), httpx.CurrentUser(c), id, *input.Completed)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(200, task)
}
