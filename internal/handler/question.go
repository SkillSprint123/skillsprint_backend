package handler

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetQuestion(c *gin.Context, db *sql.DB) {
	idText := c.Param("id")
	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid question ID"})
		return
	}
	question, err := repository.GetQuestionbyID(db, id)
	if errors.Is(err, repository.ErrQuestionNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Question not found"})
		return
	}
	if err != nil {
		log.Printf("failed to get question: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server Error"})
		return
	}
	c.JSON(http.StatusOK, question)
}

func GetQuestions(c *gin.Context, db *sql.DB) {
	topic := c.Query("topic")
	questions, err := repository.GetQuestions(db, topic)
	if err != nil {
		log.Printf("failed to get questions: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server Error"})
		return
	}
	c.JSON(http.StatusOK, questions)
}

func CreateQuestion(c *gin.Context, db *sql.DB) {
	question := &model.Question{}
	err := c.ShouldBindJSON(question)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Bad Request"})
		return
	}
	question.Text = strings.TrimSpace(question.Text)
	question.Topic = strings.TrimSpace(question.Topic)
	question.Difficulty = strings.TrimSpace(question.Difficulty)

	if question.Text == "" || question.Topic == "" || question.Difficulty == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required fields"})
		return
	}
	createdQuestion, err := repository.CreateQuestion(db, question)
	if err != nil {
		log.Printf("failed to create question: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server Error"})
		return
	}
	c.JSON(http.StatusCreated, createdQuestion)
}

func UpdateQuestion(c *gin.Context, db *sql.DB) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid question ID"})
		return
	}

	question := &model.Question{}
	err = c.ShouldBindJSON(question)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Bad Request"})
		return
	}
	question.Text = strings.TrimSpace(question.Text)
	question.Topic = strings.TrimSpace(question.Topic)
	question.Difficulty = strings.TrimSpace(question.Difficulty)

	if question.Text == "" || question.Topic == "" || question.Difficulty == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required fields"})
		return
	}
	updatedQuestion, err := repository.UpdateQuestion(db, id, question)
	if errors.Is(err, repository.ErrQuestionNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Question not found"})
		return
	}

	if err != nil {
		log.Printf("failed to update question: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server Error"})
		return
	}
	c.JSON(http.StatusOK, updatedQuestion)
}

func DeleteQuestion(c *gin.Context, db *sql.DB) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid question ID"})
		return
	}

	err = repository.DeleteQuestion(db, id)
	if errors.Is(err, repository.ErrConflict) {
		fail(c, err)
		return
	}
	if errors.Is(err, repository.ErrQuestionNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Question not found"})
		return
	}
	if err != nil {
		log.Printf("failed to delete question: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server Error"})
		return
	}
	c.Status(http.StatusNoContent)
}
