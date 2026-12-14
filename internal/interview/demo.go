package interview

import (
	"context"

	"skillsprint_back/internal/model"
)

type Demo struct{}

func (Demo) Questions(_ context.Context, input QuestionRequest) ([]string, error) {
	var questions []string
	switch input.Goal.Role {
	case "backend":
		questions = []string{
			"Объясни, как работают интерфейсы в Go. Приведи пример.",
			"Когда нужен индекс в PostgreSQL и как проверить, используется ли он?",
			"Как сделать обработку повторного HTTP-запроса безопасной?",
			"Как передать отмену HTTP-запроса до операции с базой данных в Go?",
			"Зачем ограничивать размер пула соединений с PostgreSQL и как подобрать лимит?",
		}
	case "fullstack":
		questions = []string{
			"Объясни замыкание на примере из практики.",
			"Как спроектировать контракт между frontend и backend?",
			"Как избежать потери данных при параллельных запросах к PostgreSQL?",
			"Как обработать таймаут отправки формы, если сервер мог уже сохранить данные?",
			"Как найти причину медленной загрузки списка, если задержка может возникать и в браузере, и на сервере?",
		}
	default:
		questions = []string{
			"Как ты объяснил бы замыкание начинающему разработчику? Приведи пример из практики.",
			"Как работает useEffect и зачем ему массив зависимостей?",
			"Как определить границы модулей frontend и организовать обмен данными?",
			"Как отменить устаревшие HTTP-запросы при вводе текста в поле поиска?",
			"Как сделать модальное окно доступным при навигации с клавиатуры?",
		}
	}
	return questions[:input.Count], nil
}

func (Demo) Evaluate(_ context.Context, question, _ string) (Evaluation, error) {
	result := Evaluation{
		Feedback: "Демо: ответ сохранён без AI-оценки. При самопроверке проверь определение, пример из практики и ограничения решения.",
	}
	if docs := findDocumentation(question); len(docs) > 0 {
		doc := docs[0]
		result.Review = &model.InterviewReview{
			Verdict: "ungraded", Topic: doc.Topic, Explanation: doc.Note,
			Sources: []model.DocumentationSource{doc.source},
		}
	}
	return result, nil
}
