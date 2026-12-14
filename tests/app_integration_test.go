package tests

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"skillsprint_back/internal/auth"
	"skillsprint_back/internal/database"
	"skillsprint_back/internal/dto"
	"skillsprint_back/internal/interview"
	"skillsprint_back/internal/model"
	"skillsprint_back/internal/repository/postgres"
	"skillsprint_back/internal/router"
)

type apiClient struct {
	t             *testing.T
	handler       http.Handler
	authorization string
}

func (a apiClient) request(method, path, body string, code int) *httptest.ResponseRecorder {
	a.t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if a.authorization != "" {
		r.Header.Set("Authorization", a.authorization)
	}
	w := httptest.NewRecorder()
	a.handler.ServeHTTP(w, r)
	assertStatus(a.t, w, code)
	assertDocumentedResponse(a.t, method, path, w)
	return w
}
func decode[T any](t *testing.T, r *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(r.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode: %v: %s", err, r.Body.String())
	}
	return v
}
func setupApp(t *testing.T, db *sql.DB, cfg router.Config) (apiClient, apiClient) {
	t.Helper()
	token1, token2 := strings.Repeat("a", 40), strings.Repeat("b", 40)
	for i, token := range []string{token1, token2} {
		if _, err := db.Exec(`INSERT INTO api_tokens(token_hash,user_id) VALUES($1,$2)`, auth.TokenHash(token), i+1); err != nil {
			t.Fatal(err)
		}
	}
	engine := gin.New()
	router.RoutesWithConfig(engine, db, cfg)
	return apiClient{t, engine, "Bearer " + token1}, apiClient{t, engine, "Bearer " + token2}
}
func goalBody(role string) string {
	return fmt.Sprintf(`{"role":%q,"current_level":"junior","target_level":"middle","interview_date":%q,"daily_minutes":45}`, role, time.Now().AddDate(0, 0, 21).Format("2006-01-02"))
}
func TestApplicationFlowIntegration(t *testing.T) {
	db := newTestDatabase(t)
	ctx := context.Background()
	if err := database.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := database.SeedDemo(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := database.SeedDemo(ctx, db); err != nil {
		t.Fatal(err)
	}
	var seeded int
	if err := db.QueryRow(`SELECT COUNT(*) FROM questions`).Scan(&seeded); err != nil || seeded != 14 {
		t.Fatalf("idempotent seed count=%d err=%v", seeded, err)
	}
	a, b := setupApp(t, db, router.Config{})
	anonymous := a
	anonymous.authorization = ""
	anonymous.request("GET", "/api/me", "", 401)
	anonymous.request("GET", "/health", "", 200)
	anonymous.request("GET", "/swagger/openapi.json", "", 200)
	anonymous.request("GET", "/swagger/index.html", "", 200)
	me := decode[model.User](t, a.request("GET", "/api/me", "", 200))
	if me.ID != 1 || !me.IsAdmin {
		t.Fatalf("user: %+v", me)
	}
	b.request("POST", "/api/questions", `{"text":"x","topic":"Go","difficulty":"1"}`, 403)
	a.request("GET", "/api/goal", "", 404)
	empty := decode[model.Plan](t, a.request("GET", "/api/plan", "", 200))
	if empty.Goal != nil || empty.TotalTasks != 0 || empty.Tasks == nil || empty.Today == nil {
		t.Fatalf("empty plan: %+v", empty)
	}
	a.request("PUT", "/api/goal", `{"role":"unknown"}`, 400)
	goal := decode[model.Goal](t, a.request("PUT", "/api/goal", goalBody("frontend"), 200))
	if goal.Role != "frontend" {
		t.Fatal("wrong goal")
	}
	plan := decode[model.Plan](t, a.request("GET", "/api/plan", "", 200))
	if plan.TotalTasks != 8 || len(plan.Topics) != 4 || len(plan.Today) == 0 {
		t.Fatalf("plan: %+v", plan)
	}
	taskPath := fmt.Sprintf("/api/plan/tasks/%d", plan.Tasks[0].ID)
	task := decode[model.PlanTask](t, a.request("PATCH", taskPath, `{"completed":true}`, 200))
	if !task.Completed || task.CompletedAt == nil {
		t.Fatal("task not marked")
	}
	b.request("PATCH", taskPath, `{"completed":false}`, 404)
	b.request("GET", "/api/goal", "", 404)
	a.request("PUT", "/api/goal", goalBody("frontend"), 200)
	plan = decode[model.Plan](t, a.request("GET", "/api/plan", "", 200))
	if plan.CompletedTasks != 1 {
		t.Fatal("goal edit lost completion")
	}
	a.request("PATCH", taskPath, `{"completed":false}`, 200)
	session := decode[model.PracticeSession](t, a.request("POST", "/api/practice-sessions", `{"topic":"JavaScript","count":3}`, 201))
	if session.TotalQuestions != 3 || session.CurrentPosition != 1 {
		t.Fatalf("practice: %+v", session)
	}
	practicePath := fmt.Sprintf("/api/practice-sessions/%d", session.ID)
	b.request("GET", practicePath, "", 404)
	q := session.Questions[0]
	optionsResp := a.request("GET", fmt.Sprintf("/api/questions/%d/options", q.ID), "", 200)
	if strings.Contains(optionsResp.Body.String(), "is_correct") {
		t.Fatal("correctness leaked before answer")
	}
	next := session.Questions[1]
	a.request("POST", fmt.Sprintf("/api/questions/%d/check", next.ID), fmt.Sprintf(`{"option_id":%d,"session_id":%d}`, next.Options[0].ID, session.ID), 409)
	for i, q := range session.Questions {
		var option int64
		if err := db.QueryRow(`SELECT id FROM question_options WHERE question_id=$1 AND is_correct`, q.ID).Scan(&option); err != nil {
			t.Fatal(err)
		}
		path := fmt.Sprintf("/api/questions/%d/check", q.ID)
		body := fmt.Sprintf(`{"option_id":%d,"session_id":%d}`, option, session.ID)
		b.request("POST", path, body, 404)
		result := decode[dto.CheckAnswerResponse](t, a.request("POST", path, body, 200))
		if !result.IsCorrect {
			t.Fatal("correct answer rejected")
		}
		a.request("POST", path, body, 200)
		a.request("POST", path, fmt.Sprintf(`{"option_id":%d,"session_id":%d}`, q.Options[0].ID, session.ID), 409)
		state := decode[model.PracticeSession](t, a.request("GET", practicePath, "", 200))
		if state.AnsweredQuestions != i+1 {
			t.Fatal("duplicate answer counted")
		}
	}
	session = decode[model.PracticeSession](t, a.request("GET", practicePath, "", 200))
	if session.Status != "completed" || session.CompletedAt == nil || session.CorrectAnswers != 3 || session.CurrentPosition != 0 {
		t.Fatalf("not finished: %+v", session)
	}
	a.request("DELETE", fmt.Sprintf("/api/questions/%d", q.ID), "", 409)
	stats := decode[map[string]int](t, a.request("GET", "/api/questions/answer-stats", "", 200))
	if stats["total_attempts"] != 3 {
		t.Fatalf("stats: %+v", stats)
	}
	otherStats := decode[map[string]int](t, b.request("GET", "/api/questions/answer-stats", "", 200))
	if otherStats["total_attempts"] != 0 {
		t.Fatal("stats crossed users")
	}
	a.request("GET", "/api/interview-sessions/latest", "", 404)
	a.request("POST", "/api/interview-sessions", "null", 400)
	for _, count := range []int{1, 5} {
		started := decode[model.InterviewSession](t, a.request("POST", "/api/interview-sessions", fmt.Sprintf(`{"count":%d}`, count), 201))
		if started.Mode != "demo" || started.TotalQuestions != count || len(started.Questions) != count {
			t.Fatalf("demo interview with %d questions: %+v", count, started)
		}
	}
	interviewSession := decode[model.InterviewSession](t, a.request("POST", "/api/interview-sessions", `{}`, 201))
	interviewPath := fmt.Sprintf("/api/interview-sessions/%d", interviewSession.ID)
	b.request("GET", interviewPath, "", 404)
	a.request("POST", "/api/interview-sessions", `{"mode":"gigachat"}`, 503)
	for _, question := range interviewSession.Questions {
		body := fmt.Sprintf(`{"question_id":%d,"answer":"Пример моего ответа"}`, question.ID)
		b.request("POST", interviewPath+"/answers", body, 404)
		interviewSession = decode[model.InterviewSession](t, a.request("POST", interviewPath+"/answers", body, 200))
		a.request("POST", interviewPath+"/answers", body, 200)
		a.request("POST", interviewPath+"/answers", fmt.Sprintf(`{"question_id":%d,"answer":"Другой ответ"}`, question.ID), 409)
	}
	if interviewSession.Status != "completed" || interviewSession.AnsweredQuestions != 3 || interviewSession.AverageScore != nil {
		t.Fatalf("demo: %+v", interviewSession)
	}
	for _, question := range interviewSession.Questions {
		if question.Score != nil {
			t.Fatalf("demo question %d has a score: %d", question.ID, *question.Score)
		}
	}
	b.request("GET", "/api/interview-sessions/latest", "", 404)
	latest := decode[model.InterviewSession](t, a.request("GET", "/api/interview-sessions/latest", "", 200))
	if latest.ID != interviewSession.ID || latest.Status != "completed" || latest.Questions[2].Answer == nil {
		t.Fatalf("completed interview was not restored: %+v", latest)
	}
	restarted := decode[model.InterviewSession](t, a.request("POST", "/api/interview-sessions", `{}`, 201))
	latest = decode[model.InterviewSession](t, a.request("GET", "/api/interview-sessions/latest", "", 200))
	if latest.ID != restarted.ID || latest.ID == interviewSession.ID || latest.Status != "active" {
		t.Fatalf("newest interview was not restored: %+v", latest)
	}
	study := decode[model.StudySession](t, a.request("POST", "/api/study-sessions", `{"kind":"theory"}`, 201))
	studyPath := fmt.Sprintf("/api/study-sessions/%d", study.ID)
	a.request("PATCH", studyPath, `{"sequence":1,"active_seconds":300}`, 400)
	if _, err := db.Exec(`UPDATE study_sessions SET started_at=NOW()-INTERVAL '2 minutes',last_reported_at=NOW()-INTERVAL '2 minutes' WHERE id=$1`, study.ID); err != nil {
		t.Fatal(err)
	}
	report := `{"sequence":1,"active_seconds":60}`
	b.request("PATCH", studyPath, report, 404)
	study = decode[model.StudySession](t, a.request("PATCH", studyPath, report, 200))
	if study.ActiveSeconds != 60 {
		t.Fatal("time not recorded")
	}
	a.request("PATCH", studyPath, report, 200)
	a.request("PATCH", studyPath, `{"sequence":1,"active_seconds":61}`, 409)
	a.request("PATCH", studyPath, `{"sequence":3,"active_seconds":0,"completed":true}`, 409)
	study = decode[model.StudySession](t, a.request("PATCH", studyPath, `{"sequence":2,"active_seconds":0,"completed":true}`, 200))
	var consistentReportTime bool
	err := db.QueryRow(`
SELECT r.reported_at = s.last_reported_at AND r.reported_at = s.completed_at
FROM study_session_reports r JOIN study_sessions s ON s.id = r.session_id
WHERE r.session_id = $1 AND r.sequence = 2
`, study.ID).Scan(&consistentReportTime)
	if err != nil || !consistentReportTime {
		t.Fatalf("completion report and session timestamps differ: %v", err)
	}
	if study.CompletedAt == nil || study.ActiveSeconds != 60 {
		t.Fatal("study not finished")
	}
	overview := decode[model.Overview](t, a.request("GET", "/api/overview", "", 200))
	progress := overview.Progress
	if progress.Summary.TotalAttempts != 3 || progress.Summary.QuestionsCompleted != 3 || progress.Summary.AccuracyPercent != 100 || progress.Summary.StudySeconds != 60 || progress.Summary.StreakDays != 1 || len(progress.Days) != 7 || progress.LastPractice == nil || progress.NextFocus == nil {
		t.Fatalf("progress: %+v", progress)
	}
	other := decode[model.Progress](t, b.request("GET", "/api/progress", "", 200))
	if other.Summary.TotalAttempts != 0 || other.Summary.StudySeconds != 0 || other.LastPractice != nil {
		t.Fatal("progress crossed users")
	}
	a.request("GET", "/api/progress?from=2026-01-02&to=2026-01-01", "", 400)
	a.request("GET", "/api/progress?from=bad", "", 400)
	a.request("PUT", "/api/goal", goalBody("backend"), 200)
	changed := decode[model.Plan](t, a.request("GET", "/api/plan", "", 200))
	if changed.Goal.Role != "backend" || changed.TotalTasks != 8 || changed.CompletedTasks != 0 {
		t.Fatal("role did not replace plan")
	}
}

func TestConcurrentPracticeRetriesIntegration(t *testing.T) {
	db := newTestDatabase(t)
	if err := database.SeedDemo(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	a, _ := setupApp(t, db, router.Config{})
	session := decode[model.PracticeSession](t, a.request("POST", "/api/practice-sessions", `{"count":1}`, 201))
	q := session.Questions[0]
	body := fmt.Sprintf(`{"option_id":%d,"session_id":%d}`, q.Options[0].ID, session.ID)
	path := fmt.Sprintf("/api/questions/%d/check", q.ID)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); a.request("POST", path, body, 200) }()
	}
	wg.Wait()
	stats := decode[map[string]int](t, a.request("GET", "/api/questions/answer-stats", "", 200))
	if stats["total_attempts"] != 1 {
		t.Fatalf("duplicate attempts: %+v", stats)
	}
}

