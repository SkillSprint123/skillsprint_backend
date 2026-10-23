package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/dto"
	"skillsprint_back/internal/httpx"
	"skillsprint_back/internal/repository"
)

func (h *Handler) GetQuestion(c *gin.Context) {
	idText := c.Param("id")
	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil || id <= 0 {
		httpx.Error(c, http.StatusBadRequest, "Invalid question ID")
		return
	}
	question, err := h.Store.Question(c.Request.Context(), id)
	if errors.Is(err, repository.ErrQuestionNotFound) {
		httpx.Error(c, http.StatusNotFound, "Question not found")
		return
	}
	if err != nil {
		log.Printf("failed to get question: %v", err)
		httpx.Error(c, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	c.JSON(http.StatusOK, question)
}

func (h *Handler) GetQuestions(c *gin.Context) {
	topic := c.Query("topic")
	questions, err := h.Store.Questions(c.Request.Context(), topic)
	if err != nil {
		log.Printf("failed to get questions: %v", err)
		httpx.Error(c, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	c.JSON(http.StatusOK, questions)
}

func (h *Handler) CreateQuestion(c *gin.Context) {
	var input dto.QuestionRequest
	err := c.ShouldBindJSON(&input)
	if err != nil {
		httpx.Error(c, http.StatusBadRequest, "Bad Request")
		return
	}
	question := input.Question()
	question.Text = strings.TrimSpace(question.Text)
	question.Topic = strings.TrimSpace(question.Topic)
	question.Difficulty = strings.TrimSpace(question.Difficulty)

	if question.Text == "" || question.Topic == "" || question.Difficulty == "" {
		httpx.Error(c, http.StatusBadRequest, "Missing required fields")
		return
	}
	createdQuestion, err := h.Store.CreateQuestion(c.Request.Context(), &question)
	if err != nil {
		log.Printf("failed to create question: %v", err)
		httpx.Error(c, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	c.JSON(http.StatusCreated, createdQuestion)
}

func (h *Handler) UpdateQuestion(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.Error(c, http.StatusBadRequest, "Invalid question ID")
		return
	}

	var input dto.QuestionRequest
	err = c.ShouldBindJSON(&input)
	if err != nil {
		httpx.Error(c, http.StatusBadRequest, "Bad Request")
		return
	}
	question := input.Question()
	question.Text = strings.TrimSpace(question.Text)
	question.Topic = strings.TrimSpace(question.Topic)
	question.Difficulty = strings.TrimSpace(question.Difficulty)

	if question.Text == "" || question.Topic == "" || question.Difficulty == "" {
		httpx.Error(c, http.StatusBadRequest, "Missing required fields")
		return
	}
	updatedQuestion, err := h.Store.UpdateQuestion(c.Request.Context(), id, &question)
	if errors.Is(err, repository.ErrQuestionNotFound) {
		httpx.Error(c, http.StatusNotFound, "Question not found")
		return
	}

	if err != nil {
		log.Printf("failed to update question: %v", err)
		httpx.Error(c, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	c.JSON(http.StatusOK, updatedQuestion)
}

func (h *Handler) DeleteQuestion(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.Error(c, http.StatusBadRequest, "Invalid question ID")
		return
	}

	err = h.Store.DeleteQuestion(c.Request.Context(), id)
	if errors.Is(err, repository.ErrConflict) {
		httpx.Fail(c, err)
		return
	}
	if errors.Is(err, repository.ErrQuestionNotFound) {
		httpx.Error(c, http.StatusNotFound, "Question not found")
		return
	}
	if err != nil {
		log.Printf("failed to delete question: %v", err)
		httpx.Error(c, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	c.Status(http.StatusNoContent)
}
