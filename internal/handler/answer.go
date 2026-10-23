package handler

import (
	"database/sql"
	"skillsprint_back/internal/repository"

	"github.com/gin-gonic/gin"
)

func GetAnswerStats(c *gin.Context, db *sql.DB) {
	totalAttempts, correctAttempts, err := repository.CountAnswerAttempts(db, CurrentUser(c).ID)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve answer statistics"})
		return
	}

	c.JSON(200, gin.H{
		"total_attempts":   totalAttempts,
		"correct_attempts": correctAttempts,
	})
}