type stubInterviewProvider struct {
	request       interview.QuestionRequest
	questionLimit int
	scores        []int
	evaluations   int
	evaluationErr error
}

func (p *stubInterviewProvider) Questions(_ context.Context, input interview.QuestionRequest) ([]string, error) {
	p.request = input
	count := input.Count
	if p.questionLimit > 0 {
		count = min(count, p.questionLimit)
	}
	questions := make([]string, count)
	for i := range questions {
		questions[i] = fmt.Sprintf("Q%d", i+1)
	}
	return questions, nil
}

func (p *stubInterviewProvider) Evaluate(_ context.Context, question, answer string) (interview.Evaluation, error) {
	if p.evaluationErr != nil {
		return interview.Evaluation{}, p.evaluationErr
	}
	p.evaluations++
	if p.evaluations > len(p.scores) {
		return interview.Evaluation{}, fmt.Errorf("unexpected evaluation of %q", question)
	}
	score := p.scores[p.evaluations-1]
	return interview.Evaluation{Score: &score, Feedback: question + ": " + answer}, nil
}

func TestGigaChatInterviewIntegration(t *testing.T) {
	db := newTestDatabase(t)
	provider := &stubInterviewProvider{scores: []int{0, 50, 100}}
	a, _ := setupApp(t, db, router.Config{DefaultInterviewMode: "gigachat", GigaChat: provider})
	goal := decode[model.Goal](t, a.request("PUT", "/api/goal", goalBody("backend"), 200))

	const sessions = "/api/interview-sessions"
	session := decode[model.InterviewSession](t, a.request("POST", sessions, `{}`, 201))
	if session.Mode != "gigachat" || session.Role != goal.Role || provider.request.Goal != goal.GoalSettings ||
		provider.request.Count != 3 || len(provider.request.CompletedTasks) != 0 {
		t.Fatalf("start used mode=%q role=%q and provider request=%+v; want gigachat, %+v, 3 questions and no tasks", session.Mode, session.Role, provider.request, goal.GoalSettings)
	}
	if session.Status != "active" || session.TotalQuestions != 3 || len(session.Questions) != 3 || session.CurrentPosition != 1 {
		t.Fatalf("new interview: %+v", session)
	}

	path := fmt.Sprintf("%s/%d", sessions, session.ID)
	for i, question := range session.Questions {
		answer := fmt.Sprintf("Answer %d", i+1)
		body := fmt.Sprintf(`{"question_id":%d,"answer":%q}`, question.ID, answer)
		session = decode[model.InterviewSession](t, a.request("POST", path+"/answers", body, 200))
		if len(session.Questions) != 3 || session.AnsweredQuestions != i+1 || provider.evaluations != i+1 {
			t.Fatalf("answer %d: session=%+v evaluations=%d", i+1, session, provider.evaluations)
		}
		saved := session.Questions[i]
		if saved.ID != question.ID || saved.Answer == nil || *saved.Answer != answer ||
			saved.Feedback == nil || *saved.Feedback != question.Text+": "+answer ||
			saved.Score == nil || *saved.Score != provider.scores[i] {
			t.Fatalf("answer %d was not saved with its feedback and score: %+v", i+1, saved)
		}
		repeated := decode[model.InterviewSession](t, a.request("POST", path+"/answers", body, 200))
		if provider.evaluations != i+1 || !reflect.DeepEqual(repeated, session) {
			t.Fatalf("retry %d changed the result or called the provider: evaluations=%d session=%+v", i+1, provider.evaluations, repeated)
		}
	}

	if session.Status != "completed" || session.CurrentPosition != 0 || session.CompletedAt == nil ||
		session.AverageScore == nil || *session.AverageScore != 50 {
		t.Fatalf("completed interview: %+v", session)
	}
	for _, restoredPath := range []string{sessions + "/latest", path} {
		restored := decode[model.InterviewSession](t, a.request("GET", restoredPath, "", 200))
		if !reflect.DeepEqual(restored, session) {
			t.Fatalf("%s did not restore the completed session with all answers and scores: %+v", restoredPath, restored)
		}
	}
}

