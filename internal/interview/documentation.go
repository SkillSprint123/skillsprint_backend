package interview

import (
	"slices"
	"strings"
	"unicode"

	"skillsprint_back/internal/model"
)

type documentation struct {
	ID    string `json:"id"`
	Topic string `json:"topic"`
	Note  string `json:"note"`

	source   model.DocumentationSource
	keywords []string
}

func document(id, topic, title, publisher, url, note string, keywords ...string) documentation {
	return documentation{
		ID: id, Topic: topic, Note: note, keywords: keywords,
		source: model.DocumentationSource{Title: title, Publisher: publisher, URL: url},
	}
}

// The notes are short paraphrases of the linked sections. The model receives
// notes and IDs, while only the server resolves those IDs to URLs.
var documentationCatalog = []documentation{
	document("js-closures", "Замыкания в JavaScript", "Замыкания", "MDN",
		"https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Closures",
		"Функция сохраняет доступ к переменным лексического окружения, в котором была создана. Экземпляры функций из разных вызовов фабрики могут иметь независимое состояние.",
		"замыкан", "closure"),
	document("js-event-loop", "Цикл событий JavaScript", "Модель выполнения JavaScript", "MDN",
		"https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Execution_model",
		"Задание выполняется до конца. В браузере накопившиеся микрозадачи обрабатываются после текущей задачи до выбора следующей задачи.",
		"event loop", "цикл событи", "микрозадач", "microtask", "settimeout", "macrotask", "макрозадач"),
	document("js-promise", "Промисы в JavaScript", "Promise", "MDN",
		"https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Promise",
		"Промис представляет результат асинхронной операции. then возвращает новый промис, который зависит от результата обработчика.",
		"promise", "промис", "async await"),
	document("js-this", "Контекст this в JavaScript", "this", "MDN",
		"https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/this",
		"Значение this обычной функции определяется способом её вызова. Стрелочная функция использует this из окружающей области.",
		"this ", "стрелочн"),
	document("js-modules", "Модули JavaScript", "Модули JavaScript", "MDN",
		"https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Modules",
		"Экспорты задают публичные имена модуля; импорты делают их доступными потребителю и показывают его зависимости.",
		"границ модул", "границы модул", "обмен данными", "import export", "es modules", "инкапсуляц"),
	document("css-flexbox", "CSS Flexbox", "Основы Flexbox", "MDN",
		"https://developer.mozilla.org/en-US/docs/Web/CSS/Guides/Flexible_box_layout/Basic_concepts",
		"Flexbox распределяет элементы в одном измерении. flex-direction задаёт главную ось, justify-content управляет размещением вдоль неё, а align-items — вдоль поперечной.",
		"flexbox", "flex direction", "justify content", "align items"),
	document("css-grid", "CSS Grid", "Основы CSS Grid", "MDN",
		"https://developer.mozilla.org/en-US/docs/Web/CSS/Guides/Grid_layout/Basic_concepts",
		"Grid размещает элементы по строкам и столбцам. grid-template-columns определяет явные столбцы, а автоматическое размещение может создавать неявные дорожки.",
		"css grid", "grid template", "fr единиц"),
	document("react-effect", "Эффекты React", "useEffect и зависимости", "React",
		"https://react.dev/reference/react/useEffect",
		"Эффект синхронизирует компонент с внешней системой. Все реактивные значения из эффекта входят в зависимости. React вызывает очистку перед повторным запуском эффекта с новыми зависимостями и при размонтировании.",
		"useeffect", "эффект react", "массив зависимост"),
	document("react-state", "Состояние в React", "Состояние как снимок", "React",
		"https://react.dev/learn/state-as-a-snapshot",
		"У каждого рендера свой снимок состояния. Вызов функции обновления запрашивает следующий рендер, а текущее значение в уже выполняющемся обработчике остаётся прежним.",
		"usestate", "setstate", "состояние в react", "состояни react"),
	document("vue-reactivity", "Реактивность во Vue", "Основы реактивности", "Vue.js",
		"https://vuejs.org/guide/essentials/reactivity-fundamentals.html",
		"ref хранит реактивное значение в .value, а Vue отслеживает чтение и запись. reactive создаёт прокси для объекта; при деструктуризации его примитивного поля реактивная связь теряется.",
		"реактивность vue", "реактивность во vue", "vue reactivity", "reactive во vue"),
	document("ts-narrowing", "Сужение типов в TypeScript", "Сужение типов", "TypeScript",
		"https://www.typescriptlang.org/docs/handbook/2/narrowing.html",
		"TypeScript уточняет тип переменной в ветках по проверкам typeof, in, дискриминантам и другим условиям. Сужение зависит от потока управления.",
		"сужени", "narrowing", "type guard", "дискримин"),
	document("ts-generics", "Обобщения в TypeScript", "Generics", "TypeScript",
		"https://www.typescriptlang.org/docs/handbook/2/generics.html",
		"Параметр типа позволяет сохранить связь между входным и выходным типами. Ограничение extends задаёт доступные операции над параметром.",
		"generics", "generic", "дженерик", "обобщен"),
	document("abort-controller", "Отмена запросов в браузере", "AbortController", "MDN",
		"https://developer.mozilla.org/en-US/docs/Web/API/AbortController",
		"Передай signal контроллера в fetch и вызови abort, чтобы отменить запрос, когда его результат больше не нужен.",
		"abortcontroller", "abortsignal", "устаревшие http", "отменить запрос", "отмена fetch"),
	document("aria-dialog", "Доступность модальных окон", "Паттерн модального диалога", "W3C",
		"https://www.w3.org/WAI/ARIA/apg/patterns/dialog-modal/",
		"При открытии фокус переносится внутрь модального диалога. Tab остаётся внутри, Escape закрывает окно, после закрытия фокус обычно возвращается к элементу, открывшему его.",
		"модальн", "dialog", "ловушк фокус", "focus trap"),
	document("go-interfaces", "Интерфейсы в Go", "Interfaces", "Go",
		"https://go.dev/doc/effective_go#interfaces",
		"Тип удовлетворяет интерфейсу благодаря набору методов. У значения и указателя могут быть разные наборы методов.",
		"интерфейс", "interface", "method set"),
	document("go-errors", "Обработка ошибок в Go", "Working with Errors in Go", "Go",
		"https://go.dev/blog/go1.13-errors",
		"Оборачивание через %w сохраняет исходную ошибку в цепочке. errors.Is проверяет совпадение, а errors.As извлекает ошибку конкретного типа.",
		"errors is", "errors as", "оборачиван", "обработку ошибок"),
	document("go-context", "Отмена и дедлайны в Go", "Пакет context", "Go",
		"https://pkg.go.dev/context",
		"Контекст передаёт отмену и сроки между связанными операциями. Дочерний контекст отменяется вместе с родительским, а операции должны наблюдать сигнал отмены.",
		"context", "дедлайн", "отмену http", "cancel"),
	document("go-concurrency", "Конкурентность в Go", "Concurrency", "Go",
		"https://go.dev/doc/effective_go#concurrency",
		"Горутины запускаются независимо, каналы передают значения и координируют их работу. Не буферизованный канал синхронизирует отправителя и получателя.",
		"goroutine", "горути", "канал", "worker pool"),
	document("go-db-pool", "Пул подключений к базе из Go", "Управление подключениями", "Go",
		"https://go.dev/doc/database/manage-connections",
		"sql.DB управляет пулом. SetMaxOpenConns ограничивает одновременные соединения, а операции ждут, если все они заняты.",
		"пул соединен", "пул подключен", "connection pool", "maxopenconns"),
	document("postgres-explain", "Индексы и планы запросов PostgreSQL", "Использование EXPLAIN", "PostgreSQL",
		"https://www.postgresql.org/docs/current/using-explain.html",
		"EXPLAIN показывает выбранный план. EXPLAIN ANALYZE исполняет запрос и сравнивает оценки планировщика с фактическими строками и временем.",
		"индекс", "explain", "query plan", "план запрос"),
	document("postgres-transactions", "Изоляция транзакций PostgreSQL", "Изоляция транзакций", "PostgreSQL",
		"https://www.postgresql.org/docs/current/transaction-iso.html",
		"Уровень изоляции определяет, какие изменения других транзакций видит запрос. Serializable может завершить одну из конкурирующих транзакций ошибкой сериализации и потребовать повтора всей транзакции.",
		"транзакц", "изоляц", "параллельных запросах к postgresql", "lost update"),
	document("sql-joins", "Соединения таблиц в SQL", "Соединённые таблицы", "PostgreSQL",
		"https://www.postgresql.org/docs/current/queries-table-expressions.html#QUERIES-JOIN",
		"INNER JOIN оставляет пары, удовлетворяющие условию соединения. LEFT JOIN также сохраняет строки левой таблицы без пары и заполняет поля правой стороны значениями NULL.",
		"left join", "inner join", "outer join", "соединени таблиц"),
	document("http-idempotency", "Идемпотентность HTTP-запросов", "Идемпотентность методов HTTP", "MDN",
		"https://developer.mozilla.org/en-US/docs/Glossary/Idempotent",
		"Повтор идентичного идемпотентного запроса имеет тот же предполагаемый эффект на сервере. Ответы при повторе могут отличаться.",
		"идемпотент", "повторного http", "повторных запрос", "повторной отправк", "сервер мог уже сохран"),
	document("http-overview", "Контракт HTTP API", "Обзор HTTP", "MDN",
		"https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Overview",
		"HTTP-запрос содержит метод, путь, заголовки и при необходимости тело. Код статуса и данные в ответе сообщают клиенту результат.",
		"контракт между", "контракт api", "коды ответа", "коды статуса", "http методы", "методы http"),
}

