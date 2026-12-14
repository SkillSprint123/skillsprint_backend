package tests

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"skillsprint_back/internal/dto"
	"skillsprint_back/internal/model"
	"skillsprint_back/internal/router"
)

type stubPracticeGenerator struct {
	stubInterviewProvider
	topic, difficulty string
	count             int
	questions         []model.GeneratedPracticeQuestion
}

func (p *stubPracticeGenerator) GeneratePractice(_ context.Context, topic, difficulty string, count int) ([]model.GeneratedPracticeQuestion, error) {
	p.topic, p.difficulty, p.count = topic, difficulty, count
	return p.questions, nil
}

func TestGeneratedPracticeIntegration(t *testing.T) {
	db := newTestDatabase(t)
	correct, incorrect := true, false
	options := []model.GeneratedPracticeOption{
		{Text: "Первый ответ", Correct: &correct, Explanation: "Первый верный довод."},
		{Text: "Второй ответ", Correct: &incorrect, Explanation: "У значения нет этого метода."},
		{Text: "Третий ответ", Correct: &correct, Explanation: "Второй верный довод."},
		{Text: "Четвёртый ответ", Correct: &incorrect, Explanation: "У типа другое поведение."},
	}
	generator := &stubPracticeGenerator{}
	a, b := setupApp(t, db, router.Config{GigaChat: generator})
	const sessions = "/api/practice-sessions"
	const settings = `{"mode":"generated","topic":"Интерфейсы Go","difficulty":"middle","count":2}`
	a.request("POST", sessions, `{"mode":"generated","topic":"Go","difficulty":"other","count":2}`, 400)
	a.request("POST", sessions, settings, 503)
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM practice_sessions").Scan(&count); err != nil || count != 0 {
		t.Fatalf("invalid output created a session: %d, %v", count, err)
	}
	generator.questions = []model.GeneratedPracticeQuestion{
		{Text: "Как устроен набор методов?", Explanation: "Сравни методы значения и указателя.",
			ReviewTopic: "Интерфейсы в Go", SourceIDs: []string{"go-interfaces", "https://example.org/fake"}, Options: options},
		{Text: "Как тип удовлетворяет интерфейсу?", Explanation: "У типа должны быть нужные методы.", Options: options},
	}
	start := a.request("POST", sessions, settings, 201)
	session := decode[model.PracticeSession](t, start)
	if generator.topic != "Интерфейсы Go" || generator.difficulty != "middle" || generator.count != 2 ||
		session.TotalQuestions != 2 || !session.Questions[0].Multiple || session.Questions[0].Difficulty != "middle" {
		t.Fatalf("unexpected generated session: %+v", session)
	}
	if strings.Contains(start.Body.String(), "Первый верный довод") || strings.Contains(start.Body.String(), "practice_explanation") ||
		strings.Contains(start.Body.String(), "go.dev/doc/effective_go") {
		t.Fatal("an answer explanation was returned before checking")
	}

	path := fmt.Sprintf("%s/%d", sessions, session.ID)
	q1, q2 := session.Questions[0], session.Questions[1]
	save1 := fmt.Sprintf("%s/plan-topics/%d", path, q1.ID)
	save2 := fmt.Sprintf("%s/plan-topics/%d", path, q2.ID)
	a.request("PUT", save1, "", 404)
	publicQuestion := fmt.Sprintf("/api/questions/%d", q1.ID)
	a.request("GET", publicQuestion, "", 404)
	b.request("GET", publicQuestion+"/options", "", 404)
	a.request("POST", publicQuestion+"/check", fmt.Sprintf(`{"option_id":%d,"session_id":%d}`, q1.Options[0].ID, session.ID), 404)
	a.request("POST", sessions, `{"topic":"Интерфейсы Go","count":1}`, 404)
	b.request("GET", path, "", 404)

	selection := func(q model.PracticeQuestion, first, second int64) string {
		return fmt.Sprintf(`{"question_id":%d,"option_ids":[%d,%d]}`, q.ID, first, second)
	}
	a.request("POST", path+"/answers", selection(q2, q2.Options[0].ID, q2.Options[2].ID), 409)
	b.request("POST", path+"/answers", selection(q1, q1.Options[0].ID, q1.Options[1].ID), 404)
	a.request("POST", path+"/answers", selection(q1, q1.Options[0].ID, q1.Options[0].ID), 400)
	a.request("POST", path+"/answers", selection(q1, q1.Options[0].ID, q2.Options[1].ID), 400)

	first := decode[model.PracticeReview](t, a.request("POST", path+"/answers", selection(q1, q1.Options[0].ID, q1.Options[1].ID), 200))
	if first.IsCorrect || len(first.Options) != 4 ||
		!first.Options[1].Selected || first.Options[1].IsCorrect ||
		first.Options[2].Selected || !first.Options[2].IsCorrect || first.Options[2].Explanation != options[2].Explanation ||
		first.Topic != "Интерфейсы в Go" || first.PlanTaskID != nil || len(first.Sources) != 1 ||
		first.Sources[0].URL != "https://go.dev/doc/effective_go#interfaces" {
		t.Fatalf("review must identify missed and extra choices: %+v", first)
	}
	retry := decode[model.PracticeReview](t, a.request("POST", path+"/answers", selection(q1, q1.Options[1].ID, q1.Options[0].ID), 200))
	if !reflect.DeepEqual(first, retry) {
		t.Fatalf("same selection in reverse order changed the review: %+v", retry)
	}
	b.request("PUT", save1, "", 404)
	saved := decode[dto.SavedReviewTopic](t, a.request("PUT", save1, "", 200))
	if saved.PlanTaskID == 0 || decode[dto.SavedReviewTopic](t, a.request("PUT", save1, "", 200)) != saved {
		t.Fatal("saving the same topic twice must return the same task")
	}
	plan := decode[model.Plan](t, a.request("GET", "/api/plan", "", 200))
	if plan.Goal != nil || len(plan.Tasks) != 1 || plan.Tasks[0].Topic != first.Topic ||
		plan.Tasks[0].ID != saved.PlanTaskID || !plan.Tasks[0].FromReview {
		t.Fatalf("the topic must be available even without a goal: %+v", plan)
	}
	updated := decode[model.PlanTask](t, a.request("PATCH", fmt.Sprintf("/api/plan/tasks/%d", saved.PlanTaskID),
		`{"completed":true}`, 200))
	if !updated.Completed || !updated.FromReview {
		t.Fatalf("completing a saved task must preserve its origin: %+v", updated)
	}
	first.PlanTaskID = &saved.PlanTaskID
	a.request("POST", path+"/answers", selection(q1, q1.Options[0].ID, q1.Options[2].ID), 409)
	check2 := decode[model.PracticeReview](t, a.request("POST", path+"/answers", selection(q2, q2.Options[0].ID, q2.Options[2].ID), 200))
	if !check2.IsCorrect || len(check2.Sources) != 0 {
		t.Fatal("an exact answer should be correct")
	}
	a.request("PUT", save2, "", 404)
	session = decode[model.PracticeSession](t, a.request("GET", path, "", 200))
	if session.Status != "completed" || session.AnsweredQuestions != 2 || session.CorrectAnswers != 1 ||
		!reflect.DeepEqual(session.Questions[0].Review, &first) {
		t.Fatalf("stored session differs from the submitted answers: %+v", session)
	}
	progress := decode[model.Progress](t, a.request("GET", "/api/progress", "", 200))
	if progress.Summary.TotalAttempts != 2 || progress.Summary.AccuracyPercent != 50 {
		t.Fatalf("expected one attempt per question, got %+v", progress.Summary)
	}

	a.request("PUT", "/api/goal", goalBody("backend"), 200)
	interview := decode[model.InterviewSession](t, a.request("POST", "/api/interview-sessions", `{"mode":"demo","count":1}`, 201))
	ipath := fmt.Sprintf("/api/interview-sessions/%d", interview.ID)
	questionID := interview.Questions[0].ID
	a.request("POST", ipath+"/answers", fmt.Sprintf(`{"question_id":%d,"answer":"Мой ответ"}`, questionID), 200)
	shared := decode[dto.SavedReviewTopic](t, a.request("PUT", fmt.Sprintf("%s/plan-topics/%d", ipath, questionID), "", 200))
	if shared != saved {
		t.Fatalf("the interview should reuse the practice task: got %+v, want %+v", shared, saved)
	}
}