func TestGigaChatInterviewPlanAndCountIntegration(t *testing.T) {
	db := newTestDatabase(t)
	provider := &stubInterviewProvider{scores: []int{50, 60, 70, 80, 90, 100}}
	a, b := setupApp(t, db, router.Config{DefaultInterviewMode: "gigachat", GigaChat: provider})
	const sessions = "/api/interview-sessions"
	goalA := decode[model.Goal](t, a.request("PUT", "/api/goal", goalBody("backend"), 200))
	b.request("POST", sessions, `{"count":1}`, 409)
	goalB := decode[model.Goal](t, b.request("PUT", "/api/goal", goalBody("backend"), 200))
	planA := decode[model.Plan](t, a.request("GET", "/api/plan", "", 200))
	taskA := planA.Tasks[0]
	a.request("PATCH", fmt.Sprintf("/api/plan/tasks/%d", taskA.ID), `{"completed":true}`, 200)
	// An older role's completed task must be ignored even if it is still present.
	if _, err := db.Exec(`INSERT INTO plan_tasks(user_id, task_key, topic, title, kind, estimated_minutes, scheduled_date, completed)
VALUES (1, 'frontend/0', 'Old role', 'Old task', 'theory', 10, CURRENT_DATE, TRUE)`); err != nil {
		t.Fatal(err)
	}
	first := decode[model.InterviewSession](t, b.request("POST", sessions, `{"count":1}`, 201))
	if first.Mode != "gigachat" || first.TotalQuestions != 1 || len(first.Questions) != 1 ||
		provider.request.Goal != goalB.GoalSettings || provider.request.Count != 1 || len(provider.request.CompletedTasks) != 0 {
		t.Fatalf("user with no completed tasks: session=%+v request=%+v", first, provider.request)
	}
	answerPath := fmt.Sprintf("%s/%d/answers", sessions, first.ID)
	answer := fmt.Sprintf(`{"question_id":%d,"answer":"Ответ"}`, first.Questions[0].ID)
	first = decode[model.InterviewSession](t, b.request("POST", answerPath, answer, 200))
	if first.Status != "completed" || first.CurrentPosition != 0 || first.AverageScore == nil || *first.AverageScore != 50 {
		t.Fatalf("interview with one question not completed: %+v", first)
	}
	five := decode[model.InterviewSession](t, a.request("POST", sessions, `{"count":5}`, 201))
	wantTasks := []model.InterviewTask{{Topic: taskA.Topic, Title: taskA.Title}}
	if five.TotalQuestions != 5 || len(five.Questions) != 5 || provider.request.Count != 5 ||
		provider.request.Goal != goalA.GoalSettings || !reflect.DeepEqual(provider.request.CompletedTasks, wantTasks) {
		t.Fatalf("user with completed tasks: session=%+v request=%+v; want tasks %+v", five, provider.request, wantTasks)
	}
	provider.questionLimit = 1
	a.request("POST", sessions, `{"count":5}`, 503)
	restored := decode[model.InterviewSession](t, a.request("GET", sessions+"/latest", "", 200))
	if !reflect.DeepEqual(restored, five) {
		t.Fatalf("wrong question count changed the latest interview: %+v", restored)
	}
	answerPath = fmt.Sprintf("%s/%d/answers", sessions, five.ID)
	for i, question := range five.Questions {
		answer := fmt.Sprintf(`{"question_id":%d,"answer":"Ответ"}`, question.ID)
		five = decode[model.InterviewSession](t, a.request("POST", answerPath, answer, 200))
		saved := five.Questions[i]
		if saved.Score == nil || *saved.Score != provider.scores[i+1] || saved.Feedback == nil || *saved.Feedback != question.Text+": Ответ" {
			t.Fatalf("question %d was evaluated incorrectly: %+v", i+1, saved)
		}
	}
	if five.Status != "completed" || five.CurrentPosition != 0 || five.AverageScore == nil || *five.AverageScore != 80 {
		t.Fatalf("interview with five questions not completed: %+v", five)
	}
}

