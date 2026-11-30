package handler

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/dto"
	"skillsprint_back/internal/httpx"
)

func (h *Handler) StartStudy(c *gin.Context) {
	var input dto.StartStudyRequest
	if !httpx.BindJSON(c, &input) {
		return
	}
	if input.Kind != "theory" && input.Kind != "practice" && input.Kind != "interview" {
		httpx.Error(c, 400, "kind must be theory, practice or interview")
		return
	}
	session, err := h.Store.StartStudy(c.Request.Context(), httpx.CurrentUser(c), input.Kind)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(201, session)
}

func (h *Handler) PatchStudy(c *gin.Context) {
	id, ok := httpx.PositiveID(c)
	if !ok {
		return
	}
	var input dto.StudyReportRequest
	if !httpx.BindJSON(c, &input) {
		return
	}
	if input.Sequence <= 0 || input.ActiveSeconds == nil ||
		*input.ActiveSeconds < 0 || *input.ActiveSeconds > 300 ||
		(*input.ActiveSeconds == 0 && !input.Completed) {
		httpx.Error(c, 400, "sequence and active_seconds (1..300; 0 only to finish) are required")
		return
	}
	session, err := h.Store.ReportStudy(c.Request.Context(), httpx.CurrentUser(c), id, input.Sequence, *input.ActiveSeconds, input.Completed)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(200, session)
}
