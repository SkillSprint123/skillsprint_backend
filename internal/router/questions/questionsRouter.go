package questions

import (
	"database/sql"
	"skillsprint_back/internal/handler"

	"github.com/gin-gonic/gin"
)

func QuestionRoutes(router gin.IRouter, db *sql.DB) {
	routes := router.Group("/questions")
	routes.GET("", func(c *gin.Context) {
		handler.GetQuestions(c, db)
	})
	routes.GET("/:id", func(c *gin.Context) {
		handler.GetQuestion(c, db)
	})
	routes.POST("", handler.RequireAdmin, func(c *gin.Context) {
		handler.CreateQuestion(c, db)
	})
	routes.PUT("/:id", handler.RequireAdmin, func(c *gin.Context) {
		handler.UpdateQuestion(c, db)
	})
	routes.DELETE("/:id", handler.RequireAdmin, func(c *gin.Context) {
		handler.DeleteQuestion(c, db)
	})
	routes.GET("/:id/options", func(c *gin.Context) {
		handler.GetQuestionOptions(c, db)
	})
	routes.POST("/:id/check", func(c *gin.Context) {
		handler.CheckQuestionOptions(c, db)
	})
	routes.GET("/answer-stats", func(c *gin.Context) {
		handler.GetAnswerStats(c, db)
	})
}