func TestInterviewProviderFailureIntegration(t *testing.T) {
	db := newTestDatabase(t)
	provider := &stubInterviewProvider{scores: []int{75}, evaluationErr: interview.ErrUnavailable}
	a, _ := setupApp(t, db, router.Config{GigaChat: provider})
	a.request("PUT", "/api/goal", goalBody("frontend"), 200)
	session := decode[model.InterviewSession](t, a.request("POST", "/api/interview-sessions", `{"mode":"gigachat"}`, 201))
	path := fmt.Sprintf("/api/interview-sessions/%d", session.ID)
	body := fmt.Sprintf(`{"question_id":%d,"answer":"text"}`, session.Questions[0].ID)
	a.request("POST", path+"/answers", body, 503)
	state := decode[model.InterviewSession](t, a.request("GET", path, "", 200))
	if state.AnsweredQuestions != 0 || state.CurrentPosition != 1 {
		t.Fatal("failed evaluation saved answer")
	}
	provider.evaluationErr = nil
	state = decode[model.InterviewSession](t, a.request("POST", path+"/answers", body, 200))
	if state.AnsweredQuestions != 1 || state.CurrentPosition != 2 || provider.evaluations != 1 {
		t.Fatalf("retry did not save the evaluated answer: %+v", state)
	}
}

