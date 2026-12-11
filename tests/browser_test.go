package tests

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/auth"
	"skillsprint_back/internal/database"
	"skillsprint_back/internal/dto"
	"skillsprint_back/internal/model"
	"skillsprint_back/internal/router"
)

const (
	browserAPI    = "/api/browser"
	browserOrigin = "http://localhost:8099"
	browserMarker = "X-SkillSprint-Request"
)

func TestBrowserCORS(t *testing.T) {
	engine := gin.New()
	router.RoutesWithConfig(engine, nil, router.Config{
		AllowedOrigins:    []string{browserOrigin},
		DevelopmentUserID: 1,
	})
	for _, tc := range []struct {
		name, method, path, origin, marker string
		status                             int
	}{
		{"preflight", "OPTIONS", "/goal", browserOrigin, "", 204},
		{"untrusted preflight", "OPTIONS", "/goal", "https://untrusted.example", "", 403},
		{"untrusted registration", "POST", "/auth/register", "https://untrusted.example", "1", 403},
		{"missing origin", "POST", "/auth/login", "", "1", 403},
		{"missing marker", "POST", "/auth/login", browserOrigin, "", 403},
		{"wrong marker", "DELETE", "/auth/session", browserOrigin, "0", 403},
		{"valid mutation without session", "PUT", "/goal", browserOrigin, "1", 401},
		{"plan requires session", "GET", "/plan", browserOrigin, "", 401},
		{"task update requires session", "PATCH", "/plan/tasks/1", browserOrigin, "1", 401},
		{"task update requires marker", "PATCH", "/plan/tasks/1", browserOrigin, "", 403},
		{"health without origin or database", "GET", "/health", "", "", 503},
		{"practice requires session", "POST", "/practice-sessions", browserOrigin, "1", 401},
		{"study requires session", "POST", "/study-sessions", browserOrigin, "1", 401},
		{"study report requires marker", "PATCH", "/study-sessions/1", browserOrigin, "", 403},
		{"progress requires session", "GET", "/progress", browserOrigin, "", 401},
		{"answer requires marker", "POST", "/questions/1/check", browserOrigin, "", 403},
		{"session required for read", "GET", "/me", browserOrigin, "", 401},
		{"ignores session header", "GET", "/me", browserOrigin, "", 401},
		{"untrusted read", "GET", "/me", "https://untrusted.example", "", 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := browserAPI + tc.path
			req := httptest.NewRequest(tc.method, path, nil)
			req.Header.Set("Origin", tc.origin)
			req.Header.Set(browserMarker, tc.marker)
			if tc.name == "ignores session header" {
				req.Header.Set("Authorization", "Session "+strings.Repeat("a", 64))
			}
			if tc.method == http.MethodOptions {
				req.Header.Set("Access-Control-Request-Method", "PUT")
				req.Header.Set("Access-Control-Request-Headers", "content-type, x-skillsprint-request")
			}
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			assertStatus(t, rec, tc.status)
			headers := rec.Header()
			if headers.Get("Vary") != "Origin" {
				t.Fatalf("Vary = %q", headers.Get("Vary"))
			}
			if tc.origin == browserOrigin {
				if headers.Get("Access-Control-Allow-Origin") != browserOrigin || headers.Get("Access-Control-Allow-Credentials") != "true" {
					t.Fatal("missing credentialed CORS headers")
				}
			} else if headers.Get("Access-Control-Allow-Origin") != "" || headers.Get("Access-Control-Allow-Credentials") != "" {
				t.Fatal("unexpected CORS permission")
			}
			if tc.name == "preflight" {
				if headers.Get("Access-Control-Allow-Headers") != "Content-Type, "+browserMarker || !strings.Contains(headers.Get("Access-Control-Allow-Methods"), "PUT") {
					t.Fatal("preflight did not allow the requested method and headers")
				}
			}
			if tc.method != http.MethodOptions {
				assertDocumentedResponse(t, tc.method, path, rec)
			}
		})
	}
}

func TestBrowserAccountSessionsIntegration(t *testing.T) {
	t.Run("same site", func(t *testing.T) {
		testBrowserAccountSessions(t, "http://localhost:8080", browserOrigin, false)
	})
	t.Run("cross site", func(t *testing.T) {
		testBrowserAccountSessions(t, "https://api.example.test", "https://app.example.org", true)
	})
}

