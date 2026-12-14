package router

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/handler"
)

func registerPracticeRoutes(api gin.IRouter, h *handler.Handler) {
	api.POST("/practice-sessions", h.StartPractice)
	api.GET("/practice-sessions/:id", h.GetPractice)
	api.POST("/practice-sessions/:id/answers", h.CheckPracticeSelection)
	api.PUT("/practice-sessions/:id/plan-topics/:question_id", h.SavePracticeReviewTask)
	api.POST("/questions/:id/check", h.CheckQuestionOptions)
}
