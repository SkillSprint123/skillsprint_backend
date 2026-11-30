package tests

import (
	"fmt"
	"strings"
	"testing"

	"skillsprint_back/internal/auth"
	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository/postgres"
	"skillsprint_back/internal/router"
)

type loginSession struct {
	User  model.User `json:"user"`
	Token string     `json:"session_token"`
}

func TestAccountSessionsIntegration(t *testing.T) {
	db := newTestDatabase(t)
	cli, _ := setupApp(t, db, router.Config{})
	browser := apiClient{t: t, handler: cli.handler}
	const registration = `{"email":"  New@Example.COM  ","password":"test-password","display_name":"New User"}`
	browser.request("POST", "/api/auth/register", `{"email":"bad","password":"test-password"}`, 400)
	browser.request("POST", "/api/auth/register", `{"email":"new@example.com","password":"short"}`, 400)
	registered := decode[loginSession](t, browser.request("POST", "/api/auth/register", registration, 201))
	if registered.User.Email != "new@example.com" || registered.User.Name != "New User" || registered.User.IsAdmin {
		t.Fatalf("registered user: %+v", registered.User)
	}
	browser.request("POST", "/api/auth/register", `{"email":"new@example.com","password":"another-password"}`, 409)
	browser.request("POST", "/api/auth/login", `{"email":"new@example.com","password":"incorrect"}`, 401)
	login := decode[loginSession](t, browser.request("POST", "/api/auth/login", `{"email":"NEW@example.com","password":"test-password"}`, 200))
	if login.User.ID != registered.User.ID || login.Token == registered.Token {
		t.Fatal("login did not open a new session for the registered account")
	}
	browser.authorization = "Session " + login.Token
	me := decode[model.User](t, browser.request("GET", "/api/me", "", 200))
	if me.ID != registered.User.ID {
		t.Fatalf("session user: %+v", me)
	}

	cli.request("PUT", "/api/goal", goalBody("frontend"), 200)
	interview := decode[model.InterviewSession](t, cli.request("POST", "/api/interview-sessions", `{"mode":"demo"}`, 201))
	browser.request("GET", fmt.Sprintf("/api/interview-sessions/%d", interview.ID), "", 404)
	browser.request("GET", "/api/goal", "", 404)

	hash, err := auth.HashPassword("cli-test-password")
	if err != nil {
		t.Fatal(err)
	}
	store := postgres.Store{DB: db}
	id, err := store.BindAccountEmail(t.Context(), strings.TrimPrefix(cli.authorization, "Bearer "), "cli@example.com", hash)
	if err != nil || id != 1 {
		t.Fatalf("bind CLI email: id=%d err=%v", id, err)
	}
	cliLogin := decode[loginSession](t, browser.request("POST", "/api/auth/login", `{"email":"cli@example.com","password":"cli-test-password"}`, 200))
	if cliLogin.User.ID != id {
		t.Fatalf("bound user: %+v", cliLogin.User)
	}
	bound := apiClient{t, cli.handler, "Session " + cliLogin.Token}
	bound.request("GET", fmt.Sprintf("/api/interview-sessions/%d", interview.ID), "", 200)
	cli.request("GET", "/api/me", "", 200)

	browser.request("DELETE", "/api/auth/session", "", 204)
	browser.request("GET", "/api/me", "", 401)
	browser.request("DELETE", "/api/auth/session", "", 204)
	if _, err := db.Exec(`UPDATE account_sessions SET expires_at = NOW() WHERE token_hash = $1`, auth.TokenHash(registered.Token)); err != nil {
		t.Fatal(err)
	}
	browser.authorization = "Session " + registered.Token
	browser.request("GET", "/api/me", "", 401)
	bound.request("GET", "/api/me", "", 200)
}
