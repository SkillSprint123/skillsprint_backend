package router

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/handler"
)

func registerInterviewRoutes(api gin.IRouter, h *handler.Handler) {
	api.POST("/interview-sessions", h.StartInterview)
	api.GET("/interview-sessions/latest", h.GetLatestInterview)
	api.GET("/interview-sessions/:id", h.GetInterview)
	api.POST("/interview-sessions/:id/answers", h.AnswerInterview)
	api.PUT("/interview-sessions/:id/plan-topics/:question_id", h.SaveInterviewReviewTask)
}
