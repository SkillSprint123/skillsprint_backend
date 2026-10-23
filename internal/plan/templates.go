package plan

func Templates(role string) []TaskTemplate {
	frontend := []TaskTemplate{
		{"JavaScript", "Повторить замыкания", "theory", 15}, {"JavaScript", "Разобраться с Event Loop", "practice", 20},
		{"React", "Повторить useEffect", "theory", 15}, {"React", "Ответить на вопросы по React", "practice", 10},
		{"TypeScript", "Повторить сужение типов и generics", "theory", 20}, {"TypeScript", "Разобрать типизацию HTTP-ответов", "practice", 20},
		{"Архитектура", "Изучить границы модулей и обмен данными", "theory", 20}, {"Архитектура", "Спроектировать API небольшого приложения", "practice", 25},
	}
	backend := []TaskTemplate{
		{"Go", "Повторить интерфейсы и обработку ошибок", "theory", 15}, {"Go", "Разобрать goroutine и context", "practice", 20},
		{"SQL", "Повторить JOIN и индексы", "theory", 20}, {"SQL", "Написать запрос агрегации статистики", "practice", 20},
		{"HTTP", "Повторить методы HTTP и коды ответа", "theory", 15}, {"HTTP", "Спроектировать обработку повторных запросов", "practice", 20},
		{"Архитектура", "Изучить границы модулей и обмен данными", "theory", 20}, {"Архитектура", "Спроектировать API небольшого приложения", "practice", 25},
	}
	if role == "backend" {
		return backend
	}
	if role == "fullstack" {
		return append(frontend, backend[:6]...)
	}
	return frontend
}
