package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"skillsprint_back/internal/interview"
	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository"
)

type API struct {
	Store                repository.Store
	DevelopmentUserID    int64
	DefaultInterviewMode string
	GigaChat             interview.Provider
}

func CurrentUser(c *gin.Context) model.User {
	value, _ := c.Get("user")
	u, _ := value.(model.User)
	return u
}
func (a API) Authenticate(c *gin.Context) {
	header := c.GetHeader("Authorization")
	token := ""
	if header != "" {
		parts := strings.Fields(header)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(401, gin.H{"error": "Bearer token required"})
			return
		}
		token = parts[1]
	}
	if token == "" && a.DevelopmentUserID == 0 {
		c.AbortWithStatusJSON(401, gin.H{"error": "Bearer token required"})
		return
	}
	user, err := a.Store.User(c.Request.Context(), a.DevelopmentUserID, token)
	if errors.Is(err, repository.ErrNotFound) {
		c.AbortWithStatusJSON(401, gin.H{"error": "Invalid credentials"})
		return
	}
	if err != nil {
		fail(c, err)
		c.Abort()
		return
	}
	c.Set("user", user)
	c.Next()
}
func RequireAdmin(c *gin.Context) {
	if !CurrentUser(c).IsAdmin {
		c.AbortWithStatusJSON(403, gin.H{"error": "Administrator access required"})
		return
	}
	c.Next()
}
func fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		c.JSON(404, gin.H{"error": "Resource not found"})
	case errors.Is(err, repository.ErrConflict):
		c.JSON(409, gin.H{"error": "Resource conflicts with current state"})
	case errors.Is(err, repository.ErrInvalid):
		c.JSON(400, gin.H{"error": "Invalid request"})
	case errors.Is(err, interview.ErrUnavailable):
		log.Printf("interview provider: %v", err)
		c.JSON(503, gin.H{"error": "Interview provider unavailable; retry later"})
	case errors.Is(err, context.DeadlineExceeded):
		c.JSON(504, gin.H{"error": "Request timed out"})
	default:
		log.Printf("API error: %v", err)
		c.JSON(500, gin.H{"error": "Internal Server Error"})
	}
}
func bind(c *gin.Context, dst any) bool {
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		c.JSON(400, gin.H{"error": "Invalid JSON request body"})
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		c.JSON(400, gin.H{"error": "Request body must contain one JSON object"})
		return false
	}
	return true
}
func positiveID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(400, gin.H{"error": "Invalid resource ID"})
		return 0, false
	}
	return id, true
}
func (a API) Me(c *gin.Context) { c.JSON(200, CurrentUser(c)) }
func (a API) GetGoal(c *gin.Context) {
	goal, err := a.Store.Goal(c.Request.Context(), CurrentUser(c))
	if err != nil {
		fail(c, err)
		return
	}
	if goal == nil {
		fail(c, repository.ErrNotFound)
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
func (a API) PutGoal(c *gin.Context) {
	var input model.GoalInput
	if !bind(c, &input) {
		return
	}
	date, err := time.Parse("2006-01-02", input.InterviewDate)
	today, _ := time.Parse("2006-01-02", time.Now().In(repository.Location(CurrentUser(c))).Format("2006-01-02"))
	if !validRole(input.Role) || !validLevels(input.CurrentLevel, input.TargetLevel) || err != nil || date.Before(today) || input.DailyMinutes < 5 || input.DailyMinutes > 480 {
		c.JSON(400, gin.H{"error": "Invalid goal: check role, levels, future date and daily_minutes (5..480)"})
		return
	}
	goal, err := a.Store.SaveGoal(c.Request.Context(), CurrentUser(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, goal)
}
func (a API) GetPlan(c *gin.Context) {
	plan, err := a.Store.Plan(c.Request.Context(), CurrentUser(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, plan)
}
func (a API) PatchTask(c *gin.Context) {
	id, ok := positiveID(c)
	if !ok {
		return
	}
	var input struct {
		Completed *bool `json:"completed"`
	}
	if !bind(c, &input) {
		return
	}
	if input.Completed == nil {
		c.JSON(400, gin.H{"error": "completed is required"})
		return
	}
	task, err := a.Store.SetTaskCompleted(c.Request.Context(), CurrentUser(c), id, *input.Completed)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, task)
}
func (a API) StartPractice(c *gin.Context) {
	var input struct {
		Topic      string `json:"topic"`
		Difficulty string `json:"difficulty"`
		Count      int    `json:"count"`
	}
	if !bind(c, &input) {
		return
	}
	if input.Count == 0 {
		input.Count = 3
	}
	input.Topic = strings.TrimSpace(input.Topic)
	input.Difficulty = strings.TrimSpace(input.Difficulty)
	if input.Count < 1 || input.Count > 20 || len(input.Topic) > 100 || len(input.Difficulty) > 30 {
		c.JSON(400, gin.H{"error": "Invalid practice options; count must be 1..20"})
		return
	}
	session, err := a.Store.StartPractice(c.Request.Context(), CurrentUser(c), input.Topic, input.Difficulty, input.Count)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(201, session)
}
func (a API) GetPractice(c *gin.Context) {
	id, ok := positiveID(c)
	if !ok {
		return
	}
	session, err := a.Store.Practice(c.Request.Context(), CurrentUser(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, session)
}
func (a API) provider(mode string) interview.Provider {
	if mode == "demo" {
		return interview.Demo{}
	}
	if mode == "gigachat" {
		return a.GigaChat
	}
	return nil
}
func (a API) StartInterview(c *gin.Context) {
	var input struct {
		Mode string `json:"mode"`
	}
	if !bind(c, &input) {
		return
	}
	if input.Mode == "" {
		input.Mode = a.DefaultInterviewMode
	}
	if input.Mode == "" {
		input.Mode = "demo"
	}
	if input.Mode != "demo" && input.Mode != "gigachat" {
		c.JSON(400, gin.H{"error": "mode must be demo or gigachat"})
		return
	}
	p := a.provider(input.Mode)
	if p == nil {
		fail(c, interview.ErrUnavailable)
		return
	}
	goal, err := a.Store.Goal(c.Request.Context(), CurrentUser(c))
	if err != nil {
		fail(c, err)
		return
	}
	if goal == nil {
		c.JSON(409, gin.H{"error": "Save your goal before starting an interview"})
		return
	}
	questions, err := p.Questions(c.Request.Context(), goal.GoalInput)
	if err != nil {
		fail(c, err)
		return
	}
	session, err := a.Store.StartInterview(c.Request.Context(), CurrentUser(c), goal.GoalInput, input.Mode, questions)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(201, session)
}
func (a API) GetInterview(c *gin.Context) {
	id, ok := positiveID(c)
	if !ok {
		return
	}
	session, err := a.Store.Interview(c.Request.Context(), CurrentUser(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, session)
}
func (a API) AnswerInterview(c *gin.Context) {
	id, ok := positiveID(c)
	if !ok {
		return
	}
	var input struct {
		QuestionID int64  `json:"question_id"`
		Answer     string `json:"answer"`
	}
	if !bind(c, &input) {
		return
	}
	input.Answer = strings.TrimSpace(input.Answer)
	if input.QuestionID <= 0 || input.Answer == "" || len([]rune(input.Answer)) > 10000 {
		c.JSON(400, gin.H{"error": "question_id and a nonempty answer up to 10000 characters are required"})
		return
	}
	session, err := a.Store.AnswerInterview(c.Request.Context(), CurrentUser(c), id, input.QuestionID, input.Answer, a.provider)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, session)
}
func (a API) StartStudy(c *gin.Context) {
	var input struct {
		Kind string `json:"kind"`
	}
	if !bind(c, &input) {
		return
	}
	if input.Kind != "theory" && input.Kind != "practice" && input.Kind != "interview" {
		c.JSON(400, gin.H{"error": "kind must be theory, practice or interview"})
		return
	}
	session, err := a.Store.StartStudy(c.Request.Context(), CurrentUser(c), input.Kind)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(201, session)
}
func (a API) PatchStudy(c *gin.Context) {
	id, ok := positiveID(c)
	if !ok {
		return
	}
	var input struct {
		Sequence      int  `json:"sequence"`
		ActiveSeconds *int `json:"active_seconds"`
		Completed     bool `json:"completed"`
	}
	if !bind(c, &input) {
		return
	}
	if input.Sequence <= 0 || input.ActiveSeconds == nil || *input.ActiveSeconds < 0 || *input.ActiveSeconds > 300 || (*input.ActiveSeconds == 0 && !input.Completed) {
		c.JSON(400, gin.H{"error": "sequence and active_seconds (1..300; 0 only to finish) are required"})
		return
	}
	session, err := a.Store.ReportStudy(c.Request.Context(), CurrentUser(c), id, input.Sequence, *input.ActiveSeconds, input.Completed)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, session)
}
func period(c *gin.Context, u model.User) (time.Time, time.Time, bool) {
	loc := repository.Location(u)
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	from, to := today.AddDate(0, 0, -6), today
	var err error
	if raw := c.Query("from"); raw != "" {
		from, err = time.ParseInLocation("2006-01-02", raw, loc)
		if err != nil {
			c.JSON(400, gin.H{"error": "from must be YYYY-MM-DD"})
			return from, to, false
		}
	}
	if raw := c.Query("to"); raw != "" {
		to, err = time.ParseInLocation("2006-01-02", raw, loc)
		if err != nil {
			c.JSON(400, gin.H{"error": "to must be YYYY-MM-DD"})
			return from, to, false
		}
	}
	if from.After(to) || to.After(today) || !to.Before(from.AddDate(0,0,366)) {
		c.JSON(400, gin.H{"error": "Invalid date range: use up to 366 days ending no later than today"})
		return from, to, false
	}
	return from, to, true
}
func (a API) GetProgress(c *gin.Context) {
	u := CurrentUser(c)
	from, to, ok := period(c, u)
	if !ok {
		return
	}
	p, err := a.Store.Progress(c.Request.Context(), u, from, to)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, p)
}
func (a API) GetOverview(c *gin.Context) {
	u := CurrentUser(c)
	from, to, ok := period(c, u)
	if !ok {
		return
	}
	plan, err := a.Store.Plan(c.Request.Context(), u)
	if err != nil {
		fail(c, err)
		return
	}
	progress, err := a.Store.Progress(c.Request.Context(), u, from, to)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, model.Overview{User: u, Plan: plan, Progress: progress})
}
