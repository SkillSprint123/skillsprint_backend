package httpx

import (
	"context"
	"errors"
	"log"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/dto"
	"skillsprint_back/internal/interview"
	"skillsprint_back/internal/repository"
)

func Error(c *gin.Context, status int, message string) {
	c.JSON(status, dto.ErrorResponse{Error: message})
}

func Abort(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, dto.ErrorResponse{Error: message})
}

func Fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		Error(c, 404, "Resource not found")
	case errors.Is(err, repository.ErrConflict):
		Error(c, 409, "Resource conflicts with current state")
	case errors.Is(err, repository.ErrInvalid):
		Error(c, 400, "Invalid request")
	case errors.Is(err, interview.ErrUnavailable):
		log.Printf("interview provider: %v", err)
		Error(c, 503, "Interview provider unavailable; retry later")
	case errors.Is(err, context.DeadlineExceeded):
		Error(c, 504, "Request timed out")
	default:
		log.Printf("API error: %v", err)
		Error(c, 500, "Internal Server Error")
	}
}
