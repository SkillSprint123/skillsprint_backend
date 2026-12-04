package handler

import (
	"errors"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/auth"
	"skillsprint_back/internal/httpx"
	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository"
)

type accountCredentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type accountRegistration struct {
	accountCredentials
	DisplayName string `json:"display_name"`
}

type accountSession struct {
	User      model.User `json:"user"`
	Token     string     `json:"session_token"`
	ExpiresIn int64      `json:"expires_in"`
}

func (h *Handler) Register(c *gin.Context) {
	h.register(c, writeSession)
}

func (h *Handler) RegisterBrowser(c *gin.Context) {
	h.register(c, h.writeBrowserSession)
}

func (h *Handler) register(c *gin.Context, writeSession func(*gin.Context, int, model.User, string)) {
	var input accountRegistration
	if !httpx.BindJSON(c, &input) {
		return
	}
	email, err := auth.NormalizeEmail(input.Email)
	if err != nil {
		httpx.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	name := strings.TrimSpace(input.DisplayName)
	if utf8.RuneCountInString(name) > 100 || strings.ContainsFunc(name, unicode.IsControl) {
		httpx.Error(c, http.StatusBadRequest, "Enter a valid display name (up to 100 characters)")
		return
	}
	if name == "" {
		name, _, _ = strings.Cut(email, "@")
	}
	hash, err := auth.HashPassword(input.Password)
	if errors.Is(err, auth.ErrPassword) {
		httpx.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	token := auth.NewSessionToken()
	user, err := h.Store.RegisterAccount(c.Request.Context(), name, email, hash, token)
	if errors.Is(err, repository.ErrConflict) {
		httpx.Error(c, http.StatusConflict, "Email is already registered")
		return
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	writeSession(c, http.StatusCreated, user, token)
}

func (h *Handler) Login(c *gin.Context) {
	h.login(c, writeSession)
}

func (h *Handler) LoginBrowser(c *gin.Context) {
	h.login(c, h.writeBrowserSession)
}

func (h *Handler) login(c *gin.Context, writeSession func(*gin.Context, int, model.User, string)) {
	var input accountCredentials
	if !httpx.BindJSON(c, &input) {
		return
	}
	email, err := auth.NormalizeEmail(input.Email)
	if err != nil || input.Password == "" || len(input.Password) > 72 {
		httpx.Error(c, http.StatusUnauthorized, "Invalid email or password")
		return
	}
	ctx := c.Request.Context()
	user, hash, err := h.Store.AccountByEmail(ctx, email)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		httpx.Fail(c, err)
		return
	}
	if !auth.PasswordMatches(hash, input.Password) {
		httpx.Error(c, http.StatusUnauthorized, "Invalid email or password")
		return
	}
	token := auth.NewSessionToken()
	if err := h.Store.CreateSession(ctx, user.ID, token); err != nil {
		httpx.Fail(c, err)
		return
	}
	writeSession(c, http.StatusOK, user, token)
}

func (h *Handler) Logout(c *gin.Context) {
	if h.revokeSession(c, auth.SessionToken(c.GetHeader("Authorization"))) {
		c.Status(http.StatusNoContent)
	}
}

func (h *Handler) LogoutBrowser(c *gin.Context) {
	if !h.revokeSession(c, h.browserSessions.Token(c.Request)) {
		return
	}
	h.browserSessions.Set(c.Writer, c.Request, "")
	c.Status(http.StatusNoContent)
}

func (h *Handler) revokeSession(c *gin.Context, token string) bool {
	if token == "" {
		return true
	}
	if err := h.Store.DeleteSession(c.Request.Context(), token); err != nil {
		httpx.Fail(c, err)
		return false
	}
	return true
}

func writeSession(c *gin.Context, status int, user model.User, token string) {
	c.JSON(status, accountSession{
		User:      user,
		Token:     token,
		ExpiresIn: int64(auth.SessionLifetime.Seconds()),
	})
}

func (h *Handler) writeBrowserSession(c *gin.Context, status int, user model.User, token string) {
	h.browserSessions.Set(c.Writer, c.Request, token)
	writeBrowserUser(c, status, user)
}
