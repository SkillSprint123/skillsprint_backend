package database

import (
	"context"
	"database/sql"
	"fmt"
)

// SeedDemo only adds missing sample questions/options. It never clears a table.
func SeedDemo(ctx context.Context, db *sql.DB) error {
	type sample struct {
		topic, text, correct string
		wrong                []string
	}
	samples := []sample{
		{"JavaScript", "Что сохраняет функция, образующая замыкание?", "Доступ к переменным внешней области видимости", []string{"Только свои аргументы", "Копию всех глобальных переменных", "Только возвращаемое значение"}},
		{"JavaScript", "Какие задачи выполняются раньше после завершения синхронного кода?", "Микрозадачи Promise", []string{"Колбэки setTimeout", "Все задачи одновременно", "Только обработчики кликов"}},
		{"JavaScript", "Что делает Array.prototype.map?", "Возвращает новый массив результатов вызова функции", []string{"Всегда изменяет исходный массив", "Удаляет дубликаты", "Сортирует исходный массив"}},
		{"React", "Когда React вызывает очистку useEffect?", "Перед повторным эффектом при изменении зависимостей и при размонтировании", []string{"Только при загрузке страницы", "Перед каждым вызовом компонента", "Только вручную"}},
		{"React", "Для чего нужен key в списке элементов?", "Для сопоставления элементов между рендерами", []string{"Для передачи пароля компоненту", "Для отключения рендеринга", "Для применения CSS"}},
		{"React", "Что следует делать при обновлении объекта состояния?", "Создавать новое значение, сохраняя неизменённые поля", []string{"Мутировать объект без setState", "Всегда перезагружать страницу", "Менять только DOM"}},
		{"TypeScript", "Что делает проверка typeof в условии?", "Позволяет сузить тип значения в соответствующей ветке", []string{"Меняет тип значения во время выполнения", "Удаляет проверки компилятора", "Всегда возвращает boolean"}},
		{"Go", "Как тип реализует интерфейс в Go?", "Предоставляет все методы интерфейса", []string{"Обязательно объявляет implements", "Наследуется от интерфейса", "Регистрируется в runtime"}},
		{"Go", "Для чего используется context.Context?", "Для передачи отмены, дедлайна и значений запроса", []string{"Для хранения соединений навсегда", "Для замены всех аргументов", "Для автоматической обработки ошибок"}},
		{"Go", "Что означает defer в Go?", "Откладывает вызов до выхода из текущей функции", []string{"Запускает вызов в новой goroutine", "Игнорирует ошибку вызова", "Откладывает вызов до завершения программы"}},
		{"SQL", "Для чего нужен индекс базы данных?", "Для ускорения подходящих запросов ценой места и затрат на запись", []string{"Для ускорения любого запроса без затрат", "Для автоматического удаления строк", "Для замены всех ограничений"}},
		{"SQL", "Какое свойство обеспечивает транзакция?", "Атомарность группы изменений", []string{"Отсутствие любых блокировок", "Автоматическое исправление SQL", "Бесконечное число соединений"}},
		{"HTTP", "Что означает идемпотентность операции?", "Повтор операции имеет тот же ожидаемый эффект на состояние, что и один вызов", []string{"Ответ всегда приходит мгновенно", "Все запросы возвращают 200", "Запрос нельзя повторять"}},
		{"Архитектура", "Как frontend и backend согласовывают обмен данными?", "Через явно описанный API-контракт", []string{"Через одинаковый UI-фреймворк", "Через общий DOM", "Через импорт Go-файлов в браузер"}},
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(736534121)`); err != nil {
		return err
	}
	for _, q := range samples {
		var id int64
		err = tx.QueryRowContext(ctx, `SELECT id FROM questions WHERE topic=$1 AND text=$2 ORDER BY id LIMIT 1`, q.topic, q.text).Scan(&id)
		if err == sql.ErrNoRows {
			err = tx.QueryRowContext(ctx, `INSERT INTO questions(text,topic,difficulty) VALUES($1,$2,'1') RETURNING id`, q.text, q.topic).Scan(&id)
		}
		if err != nil {
			return fmt.Errorf("seed question: %w", err)
		}
		options := []string{q.wrong[0], q.correct, q.wrong[1], q.wrong[2]}
		for i, text := range options {
			if _, err = tx.ExecContext(ctx, `INSERT INTO question_options(question_id,text,is_correct,position) VALUES($1,$2,$3,$4) ON CONFLICT(question_id,position) DO NOTHING`, id, text, i == 1, i+1); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