func TestSaveInterviewReviewToPlanIntegration(t *testing.T) {
	db := newTestDatabase(t)
	a, b := setupApp(t, db, router.Config{})
	a.request("PUT", "/api/goal", goalBody("frontend"), 200)
	session := decode[model.InterviewSession](t, a.request("POST", "/api/interview-sessions", `{"count":1}`, 201))
	qid := session.Questions[0].ID
	path := fmt.Sprintf("/api/interview-sessions/%d", session.ID)
	savePath := fmt.Sprintf("%s/plan-topics/%d", path, qid)
	a.request("PUT", savePath, "", 404)
	body := fmt.Sprintf(`{"question_id":%d,"answer":"Мой ответ"}`, qid)
	session = decode[model.InterviewSession](t, a.request("POST", path+"/answers", body, 200))
	answer := session.Questions[0]
	if answer.Review == nil || answer.Score != nil || answer.Review.Verdict != "ungraded" ||
		len(answer.Review.Sources) == 0 || answer.PlanTaskID != nil {
		t.Fatalf("expected ungraded review with documentation: %+v", answer)
	}

	b.request("PUT", savePath, "", 404)
	taskID := decode[struct {
		ID int64 `json:"plan_task_id"`
	}](t, a.request("PUT", savePath, "", 200)).ID
	a.request("PATCH", fmt.Sprintf("/api/plan/tasks/%d", taskID), `{"completed":true}`, 200)

	second := decode[model.InterviewSession](t, a.request("POST", "/api/interview-sessions", `{"count":1}`, 201))
	secondQuestion := second.Questions[0].ID
	secondPath := fmt.Sprintf("/api/interview-sessions/%d", second.ID)
	a.request("POST", secondPath+"/answers", fmt.Sprintf(`{"question_id":%d,"answer":"Второй ответ"}`, secondQuestion), 200)
	a.request("PUT", fmt.Sprintf("%s/plan-topics/%d", secondPath, secondQuestion), "", 200)
	a.request("PUT", "/api/goal", goalBody("backend"), 200)

	plan := decode[model.Plan](t, a.request("GET", "/api/plan", "", 200))
	found := 0
	for _, task := range plan.Tasks {
		if task.Topic == answer.Review.Topic {
			found++
			if task.ID != taskID || !task.Completed {
				t.Fatalf("saved task was replaced or reset: %+v", task)
			}
		}
	}
	if found != 1 {
		t.Fatalf("expected exactly one saved task, got %d", found)
	}
	restored := decode[model.InterviewSession](t, a.request("GET", path, "", 200))
	if saved := restored.Questions[0].PlanTaskID; saved == nil || *saved != taskID ||
		!reflect.DeepEqual(restored.Questions[0].Review, answer.Review) {
		t.Fatalf("expected restored review and its saved topic: %+v", restored.Questions[0])
	}
}

