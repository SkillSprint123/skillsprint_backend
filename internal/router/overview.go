package router

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/handler"
)

func registerOverviewRoutes(api gin.IRouter, h *handler.Handler) {
	api.GET("/overview", h.GetOverview)
}
