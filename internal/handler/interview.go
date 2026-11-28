package handler

import (
	"strings"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/dto"
	"skillsprint_back/internal/httpx"
	"skillsprint_back/internal/interview"
)

func (h *Handler) provider(mode string) interview.Provider {
	if mode == "demo" {
		return interview.Demo{}
	}
	if mode == "gigachat" {
		return h.GigaChat
	}
	return nil
}

func (h *Handler) StartInterview(c *gin.Context) {
	var input dto.StartInterviewRequest
	if !httpx.BindJSON(c, &input) {
		return
	}
	if input.Mode == "" {
		input.Mode = h.DefaultInterviewMode
	}
	if input.Mode == "" {
		input.Mode = "demo"
	}
	if input.Mode != "demo" && input.Mode != "gigachat" {
		httpx.Error(c, 400, "mode must be demo or gigachat")
		return
	}
	p := h.provider(input.Mode)
	if p == nil {
		httpx.Fail(c, interview.ErrUnavailable)
		return
	}
	goal, err := h.Store.Goal(c.Request.Context(), httpx.CurrentUser(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if goal == nil {
		httpx.Error(c, 409, "Save your goal before starting an interview")
		return
	}
	questions, err := p.Questions(c.Request.Context(), goal.GoalSettings)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	session, err := h.Store.StartInterview(c.Request.Context(), httpx.CurrentUser(c), goal.GoalSettings, input.Mode, questions)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(201, session)
}

func (h *Handler) GetLatestInterview(c *gin.Context) {
	session, err := h.Store.LatestInterview(c.Request.Context(), httpx.CurrentUser(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(200, session)
}

func (h *Handler) GetInterview(c *gin.Context) {
	id, ok := httpx.PositiveID(c)
	if !ok {
		return
	}
	session, err := h.Store.Interview(c.Request.Context(), httpx.CurrentUser(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(200, session)
}

func (h *Handler) AnswerInterview(c *gin.Context) {
	id, ok := httpx.PositiveID(c)
	if !ok {
		return
	}
	var input dto.InterviewAnswerRequest
	if !httpx.BindJSON(c, &input) {
		return
	}
	input.Answer = strings.TrimSpace(input.Answer)
	if input.QuestionID <= 0 || input.Answer == "" || len([]rune(input.Answer)) > 10000 {
		httpx.Error(c, 400, "question_id and a nonempty answer up to 10000 characters are required")
		return
	}
	session, err := h.Store.AnswerInterview(c.Request.Context(), httpx.CurrentUser(c), id, input.QuestionID, input.Answer, h.provider)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(200, session)
}