// Use the question to select evidence. An answer can mention unrelated topics
// and is never allowed to steer the catalog lookup.
func findDocumentation(question string) []documentation {
	normalized := " " + strings.Join(strings.FieldsFunc(strings.ToLower(question), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}), " ") + " "
	type match struct {
		doc   documentation
		score int
	}
	var matches []match
	for _, doc := range documentationCatalog {
		score := 0
		for _, keyword := range doc.keywords {
			if strings.Contains(normalized, " "+keyword) {
				score++
			}
		}
		if score > 0 {
			matches = append(matches, match{doc, score})
		}
	}
	slices.SortStableFunc(matches, func(a, b match) int { return b.score - a.score })
	result := make([]documentation, 0, min(len(matches), 3))
	for _, item := range matches[:min(len(matches), 3)] {
		result = append(result, item.doc)
	}
	return result
}

func selectDocumentation(docs []documentation, ids []string) []documentation {
	selected := make([]documentation, 0, min(len(docs), 3))
	for _, doc := range docs {
		if slices.Contains(ids, doc.ID) {
			selected = append(selected, doc)
			if len(selected) == 3 {
				break
			}
		}
	}
	return selected
}

func documentationSources(docs []documentation) []model.DocumentationSource {
	sources := make([]model.DocumentationSource, 0, len(docs))
	for _, doc := range docs {
		sources = append(sources, doc.source)
	}
	return sources
}

func PracticeDocumentation(question, reviewTopic, practiceTopic string, ids []string) []model.DocumentationSource {
	if ids != nil {
		return documentationSources(selectDocumentation(documentationCatalog, ids))
	}
	// Older practice questions have no stored source selection.
	docs := findDocumentation(question + " " + reviewTopic)
	if len(docs) == 0 && practiceTopic != reviewTopic {
		docs = findDocumentation(practiceTopic)
	}
	return documentationSources(docs)
}
