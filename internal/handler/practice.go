package handler

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/dto"
	"skillsprint_back/internal/httpx"
	"skillsprint_back/internal/interview"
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
	if input.Mode == "generated" {
		h.startGeneratedPractice(c, input)
		return
	}
	if input.Mode != "" && input.Mode != "bank" {
		httpx.Error(c, 400, "mode must be bank or generated")
		return
	}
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

func (h *Handler) startGeneratedPractice(c *gin.Context, input dto.StartPracticeRequest) {
	if input.Count < 1 || input.Count > 5 || input.Topic == "" || utf8.RuneCountInString(input.Topic) > 100 ||
		strings.ContainsRune(input.Topic, 0) || (input.Difficulty != "junior" && input.Difficulty != "middle" && input.Difficulty != "senior") {
		httpx.Error(c, 400, "Generated practice requires a topic up to 100 characters, junior/middle/senior difficulty and count from 1 to 5")
		return
	}
	generator, ok := h.GigaChat.(interview.PracticeGenerator)
	if !ok {
		httpx.Error(c, 503, "AI practice generator unavailable")
		return
	}
	ctx := c.Request.Context()
	questions, err := generator.GeneratePractice(ctx, input.Topic, input.Difficulty, input.Count)
	if err == nil {
		err = interview.ValidateGeneratedPractice(questions, input.Count)
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	session, err := h.Store.StartGeneratedPractice(ctx, httpx.CurrentUser(c), input.Topic, input.Difficulty, questions)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(201, session)
}

func (h *Handler) CheckPracticeSelection(c *gin.Context) {
	id, ok := httpx.PositiveID(c)
	if !ok {
		return
	}
	var input dto.PracticeSelection
	if !httpx.BindJSON(c, &input) {
		return
	}
	slices.Sort(input.OptionIDs)
	if input.QuestionID <= 0 || len(input.OptionIDs) == 0 || len(input.OptionIDs) > 4 ||
		input.OptionIDs[0] <= 0 || len(slices.Compact(slices.Clone(input.OptionIDs))) != len(input.OptionIDs) {
		httpx.Error(c, 400, "Provide one to four distinct option IDs and a question ID")
		return
	}
	review, err := h.Store.CheckPracticeSelection(c.Request.Context(), httpx.CurrentUser(c), id, input.QuestionID, input.OptionIDs)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(200, review)
}

func (h *Handler) SavePracticeReviewTask(c *gin.Context) {
	sessionID, ok := httpx.PositiveID(c)
	if !ok {
		return
	}
	questionID, ok := httpx.PositivePathID(c, "question_id")
	if !ok {
		return
	}
	taskID, err := h.Store.SavePracticeReviewTask(c.Request.Context(), httpx.CurrentUser(c), sessionID, questionID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(200, dto.SavedReviewTopic{PlanTaskID: taskID})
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
