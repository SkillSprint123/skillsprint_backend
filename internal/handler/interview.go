package handler

import (
	"strconv"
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
	count := 3
	if input.Count != nil {
		var err error
		count, err = strconv.Atoi(string(input.Count))
		if err != nil || count < 1 || count > 5 {
			httpx.Error(c, 400, "count must be an integer from 1 to 5")
			return
		}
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
	ctx, user := c.Request.Context(), httpx.CurrentUser(c)
	goal, tasks, err := h.Store.InterviewPreparation(ctx, user, input.Mode == "gigachat")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if goal == nil {
		httpx.Error(c, 409, "Save your goal before starting an interview")
		return
	}
	questions, err := p.Questions(ctx, interview.QuestionRequest{Goal: *goal, Count: count, CompletedTasks: tasks})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if len(questions) != count {
		httpx.Fail(c, interview.ErrUnavailable)
		return
	}
	session, err := h.Store.StartInterview(ctx, user, *goal, input.Mode, questions)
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

func (h *Handler) SaveInterviewReviewTask(c *gin.Context) {
	sessionID, ok := httpx.PositiveID(c)
	if !ok {
		return
	}
	questionID, ok := httpx.PositivePathID(c, "question_id")
	if !ok {
		return
	}
	taskID, err := h.Store.SaveInterviewReviewTask(c.Request.Context(), httpx.CurrentUser(c), sessionID, questionID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(200, dto.SavedReviewTopic{PlanTaskID: taskID})
}
