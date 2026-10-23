package handler

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/httpx"
	"skillsprint_back/internal/model"
)

func (h *Handler) GetOverview(c *gin.Context) {
	u := httpx.CurrentUser(c)
	from, to, ok := period(c, u)
	if !ok {
		return
	}
	plan, err := h.Store.Plan(c.Request.Context(), u)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	progress, err := h.Store.Progress(c.Request.Context(), u, from, to)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(200, model.Overview{User: u, Plan: plan, Progress: progress})
}
