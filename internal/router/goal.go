package router

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/handler"
)

func registerGoalRoutes(api gin.IRouter, h *handler.Handler) {
	api.GET("/goal", h.GetGoal)
	api.PUT("/goal", h.PutGoal)
}
