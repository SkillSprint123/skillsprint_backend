# SkillSprint backend

HTTP API для всех экранов SkillSprint: обзор, цель, учебный план, тренажёр,
AI-интервью и прогресс. Go 1.27, Gin, PostgreSQL 16+, `database/sql` + pgx, без ORM.

## Структура проекта

Карта директорий и пример прохождения запроса — в [docs/architecture.md](docs/architecture.md).
Модели находятся в `internal/model`, тела запросов — в `internal/dto`,
обработчики — в `internal/handler`, SQL — в `internal/repository/postgres/query`.

## Быстрый запуск

Создай пустую базу `skillsprint` через GoLand или PostgreSQL. Затем из корня проекта:

```sh
cp .env.example .env
```

В `.env` укажи своего пользователя и пароль PostgreSQL в `DATABASE_URL`.
Если `.env` уже есть, редактируй его без повторного копирования. После этого:

```sh
go run .
```

Для входа из корня SkillSprint на `http://localhost:8099` укажи
`SKILLSPRINT_API_URL=http://localhost:8080/api/browser` в настройках фронтенда
и зарегистрируйся через форму. Если `.env` уже был создан, добавь `http://localhost:8099`
в `CORS_ALLOWED_ORIGINS`. Для демо-вопросов и доступа к Swagger из
другого терминала создай тестового администратора:

```sh
export SKILLSPRINT_BOOTSTRAP_TOKEN="$(openssl rand -hex 32)"
go run . --seed-demo --create-user 'Александр' --admin
```

Команда с `--seed-demo` создаёт схему, добавляет 14 демонстрационных вопросов с вариантами
и создаёт пользователя. Она завершится после вывода ID пользователя. Повторный
запуск с тем же токеном не создаёт нового пользователя и не меняет его права.
Сам токен не выводится сервером и хранится в БД только как SHA-256.

**Swagger:** [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html).
В `Authorize` выбери `bearerAuth` и вставь значение `SKILLSPRINT_BOOTSTRAP_TOKEN` без слова `Bearer`.
Посмотреть свой локальный токен можно командой `printf '%s\n' "$SKILLSPRINT_BOOTSTRAP_TOKEN"`.
Swagger UI загружает CSS/JS с закреплённой версии CDN; JSON-спецификация встроена в бинарник
и доступна без интернета на `/swagger/openapi.json`. Токен UI не сохраняет между перезагрузками.

Сервер слушает `127.0.0.1:8080`. Проверка БД: `GET /health`.
Миграции автоматически применяются при старте; запросы API не заполняют БД демо-данными.

Приложение автоматически читает `.env` из рабочей директории; файл необязателен,
если настройки переданы через окружение. Переменные окружения имеют приоритет над `.env`.
В GoLand создай конфигурацию **Go Build** для пакета `skillsprint_back` и укажи
корень проекта в **Working directory**. Если хранишь настройки в окружении
запуска, задай их в **Environment variables** локальной конфигурации.
`.env` исключён из Git. В `.env.example` хранятся только образцы настроек.

## Запуск на сервере в Docker

На сервере с Docker и Compose открой корень репозитория и создай файл настроек.

```sh
cp -n .env.docker.example .env.docker
chmod 600 .env.docker
openssl rand -hex 32
```

Вставь сгенерированный пароль в `POSTGRES_PASSWORD` в `.env.docker`. Используй
шестнадцатеричный пароль, как в примере, чтобы он корректно попадал в адрес БД.
Для существующего Docker-тома сохрани пароль, с которым PostgreSQL был инициализирован.

```sh
docker compose --env-file .env.docker up -d --build --wait
curl -fsS http://127.0.0.1:8080/health
```

Передавай `--env-file .env.docker` в каждой команде Compose, включая `ps` и `logs`.
По умолчанию Compose загружает `.env`, поэтому без этого флага может появиться
ошибка `POSTGRES_PASSWORD is missing a value`. Команда
`docker compose --env-file .env.docker config --quiet` проверяет конфигурацию без вывода пароля.

Compose запускает Go API и PostgreSQL 16. API публикуется только на loopback сервера,
а PostgreSQL доступен в сети Compose. Данные находятся в томе `postgres_data` и сохраняются
при пересоздании контейнеров. Go применяет миграции при старте. Если порт 8080 занят,
задай `API_PORT` в `.env.docker` и используй этот порт в проверке и настройках прокси.

