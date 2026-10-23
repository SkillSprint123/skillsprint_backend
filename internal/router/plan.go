package router

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/handler"
)

func registerPlanRoutes(api gin.IRouter, h *handler.Handler) {
	api.GET("/plan", h.GetPlan)
	api.PATCH("/plan/tasks/:id", h.PatchTask)
}
