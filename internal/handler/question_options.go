package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/dto"
	"skillsprint_back/internal/httpx"
	"skillsprint_back/internal/repository"
)

func (h *Handler) GetQuestionOptions(c *gin.Context) {
	idText := c.Param("id")
	questionID, err := strconv.ParseInt(idText, 10, 64)
	if err != nil || questionID <= 0 {
		httpx.Error(c, http.StatusBadRequest, "Invalid question ID")
		return
	}
	_, err = h.Store.Question(c.Request.Context(), questionID)
	if errors.Is(err, repository.ErrQuestionNotFound) {
		httpx.Error(c, http.StatusNotFound, "Question not found")
		return
	}
	if err != nil {
		log.Printf("failed to get question: %v", err)
		httpx.Error(c, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	options, err := h.Store.QuestionOptions(c.Request.Context(), questionID)
	if err != nil {
		log.Printf("failed to get question options: %v", err)
		httpx.Error(c, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	c.JSON(http.StatusOK, options)
}

func (h *Handler) CheckQuestionOptions(c *gin.Context) {
	idText := c.Param("id")
	questionID, err := strconv.ParseInt(idText, 10, 64)
	if err != nil || questionID <= 0 {
		httpx.Error(c, http.StatusBadRequest, "Invalid question ID")
		return
	}
	var input dto.CheckAnswerRequest
	if !httpx.BindJSON(c, &input) {
		return
	}
	if input.OptionID <= 0 || (input.SessionID != nil && *input.SessionID <= 0) {
		httpx.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	isCorrect, err := h.Store.CheckAnswer(c.Request.Context(), httpx.CurrentUser(c), questionID, input.OptionID, input.SessionID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.CheckAnswerResponse{IsCorrect: isCorrect})
}