func TestLegacySchemaUpgradeIntegration(t *testing.T) {
	db := newTestDatabase(t)
	// Recreate precisely the anonymous questions/options/attempts schema from
	// the original project inside this test's private database.
	_, err := db.Exec(`DROP SCHEMA public CASCADE; CREATE SCHEMA public;
 CREATE TABLE questions(id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,text TEXT NOT NULL,topic TEXT NOT NULL,difficulty TEXT NOT NULL);
 CREATE TABLE question_options(id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,question_id BIGINT NOT NULL REFERENCES questions(id) ON DELETE CASCADE,text TEXT NOT NULL,is_correct BOOLEAN NOT NULL DEFAULT FALSE,position INT NOT NULL,UNIQUE(question_id,position));
 CREATE TABLE answer_attempts(id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,question_id BIGINT NOT NULL REFERENCES questions(id),option_id BIGINT NOT NULL REFERENCES question_options(id),is_correct BOOLEAN NOT NULL,answered_at TIMESTAMPTZ NOT NULL DEFAULT NOW());
 INSERT INTO questions(text,topic,difficulty) VALUES('Legacy question','Go','1');
 INSERT INTO question_options(question_id,text,is_correct,position) VALUES(1,'Legacy option',TRUE,1);
 INSERT INTO answer_attempts(question_id,option_id,is_correct) VALUES(1,1,TRUE);`)
	if err != nil {
		t.Fatal(err)
	}
	if err = database.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	if err = database.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	var count, anonymous int
	if err = db.QueryRow(`SELECT COUNT(*),COUNT(*) FILTER(WHERE user_id IS NULL AND session_id IS NULL) FROM answer_attempts`).Scan(&count, &anonymous); err != nil || count != 1 || anonymous != 1 {
		t.Fatalf("legacy data lost/reassigned: count=%d anonymous=%d err=%v", count, anonymous, err)
	}
	store := postgres.Store{DB: db}
	token := strings.Repeat("z", 40)
	userID, err := store.ProvisionUser(context.Background(), "New user", token, false)
	if err != nil {
		t.Fatal(err)
	}
	again, err := store.ProvisionUser(context.Background(), "Changed name", token, true)
	if err != nil || again != userID {
		t.Fatalf("provision not idempotent: %d %v", again, err)
	}
	user, err := store.User(context.Background(), 0, token)
	if err != nil || user.IsAdmin {
		t.Fatalf("reused token unexpectedly escalated privileges: %+v %v", user, err)
	}
	total, correct, err := (postgres.Store{DB: db}).CountAnswerAttempts(context.Background(), userID)
	if err != nil || total != 0 || correct != 0 {
		t.Fatal("anonymous history counted for new user")
	}
}