func testBrowserAccountSessions(t *testing.T, apiOrigin, frontendOrigin string, partitioned bool) {
	t.Helper()
	db := newTestDatabase(t)
	engine := gin.New()
	router.RoutesWithConfig(engine, db, router.Config{
		AllowedOrigins:           []string{frontendOrigin},
		PartitionBrowserSessions: partitioned,
		GigaChat:                 &stubInterviewProvider{},
	})
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		path = browserAPI + path
		req := httptest.NewRequest(method, apiOrigin+path, strings.NewReader(body))
		req.Header.Set("Origin", frontendOrigin)
		if method != http.MethodGet {
			req.Header.Set(browserMarker, "1")
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		for _, cookie := range jar.Cookies(req.URL) {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		assertStatus(t, rec, status)
		assertDocumentedResponse(t, method, path, rec)
		jar.SetCookies(req.URL, rec.Result().Cookies())
		return rec
	}

	const credentials = `{"email":"browser@example.com","password":"test-password"}`
	const registration = `{"email":"browser@example.com","password":"test-password","display_name":"Browser User"}`
	health := request("GET", "/health", "", 200)
	if health.Header().Get("Cache-Control") != "no-store" || decode[dto.HealthResponse](t, health).Status != "ok" {
		t.Fatal("browser health must report ready without caching or a session")
	}
	request("GET", "/me", "", 401)
	registered := request("POST", "/auth/register", registration, 201)
	user := decode[model.User](t, registered)
	if user.ID <= 0 || user.Email != "browser@example.com" || user.Name != "Browser User" || user.Timezone == "" {
		t.Fatalf("unexpected registered user: %+v", user)
	}
	issued := assertBrowserCookie(t, registered, partitioned, partitioned, false)
	if me := decode[model.User](t, request("GET", "/me", "", 200)); me != user {
		t.Fatalf("restored user: %+v; want %+v", me, user)
	}
	assertBrowserCookie(t, request("DELETE", "/auth/session", "", 204), partitioned, partitioned, true)
	request("GET", "/me", "", 401)
	request("POST", "/auth/login", `{"email":"browser@example.com","password":"wrong-password"}`, 401)
	login := request("POST", "/auth/login", credentials, 200)
	if loggedIn := decode[model.User](t, login); loggedIn != user {
		t.Fatalf("logged-in user: %+v; want %+v", loggedIn, user)
	}
	loginCookie := assertBrowserCookie(t, login, partitioned, partitioned, false)
	if issued.Value == loginCookie.Value {
		t.Fatal("login reused the registration session")
	}
	request("GET", "/me", "", 200)
	request("GET", "/overview", "", 200)
	emptyPlan := decode[model.Plan](t, request("GET", "/plan", "", 200))
	if emptyPlan.Goal != nil || len(emptyPlan.Tasks) != 0 {
		t.Fatalf("expected an empty browser plan before creating a goal: %+v", emptyPlan)
	}
	request("GET", "/goal", "", 404)
	request("PUT", "/goal", goalBody("frontend"), 200)
	request("GET", "/goal", "", 200)
	overview := decode[model.Overview](t, request("GET", "/overview", "", 200))
	if len(overview.Plan.Today) == 0 {
		t.Fatal("expected a task for today in the browser overview")
	}
	taskID := overview.Plan.Today[0].ID
	task := decode[model.PlanTask](t, request("PATCH", fmt.Sprintf("/plan/tasks/%d", taskID), `{"completed":true}`, 200))
	if task.ID != taskID || !task.Completed || task.CompletedAt == nil {
		t.Fatalf("browser task update was not saved: %+v", task)
	}
	overview = decode[model.Overview](t, request("GET", "/overview", "", 200))
	if overview.Plan.CompletedTasks != 1 {
		t.Fatalf("browser overview reports %d completed tasks, want 1", overview.Plan.CompletedTasks)
	}
	plan := decode[model.Plan](t, request("GET", "/plan", "", 200))
	if plan.Goal == nil || len(plan.Topics) == 0 || len(plan.Tasks) == 0 || plan.CompletedTasks != 1 {
		t.Fatalf("browser plan did not reflect the saved goal and completed task: %+v", plan)
	}
	request("GET", "/interview-sessions/latest", "", 404)
	request("POST", "/interview-sessions", `{"count":6}`, 400)
	one := decode[model.InterviewSession](t, request("POST", "/interview-sessions", `{"mode":"gigachat","count":1}`, 201))
	if one.Mode != "gigachat" || one.TotalQuestions != 1 || len(one.Questions) != 1 {
		t.Fatalf("browser gigachat interview: %+v", one)
	}
	session := decode[model.InterviewSession](t, request("POST", "/interview-sessions", `{"count":5}`, 201))
	if session.Mode != "demo" || session.TotalQuestions != 5 || len(session.Questions) != 5 {
		t.Fatalf("browser demo interview: %+v", session)
	}
	request("GET", "/interview-sessions/latest", "", 200)
	interviewPath := fmt.Sprintf("/interview-sessions/%d", session.ID)
	request("GET", interviewPath, "", 200)
	answer := fmt.Sprintf(`{"question_id":%d,"answer":"Test answer"}`, session.Questions[0].ID)
	request("POST", interviewPath+"/answers", answer, 200)

	if err := database.SeedDemo(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	practice := decode[model.PracticeSession](t, request("POST", "/practice-sessions", `{"topic":"JavaScript","count":1}`, 201))
	if practice.Status != "active" || len(practice.Questions) != 1 || len(practice.Questions[0].Options) == 0 {
		t.Fatalf("unexpected browser practice: %+v", practice)
	}
	question := practice.Questions[0]
	option := question.Options[0]
	checkPath := fmt.Sprintf("/questions/%d/check", question.ID)
	checkBody := fmt.Sprintf(`{"option_id":%d,"session_id":%d}`, option.ID, practice.ID)
	result := decode[dto.CheckAnswerResponse](t, request("POST", checkPath, checkBody, 200))
	practicePath := fmt.Sprintf("/practice-sessions/%d", practice.ID)
	finished := decode[model.PracticeSession](t, request("GET", practicePath, "", 200))
	if finished.Status != "completed" || finished.AnsweredQuestions != 1 || len(finished.Questions) != 1 ||
		finished.Questions[0].SelectedOptionID == nil || *finished.Questions[0].SelectedOptionID != option.ID ||
		finished.Questions[0].IsCorrect == nil || *finished.Questions[0].IsCorrect != result.IsCorrect {
		t.Fatalf("answer was not saved in browser practice: %+v", finished)
	}

	study := decode[model.StudySession](t, request("POST", "/study-sessions", `{"kind":"practice"}`, 201))
	studyPath := fmt.Sprintf("/study-sessions/%d", study.ID)
	report := `{"sequence":1,"active_seconds":1,"completed":true}`
	saved := decode[model.StudySession](t, request("PATCH", studyPath, report, 200))
	if saved.ActiveSeconds != 1 || saved.LastSequence != 1 || saved.CompletedAt == nil {
		t.Fatalf("study report was not saved: %+v", saved)
	}
	request("PATCH", studyPath, report, 200)
	progress := decode[model.Progress](t, request("GET", "/progress", "", 200))
	if progress.Summary.StudySeconds != 1 || progress.Summary.TotalAttempts != 1 {
		t.Fatalf("browser progress: %+v", progress.Summary)
	}

	assertBrowserCookie(t, request("DELETE", "/auth/session", "", 204), partitioned, partitioned, true)
	request("GET", "/me", "", 401)
	assertBrowserCookie(t, request("DELETE", "/auth/session", "", 204), partitioned, partitioned, true)

	// An explicitly replayed cookie must also fail after the database session is revoked.
	meURL := httptest.NewRequest("GET", apiOrigin+browserAPI+"/me", nil).URL
	jar.SetCookies(meURL, []*http.Cookie{loginCookie})
	request("GET", "/me", "", 401)
}

func TestBrowserCookieSecure(t *testing.T) {
	for _, endpoint := range []string{"https://localhost:8080", "https://api.example.test", "http://api.example.test"} {
		t.Run(endpoint, func(t *testing.T) {
			req := httptest.NewRequest("POST", endpoint+browserAPI+"/auth/login", nil)
			rec := httptest.NewRecorder()
			sessions := auth.BrowserSessions{}
			sessions.Set(rec, req, auth.NewSessionToken())
			assertBrowserCookie(t, rec, true, false, false)
		})
	}
}

func assertBrowserCookie(t *testing.T, rec *httptest.ResponseRecorder, secure, partitioned, deleted bool) *http.Cookie {
	t.Helper()
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	cookie := cookies[0]
	name, sameSite := "skillsprint_browser_session", http.SameSiteStrictMode
	if partitioned {
		name, sameSite = "__Secure-skillsprint_browser_session", http.SameSiteNoneMode
	}
	if cookie.Name != name || cookie.Path != browserAPI || cookie.Domain != "" || !cookie.HttpOnly ||
		cookie.SameSite != sameSite || cookie.Secure != secure || cookie.Partitioned != partitioned {
		t.Fatal("unexpected browser cookie attributes")
	}
	if deleted {
		if cookie.MaxAge != -1 || cookie.Value != "" || cookie.Expires.IsZero() {
			t.Fatal("browser cookie was not cleared")
		}
	} else if cookie.MaxAge != int(auth.SessionLifetime.Seconds()) || len(cookie.Value) != 64 || strings.Contains(rec.Body.String(), cookie.Value) {
		t.Fatal("unexpected cookie lifetime, value, or token in response body")
	}
	return cookie
}
