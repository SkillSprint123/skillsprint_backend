package handler

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetQuestionOptions(c *gin.Context, db *sql.DB) {
	idText := c.Param("id")
	questionID, err := strconv.ParseInt(idText, 10, 64)
	if err != nil || questionID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid question ID"})
		return
	}
	_, err = repository.GetQuestionbyID(db, questionID)
	if errors.Is(err, repository.ErrQuestionNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Question not found"})
		return
	}
	if err != nil {
		log.Printf("failed to get question: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal Server Error",
		})
		return
	}

	options, err := repository.GetQuestionOptions(db, questionID)
	if err != nil {
		log.Printf("failed to get question options: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal Server Error",
		})
		return
	}

	c.JSON(http.StatusOK, options)
}

func CheckQuestionOptions(c *gin.Context, db *sql.DB) {
	idText := c.Param("id")
	questionID, err := strconv.ParseInt(idText, 10, 64)
	if err != nil || questionID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid question ID"})
		return
	}
	_, err = repository.GetQuestionbyID(db, questionID)
	if errors.Is(err, repository.ErrQuestionNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Question not found"})
		return
	}
	if err != nil {
		log.Printf("failed to get question: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal Server Error",
		})
		return
	}

	var input model.CheckAnswerRequest
	if !bind(c, &input) {
		return
	}
	if input.OptionID <= 0 || (input.SessionID != nil && *input.SessionID <= 0) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	isCorrect, err := (repository.Store{DB: db}).CheckAnswer(c.Request.Context(), CurrentUser(c), questionID, input.OptionID, input.SessionID)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, model.CheckAnswerResponse{IsCorrect: isCorrect})
}
