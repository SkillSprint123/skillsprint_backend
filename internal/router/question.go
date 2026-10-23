package router

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/handler"
	"skillsprint_back/internal/middleware"
)

func registerQuestionRoutes(api gin.IRouter, h *handler.Handler) {
	api.GET("/questions", h.GetQuestions)
	api.GET("/questions/:id", h.GetQuestion)
	api.POST("/questions", middleware.RequireAdmin, h.CreateQuestion)
	api.PUT("/questions/:id", middleware.RequireAdmin, h.UpdateQuestion)
	api.DELETE("/questions/:id", middleware.RequireAdmin, h.DeleteQuestion)
	api.GET("/questions/:id/options", h.GetQuestionOptions)
	api.POST("/questions/:id/check", h.CheckQuestionOptions)
	api.GET("/questions/answer-stats", h.GetAnswerStats)
}