При запуске через Compose Go добавляет отсутствующие демовопросы и варианты ответов.
Повторные запуски сохраняют существующие записи и историю ответов.
Чтобы отключить автоматическое заполнение, укажи `SEED_DEMO=false` в `.env.docker`.
Уже добавленные вопросы сохранятся. Чтобы заполнить тренажёр вручную, выполни
`docker compose --env-file .env.docker run --rm api --migrate-only --seed-demo`.
Для диагностики используй `docker compose --env-file .env.docker logs -f api`.

На сервере опубликуй `/api/browser` через HTTPS-прокси до Go с сохранением пути
и заголовка `Host`. Например, для корня на `https://skillsprint.example.com`
укажи этот origin в `CORS_ALLOWED_ORIGINS`, а для API на соседнем поддомене
задай `SKILLSPRINT_API_URL=https://api.example.com/api/browser`. Для
`SameSite=Strict` корень и API должны быть на одном сайте, включая схему.

Настройки [запуска GigaChat в Compose](#запуск-с-gigachat) передаются из локального
`.env.docker`, который исключён из Git.

Dockerfile можно использовать отдельно с уже работающей БД. Передай контейнеру
`DATABASE_URL` с адресом PostgreSQL, доступным из контейнера.

### Подключение стенда к Go на компьютере разработчика

Для временной проверки можно направить HTTPS-туннель к локальному Go на
`127.0.0.1:8080`. Укажи в конфиге BroJS `skillsprint.api=https://<хост-туннеля>/api/browser`
и `skillsprint.server-auth=true`. В `.env.docker` задай точный origin стенда,
например `CORS_ALLOWED_ORIGINS=https://ift-1.brojs.ru`. Если туннель находится
на другом сайте, добавь `BROWSER_SESSION_PARTITIONED=true` и используй браузер
с поддержкой CHIPS, например актуальный Chrome.

Примени настройки командой
`docker compose --env-file .env.docker up -d --build --wait api`.
Успешная регистрация возвращает `201` с JSON и cookie. После обновления страницы
`GET /api/browser/me` должен вернуть `200` с аккаунтом.

## Авторизация и интеграция с frontend

### Прямые запросы из браузера

У Axios `baseURL` равен `SKILLSPRINT_API_URL`, а `withCredentials` установлен в `true`.
Для запросов на изменение данных, включая регистрацию, вход и выход, передавай
`X-SkillSprint-Request: 1`. Go проверяет этот заголовок и `Origin` по списку
`CORS_ALLOWED_ORIGINS`. Для локального HTTP используй `localhost` и для корня,
и для API.

| Путь относительно `baseURL` | Действие |
| --- | --- |
| `GET /health` | Проверяет доступность PostgreSQL без сессии. Возвращает 503, если база недоступна |
| `POST /auth/register` | Принимает `email`, `password`, `display_name` и открывает сессию. Возвращает пользователя с кодом 201 |
| `POST /auth/login` | Принимает `email`, `password`. Возвращает пользователя с кодом 200 |
| `GET /me` | Восстанавливает пользователя при загрузке приложения. Возвращает 401 без действующей сессии |
| `DELETE /auth/session` | Отзывает сессию и очищает cookie. Возвращает 204 и при повторном выходе |
| `GET /overview`, `GET /goal`, `PUT /goal` | Обзор и цель |
| `GET /plan` | Темы, все задания, задания на сегодня и процент выполнения |
| `PATCH /plan/tasks/{id}` | Сохраняет отметку о выполнении задания из обзора. Принимает `completed` со значением `true` или `false` |
| `POST /practice-sessions`, `GET /practice-sessions/{id}`, `POST /questions/{id}/check` | Запуск тренировки, получение состояния и проверка ответа |
| `POST /interview-sessions`, `GET /interview-sessions/latest`, `GET /interview-sessions/{id}`, `POST /interview-sessions/{id}/answers` | Запуск, восстановление и ответы интервью |
| `POST /study-sessions`, `PATCH /study-sessions/{id}`, `GET /progress` | Учёт активного времени и чтение прогресса |

Регистрация, вход и `/me` возвращают объект с `id`, `name`, `headline`, `timezone`
и необязательным `email`. Браузер получает токен через `Set-Cookie`. Сессия действует
7 дней. Cookie имеет `HttpOnly`, `Path=/api/browser`, `SameSite=Strict` по умолчанию
и `Secure` для HTTPS. В режиме `BROWSER_SESSION_PARTITIONED=true` Go устанавливает
отдельную cookie с `SameSite=None; Secure; Partitioned`. Браузер привязывает её
к сайту, с которого пользователь вошёл. При запросе чужого ресурса API возвращает 404.

Почта хранится в нижнем регистре. Пароль хешируется bcrypt и должен содержать
от 8 символов до 72 байт в UTF-8. Миграция `003_account_auth.sql` добавляет почту,
хеш пароля и таблицу сессий.

### Откат на Express-прокси

Корень обращается к Express по `/api/go`. Express хранит идентификатор в своей
cookie и передаёт Go `Authorization: Session <идентификатор>` на маршрутах `/api`.
Для Express на том же сервере используй `GO_API_URL=http://127.0.0.1:8080`, а
в общей сети Compose — `GO_API_URL=http://api:8080`. В `GO_API_URL` укажи схему,
хост и порт без пути.

### Swagger, CLI и привязка почты

`/health` и Swagger доступны без входа. Для защищённых операций в Swagger и
прямых запросах используй `Authorization: Bearer <token>`. Создать аккаунт с
CLI-токеном можно так:

```sh
export SKILLSPRINT_BOOTSTRAP_TOKEN="$(openssl rand -hex 32)"
go run . --create-user 'Второй пользователь'
```

Для записи вопросов нужен пользователь, созданный с `--admin`. Чтобы входить по
почте в аккаунт, созданный через CLI, передай его действующий токен в
`SKILLSPRINT_BOOTSTRAP_TOKEN` и привяжи свободный адрес. Пароль можно ввести
скрыто в терминале:

```sh
printf 'Пароль для входа: '
read -rs SKILLSPRINT_ACCOUNT_PASSWORD
printf '\n'
export SKILLSPRINT_ACCOUNT_PASSWORD
go run . --bind-email 'user@example.com'
unset SKILLSPRINT_ACCOUNT_PASSWORD
```

В Docker вместо `go run . …` выполни:

```sh
docker compose --env-file .env.docker run --rm \
  -e SKILLSPRINT_BOOTSTRAP_TOKEN -e SKILLSPRINT_ACCOUNT_PASSWORD \
  api --bind-email 'user@example.com'
```

Команда добавляет почту и пароль к тому же ID пользователя. Вход по почте
открывает его сохранённые цели, интервью и прогресс. CLI-токен продолжает
действовать. Отозвать его можно удалением соответствующей строки `api_tokens`.

Для локальной разработки можно явно задать `DEV_USER_ID=<существующий ID>`.
Тогда запросы без токена работают от этого пользователя. Переданный неверный токен
всё равно даёт 401. Режим не включается по умолчанию; не используй его на публичном сервере.

## Запросы

Полные тела запросов, ответы, ограничения и коды ошибок находятся в Swagger.
Все имена полей JSON — `snake_case`. Максимальный размер тела — 1 МиБ.

| Метод и путь | Назначение |
| --- | --- |
| `POST /api/auth/register` | Зарегистрироваться и открыть сессию |
| `POST /api/auth/login` | Открыть сессию по почте и паролю |
| `DELETE /api/auth/session` | Отозвать сессию, переданную в заголовке `Authorization` |
| `GET /api/me` | Профиль текущего пользователя |
| `GET /api/goal` | Сохранённая цель; 404, если ещё не задана |
| `PUT /api/goal` | Создать или полностью заменить цель |
| `GET /api/plan` | Темы, все задания, задания на сегодня и процент выполнения |
| `PATCH /api/plan/tasks/{id}` | Установить `completed` |
| `GET /api/questions?topic=JavaScript` | Вопросы с необязательным фильтром темы |
| `GET /api/questions/{id}` | Один вопрос |
| `POST /api/questions` | Создать вопрос; администратор |
| `PUT /api/questions/{id}` | Изменить вопрос; администратор |
| `DELETE /api/questions/{id}` | Удалить неиспользованный вопрос; администратор |
| `GET /api/questions/{id}/options` | Варианты без раскрытия правильного |
| `POST /api/questions/{id}/check` | Проверить ответ и сохранить попытку |
| `GET /api/questions/answer-stats` | Два счётчика попыток текущего пользователя |
| `POST /api/practice-sessions` | Начать тренировку |
| `GET /api/practice-sessions/{id}` | Восстановить тренировку и её результат |
| `POST /api/practice-sessions/{id}/answers` | Проверить набор вариантов AI-вопроса |
| `PUT /api/practice-sessions/{id}/plan-topics/{question_id}` | Сохранить тему из неверного ответа на повторение |
| `POST /api/interview-sessions` | Начать интервью по сохранённой цели |
| `GET /api/interview-sessions/latest` | Последнее начатое интервью текущего пользователя; 404, если интервью ещё не было |
| `GET /api/interview-sessions/{id}` | Получить интервью и оценки |
| `POST /api/interview-sessions/{id}/answers` | Ответить на текущий вопрос интервью |
| `POST /api/study-sessions` | Начать учёт активного времени |
| `PATCH /api/study-sessions/{id}` | Передать активные секунды / завершить таймер |
| `GET /api/progress?from=YYYY-MM-DD&to=YYYY-MM-DD` | Сводка, активность, темы, последний результат |
| `GET /api/overview` | Профиль + план + прогресс одним запросом; также принимает `from`/`to` |

Варианты новых вопросов пока подготавливаются SQL-скриптами в GoLand, как и раньше.
Удаление вопроса с историей или связью с тренировкой возвращает 409 и сохраняет историю.
Существующие маршруты вопросов сохранены, но теперь требуют авторизацию.

## Цель и план

Пример `PUT /api/goal` (подставь будущую дату):

```json
{
  "role": "frontend",
  "current_level": "junior",
  "target_level": "middle",
  "interview_date": "2027-01-15",
  "daily_minutes": 45
}
```

Роли: `frontend`, `backend`, `fullstack`; уровни: `junior`, `middle`, `senior`.
Целевой уровень не ниже текущего. Дата не раньше сегодняшней в часовом поясе пользователя.
Время в день — 5–480 минут.

План создаётся из небольших локальных шаблонов по роли: frontend — JS/React/TS/архитектура,
backend — Go/SQL/HTTP/архитектура, fullstack — объединение. Это базовый маршрут, а не
AI-сгенерированная программа. Уровень и дата сохраняются и передаются в AI-интервью;
они не обещают автоматического освоения материала к сроку.

Первоначальное расписание распределяет задания по дневному бюджету. Одно задание
неделимо: если его оценка больше бюджета, оно занимает отдельный день.
Изменение срока, уровней или бюджета сохраняет существующие задания, даты и отметки.
Смена роли заменяет задания и обнуляет отметки плана, сохраняя историю ответов и тренировок.
`today` содержит сегодняшние задания и незавершённые просроченные. Без цели план пустой.

## Тренировка

1. `POST /api/practice-sessions` с `{"topic":"JavaScript","count":3}`.
2. Показать вопрос с `position == current_position` и его `options`.
3. `POST /api/questions/{question_id}/check` с `{"option_id":123,"session_id":1}`.
4. Прочитать состояние тренировки. После последнего ответа она завершается автоматически.

При запросах с браузерной cookie для этих маршрутов используется префикс `/api/browser`.

Выбираются вопросы с наименьшим числом предыдущих попыток пользователя; при равенстве —
по ID. Если найдено меньше запрошенного количества, возвращается доступное.
Если ни одного — 404. Можно фильтровать по `difficulty`. Максимум 20 вопросов.

Вопросы отвечаются по порядку. Повтор того же ответа в той же тренировке возвращает
прежний результат, не увеличивая статистику; другой вариант после ответа — 409.
`current_position: 0` означает завершение. Ответ без `session_id` остаётся отдельной
попыткой: каждый такой вызов увеличивает счётчик.

## AI-интервью

### Запуск с GigaChat

#### GigaChat 4 через Cloud.ru

Создай API-ключ в **Cloud.ru → AI Factory → Foundation Models → API-ключи** и
сохрани значение **Key Secret**. Добавь эти настройки в `.env.docker` для Compose
или в `.env` для GoLand. В GoLand их также можно указать в **Environment variables**
локальной конфигурации запуска. [Создание API-ключа Cloud.ru](https://cloud.ru/docs/foundation-models/ug/topics/guides__api-keys-create)

```dotenv
INTERVIEW_MODE=gigachat
CLOUDRU_API_KEY=YOUR_KEY_SECRET
```

При наличии `CLOUDRU_API_KEY` сервер использует `GigaChat/GigaChat-4-708B-A41`
через Foundation Models. Для этого подключения достаточно ключа Cloud.ru.
[Каталог моделей](https://cloud.ru/products/evolution-ai-factory/catalog-foundation-models)

Перезапусти сервер в GoLand или выполни в Docker Compose:

```sh
docker compose --env-file .env.docker up -d --build --wait
```

#### Прямое подключение к API GigaChat

Чтобы использовать прямое подключение, оставь `CLOUDRU_API_KEY` пустым и задай
`INTERVIEW_MODE=gigachat` и `GIGACHAT_CREDENTIALS` в локальном окружении сервера.

В `GIGACHAT_CREDENTIALS` укажи готовый ключ авторизации Base64 из кабинета
GigaChat. Go сам добавляет префикс `Basic` и получает OAuth-токен. Токен
кешируется и обновляется до истечения, а при ответе 401 запрашивается заново
один раз. При пустом ключе сервер с `INTERVIEW_MODE=gigachat` сообщает об
ошибке при запуске. По умолчанию используются `GIGACHAT_SCOPE=GIGACHAT_API_PERS`
и `GIGACHAT_MODEL=GigaChat-2`. Если в локальных настройках остался
`GIGACHAT_MODEL=GigaChat` и сервис отвечает 404, укажи `GigaChat-2`.
Для других настроек укажи scope и идентификатор доступной модели.
[Авторизация GigaChat](https://developers.sber.ru/docs/ru/gigachat/api/reference/rest/gigachat-api) · [Выбор модели](https://developers.sber.ru/docs/ru/gigachat/guides/selecting-a-model)

Для OAuth и запросов к модели нужен корневой сертификат НУЦ Минцифры.
Если его нет в системном хранилище, скачай официальный PEM и укажи путь
в `GIGACHAT_CA_FILE`. В GoLand используй абсолютный путь. Для Docker сохрани
PEM в `certs/russian-trusted-root-ca.pem` и создай рядом с `compose.yaml`
локальный `compose.override.yaml`. [Сертификаты GigaChat](https://developers.sber.ru/docs/ru/gigachat/certificates)

```yaml
services:
  api:
    environment:
      GIGACHAT_CA_FILE: /run/gigachat/root-ca.pem
    volumes:
      - type: bind
        source: ./certs/russian-trusted-root-ca.pem
        target: /run/gigachat/root-ca.pem
        read_only: true
        bind:
          create_host_path: false
```

Docker Compose автоматически подключает файл при обычном запуске.

```sh
docker compose --env-file .env.docker up -d --build --wait
```

### HTTP-контракт

`POST /api/interview-sessions` с `{}` запускает интервью на три вопроса по
сохранённой цели. Поле `count` принимает целое число от 1 до 5, например
`{"count":5}`. Недопустимое значение возвращает 400. По умолчанию используется
режим `INTERVIEW_MODE` сервера (`demo`, если не задан). Можно явно указать
`mode` со значением `demo` или `gigachat`. Если цель ещё не сохранена, сначала
вызови `PUT /api/goal`.

В режиме `gigachat` сервер передаёт модели цель, количество вопросов, темы и
названия выполненных заданий пользователя по текущей роли. Если таких заданий
нет, модель подбирает вопросы по роли и уровням из цели подготовки.

Успешный запуск возвращает 201 и выбранное количество вопросов. Если провайдер
вернул другое количество, сервер отвечает 503 без создания сессии.
`GET /api/interview-sessions/latest`
восстанавливает последнюю начатую сессию, включая завершённую.
Режим сохраняется при создании сессии. После смены `INTERVIEW_MODE` начни
новую сессию, чтобы получить вопросы и оценки GigaChat.
`GET /api/interview-sessions/{id}` восстанавливает сессию по ID. При запросах
из браузера эти же маршруты доступны с префиксом `/api/browser` вместо `/api`.

Тело запроса `POST /api/interview-sessions/{id}/answers` содержит ID текущего
вопроса и текст ответа.

```json
{"question_id": 1, "answer": "Моё объяснение с примером"}
```

Ответ API содержит обновлённую сессию. В `gigachat` принятый ответ получает
`feedback` с причиной вердикта и `review` с вердиктом, темой, объяснением,
необязательным примером кода и ссылками. Сервер сопоставляет вопрос со своим
каталогом документации, передаёт модели короткие справки и подставляет URL
по выбранным ID. Когда источников нет, `review.sources` пуст. В `demo` для
вопросов с материалом из каталога доступна самопроверка с вердиктом `ungraded`.
Для оценённых ответов `score` содержит целое число от 0 до 100. После последнего
ответа API возвращает `status: "completed"`, `current_position: 0` и среднее
по оценённым ответам в `average_score`.
[Генерация ответов GigaChat](https://developers.sber.ru/docs/ru/gigachat/api/reference/rest/post-chat)

`PUT /api/interview-sessions/{id}/plan-topics/{question_id}` добавляет тему из
сохранённого разбора в план на сегодня и возвращает `plan_task_id`. Повтор
возвращает тот же ID, включая случаи, когда тема уже отмечена выполненной.

Допустимо до 10 000 символов после удаления крайних пробелов. Точный повтор
принятого ответа возвращает состояние сессии без нового вызова провайдера.
Попытка заменить принятый ответ возвращает 409. При ошибке провайдера API
возвращает 503, вопрос остаётся открытым, и ответ можно отправить повторно.

Для ручной проверки с действующим ключом авторизуйся в Swagger, сохрани цель,
запусти интервью с `{}` и проверь `mode: "gigachat"`. Отправь три ответа
по порядку, проверь разбор и оценку каждого, затем прочитай завершённую сессию
через `latest` и по ID и сверь `average_score`.

Интервью обслуживает Go API. Free/Pro-лимиты и распределение ответственности
с Express требуют отдельного продуктового решения.

## Активное время и формулы прогресса

Frontend запускает `/api/study-sessions` с `{"kind":"theory"}`, `practice` или `interview`.
Пример отчёта через 30 секунд активной работы:

```json
{"sequence":1,"active_seconds":30,"completed":false}
```

Каждый отчёт — **приращение**, не итог. `sequence` начинается с 1 и увеличивается на 1.
Передавай только время видимой активной вкладки; максимум 300 секунд на отчёт.
При завершении можно отправить `{"sequence":2,"active_seconds":0,"completed":true}`.
Повторы не суммируются; конфликтующее содержимое повторного номера или пропуск номера — 409.
Сервер проверяет прошедшее время, не позволяет накрутить секунды частыми отчётами
и отклоняет перекрывающийся отчёт другого таймера пользователя. Открытая вкладка
или длительность между началом и концом тренировки автоматически временем учёбы не считаются.

- `questions_completed` — число разных вопросов с хотя бы одной попыткой.
- `total_attempts` — все принятые ответы тренажёра, включая ошибки и отдельные повторы.
- `accuracy_percent` — правильные попытки / все попытки × 100; без попыток — 0.
- Показатель темы — такая же точность по теме, а не оценка личной уверенности.
- `study_seconds` — сумма подтверждённых активных секунд.
- Активный день — ответ тренажёра/интервью, выполненное задание или положительный отчёт времени.
- Серия дней считается до сегодня или вчера, если сегодня занятий ещё не было.
- `next_focus` — первое невыполненное задание темы с наименьшей точностью.
- `last_practice` — самая новая тренировка, включая незавершённую.

`summary` и `topics` всегда за всё время. Параметры `from`/`to` ограничивают только `days`,
включительно; по умолчанию последние 7 дней, максимум 366 дней, без будущих дат.
Пустые дни включены с нулями. Отчёт времени относится к дню получения отчёта.
По умолчанию часовой пояс профиля — `Europe/Moscow`, независимо от часового пояса сервера.

## База и миграции

SQL-файлы схемы находятся в `internal/database/migrations`, их можно открыть в GoLand.
После применения миграций в GoLand можно запустить `seeds/questions.sql` для примеров
вопросов, `seeds/question_options.sql` для примера с вариантами и `seeds/answer_attempts.sql`
для просмотра истории ответов.
Версии применённых миграций хранятся в `schema_migrations`, запуск сериализован advisory-lock.
Для применения без HTTP-сервера: `go run . --migrate-only`.
Для демо-вопросов без сервера: `go run . --migrate-only --seed-demo`.

Первая миграция совместима с существующими `questions`, `question_options`, `answer_attempts`:
она не удаляет строки и добавляет `user_id`/`session_id` к попыткам. Старые попытки остаются
с `user_id = NULL`, потому что их владелец неизвестен, и не входят в личную статистику.
Миграции не создают саму базу PostgreSQL. Перед применением к важным данным сделай резервную копию.

## Настройки

| Переменная | Значение по умолчанию / смысл |
| --- | --- |
| `DATABASE_URL` | Обязательная строка PostgreSQL |
| `HTTP_ADDR` | `127.0.0.1:8080` |
| `GIN_MODE` | Настройка Gin; для размещения `release` |
| `CORS_ALLOWED_ORIGINS` | Список разрешённых origin через запятую; по умолчанию пуст |
| `BROWSER_SESSION_PARTITIONED` | `false`; установи `true` для HTTPS API на другом сайте с поддержкой CHIPS |
| `DEV_USER_ID` | Выключен; локальный вход без токена |
| `SKILLSPRINT_BOOTSTRAP_TOKEN` | Токен для команды `--create-user`, минимум 32 символа |
| `INTERVIEW_MODE` | `demo` |
| `CLOUDRU_API_KEY` | API-ключ Foundation Models для GigaChat 4 |
| `GIGACHAT_CREDENTIALS` | Ключ авторизации GigaChat |
| `GIGACHAT_SCOPE` | `GIGACHAT_API_PERS` |
| `GIGACHAT_MODEL` | `GigaChat-2` |
| `GIGACHAT_BASE_URL` | `https://api.giga.chat/v1` |
| `GIGACHAT_OAUTH_URL` | `https://ngw.devices.sberbank.ru:9443/api/v2/oauth` |
| `GIGACHAT_CA_FILE` | Дополнительные доверенные CA в PEM |

Сервер ограничивает размер тела, время запроса и пул соединений, обрабатывает SIGTERM/SIGINT.
Размещение за HTTPS и выдача пользовательских токенов на реальном стенде настраиваются отдельно.

## Проверки и изменение Swagger

### Форматирование

Отформатировать все Go-файлы проекта и `go.mod`:

```sh
make fmt
```

Без `make` можно выполнить `gofmt -w .` и `go mod edit -fmt`.
Это форматирует Go-код; SQL, Markdown, Python и HTML этой командой не изменяются.
Для остальных файлов в GoLand выбери нужные файлы или директорию и выполни
**Code → Reformat Code**. Базовые отступы и окончания строк заданы в `.editorconfig`.
Сгенерированный OpenAPI обновляется через `make swagger`.

### Git hooks

После клонирования один раз включи проверки:

```sh
make hooks
```

Перед коммитом `pre-commit` проверяет пробелы в diff, формат Go-кода и `go.mod`,
затем запускает тесты без PostgreSQL и `go vet`. Проверяется снимок **staging area**:
не добавленные через `git add` исправления не скрывают ошибки коммита.
Hook не форматирует, не добавляет файлы в staging и не меняет рабочую копию.
Если форматирование не прошло, выполни `make fmt` и повтори `git add`.

`commit-msg` проверяет заголовок: `type(scope): описание`, где scope необязателен,
а длина заголовка не превышает 100 символов. Описание можно писать по-русски.
Типы: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`.
Автоматические merge/revert-сообщения и `fixup!`/`squash!`/`amend!` поддерживаются.

```text
feat: complete SkillSprint backend with Swagger and quality checks
refactor(api): separate DTOs and PostgreSQL queries
fix(auth): reject an invalid token
```

Проверки работают и при коммите из GoLand, если в окне коммита включён **Run Git hooks**
и среда IDE видит установленный Go. Hooks хранятся в `.githooks`; локальная настройка
`core.hooksPath` не передаётся при клонировании, поэтому `make hooks` нужен каждому разработчику.

Запустить проверки вручную: `make check`. Проверить сами hooks в отдельном временном
репозитории: `make test-hooks` (для теста поведения терминала нужен Python 3).
Hook не открывает pager (`less`), в том числе при пустом diff. Список команд: `make help`.

### Тесты и Swagger

```sh
go test ./...
go vet ./...
bash scripts/test-integration.sh -race
```

Последняя команда создаёт отдельный временный PostgreSQL и удаляет его после тестов;
рабочая БД не используется. Подробности — `TESTING.md`.

Источник Swagger — `scripts/generate-openapi.py`. После изменения контракта:

```sh
python3 scripts/generate-openapi.py
go test ./...
```

Сгенерированный `internal/docs/openapi.json` хранится в проекте и встраивается через `go:embed`.
Тест проверяет соответствие маршрутов спецификации; интеграционные сценарии проверяют
тела ответов по Swagger-схемам, обязательные поля, типы и nullable-значения.
