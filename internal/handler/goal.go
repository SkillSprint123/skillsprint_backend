package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/dto"
	"skillsprint_back/internal/httpx"
	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository"
)

func (h *Handler) GetGoal(c *gin.Context) {
	goal, err := h.Store.Goal(c.Request.Context(), httpx.CurrentUser(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if goal == nil {
		httpx.Fail(c, repository.ErrNotFound)
		return
	}
	c.JSON(200, goal)
}

func validRole(role string) bool {
	return role == "frontend" || role == "backend" || role == "fullstack"
}

func validLevels(current, target string) bool {
	levels := map[string]int{"junior": 1, "middle": 2, "senior": 3}
	return levels[current] > 0 && levels[target] >= levels[current]
}

func (h *Handler) PutGoal(c *gin.Context) {
	var input dto.SaveGoalRequest
	if !httpx.BindJSON(c, &input) {
		return
	}
	date, err := time.Parse("2006-01-02", input.InterviewDate)
	today, _ := time.Parse("2006-01-02", time.Now().In(model.Location(httpx.CurrentUser(c))).Format("2006-01-02"))
	if !validRole(input.Role) || !validLevels(input.CurrentLevel, input.TargetLevel) ||
		err != nil || date.Before(today) || input.DailyMinutes < 5 || input.DailyMinutes > 480 {
		httpx.Error(c, 400, "Invalid goal: check role, levels, future date and daily_minutes (5..480)")
		return
	}
	goal, err := h.Store.SaveGoal(c.Request.Context(), httpx.CurrentUser(c), input.Settings())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(200, goal)
}
