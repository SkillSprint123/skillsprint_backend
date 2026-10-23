package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/httpx"
	"skillsprint_back/internal/model"
)

func period(c *gin.Context, u model.User) (time.Time, time.Time, bool) {
	loc := model.Location(u)
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	from, to := today.AddDate(0, 0, -6), today
	var err error
	if raw := c.Query("from"); raw != "" {
		from, err = time.ParseInLocation("2006-01-02", raw, loc)
		if err != nil {
			httpx.Error(c, 400, "from must be YYYY-MM-DD")
			return from, to, false
		}
	}
	if raw := c.Query("to"); raw != "" {
		to, err = time.ParseInLocation("2006-01-02", raw, loc)
		if err != nil {
			httpx.Error(c, 400, "to must be YYYY-MM-DD")
			return from, to, false
		}
	}
	if from.After(to) || to.After(today) || !to.Before(from.AddDate(0, 0, 366)) {
		httpx.Error(c, 400, "Invalid date range: use up to 366 days ending no later than today")
		return from, to, false
	}
	return from, to, true
}

func (h *Handler) GetProgress(c *gin.Context) {
	u := httpx.CurrentUser(c)
	from, to, ok := period(c, u)
	if !ok {
		return
	}
	p, err := h.Store.Progress(c.Request.Context(), u, from, to)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(200, p)
}
