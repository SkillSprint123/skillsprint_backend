package interview

import (
	"context"
	"errors"
	"skillsprint_back/internal/model"
)

var ErrUnavailable = errors.New("Interview provider unavailable")

type Evaluation struct {
	Feedback string `json:"feedback"`
	Score    *int   `json:"score"`
}
type Provider interface {
	Questions(context.Context, model.GoalInput) ([]string, error)
	Evaluate(context.Context, string, string) (Evaluation, error)
}
type Demo struct{}

func (Demo) Questions(_ context.Context, g model.GoalInput) ([]string, error) {
	if g.Role == "backend" {
		return []string{"Объясни, как работают интерфейсы в Go. Приведи пример.", "Когда нужен индекс в PostgreSQL и как проверить, используется ли он?", "Как сделать обработку повторного HTTP-запроса безопасной?"}, nil
	}
	if g.Role == "fullstack" {
		return []string{"Объясни замыкание на примере из практики.", "Как спроектировать контракт между frontend и backend?", "Как избежать потери данных при параллельных запросах к PostgreSQL?"}, nil
	}
	return []string{"Как ты объяснил бы замыкание начинающему разработчику? Приведи пример из практики.", "Как работает useEffect и зачем ему массив зависимостей?", "Как определить границы модулей frontend и организовать обмен данными?"}, nil
}
func (Demo) Evaluate(_ context.Context, _, _ string) (Evaluation, error) {
	return Evaluation{Feedback: "Демо: ответ сохранён без AI-оценки. При самопроверке проверь определение, пример из практики и ограничения решения.", Score: nil}, nil
}