func TestTimezoneProgressAndStudyOverlapIntegration(t *testing.T) {
	db := newTestDatabase(t)
	if err := database.SeedDemo(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	a, _ := setupApp(t, db, router.Config{})
	if _, err := db.Exec(`UPDATE users SET timezone='America/New_York' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	var qid, oid int64
	if err := db.QueryRow(`SELECT question_id,id FROM question_options WHERE is_correct ORDER BY id LIMIT 1`).Scan(&qid, &oid); err != nil {
		t.Fatal(err)
	}
	// 01:00 UTC belongs to the preceding date in New York.
	if _, err := db.Exec(`INSERT INTO answer_attempts(user_id,question_id,option_id,is_correct,answered_at) VALUES(1,$1,$2,TRUE,'2026-01-02T01:00:00Z')`, qid, oid); err != nil {
		t.Fatal(err)
	}
	p := decode[model.Progress](t, a.request("GET", "/api/progress?from=2026-01-01&to=2026-01-02", "", 200))
	if len(p.Days) != 2 || p.Days[0].Attempts != 1 || p.Days[1].Attempts != 0 || p.Timezone != "America/New_York" {
		t.Fatalf("wrong local dates: %+v", p.Days)
	}
	first := decode[model.StudySession](t, a.request("POST", "/api/study-sessions", `{"kind":"practice"}`, 201))
	second := decode[model.StudySession](t, a.request("POST", "/api/study-sessions", `{"kind":"theory"}`, 201))
	if _, err := db.Exec(`UPDATE study_sessions SET started_at=NOW()-INTERVAL '5 minutes',last_reported_at=NOW()-INTERVAL '5 minutes'`); err != nil {
		t.Fatal(err)
	}
	a.request("PATCH", fmt.Sprintf("/api/study-sessions/%d", first.ID), `{"sequence":1,"active_seconds":60}`, 200)
	a.request("PATCH", fmt.Sprintf("/api/study-sessions/%d", second.ID), `{"sequence":1,"active_seconds":60}`, 409)
	// An invalid token must never fall back to the configured development user.
	engine := gin.New()
	router.RoutesWithConfig(engine, db, router.Config{DevelopmentUserID: 1})
	dev := apiClient{t, engine, ""}
	dev.request("GET", "/api/me", "", 200)
	dev.authorization = "Bearer invalid"
	dev.request("GET", "/api/me", "", 401)
}

func TestCorsAndAuthenticationIntegration(t *testing.T) {
	db := newTestDatabase(t)
	a, _ := setupApp(t, db, router.Config{AllowedOrigins: []string{"http://localhost:5173"}})
	for _, tc := range []struct {
		origin string
		code   int
	}{{"http://localhost:5173", 204}, {"https://untrusted.example", 403}} {
		req := httptest.NewRequest("OPTIONS", "/api/goal", nil)
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("Access-Control-Request-Method", "PUT")
		rec := httptest.NewRecorder()
		a.handler.ServeHTTP(rec, req)
		assertStatus(t, rec, tc.code)
		if tc.code == 204 && rec.Header().Get("Access-Control-Allow-Origin") != tc.origin {
			t.Fatal("CORS allow missing")
		}
	}
	a.authorization = "Bearer invalid"
	a.request("GET", "/api/me", "", 401)
}
