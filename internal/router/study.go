package router

import (
	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/handler"
)

func registerStudyRoutes(api gin.IRouter, h *handler.Handler) {
	api.POST("/study-sessions", h.StartStudy)
	api.PATCH("/study-sessions/:id", h.PatchStudy)
}
