#!/usr/bin/env python3
"""Generate the embedded, dependency-free OpenAPI 3.0 contract. Run from any cwd."""
import json
from copy import deepcopy
from pathlib import Path

schemas = {}


def ref(name): return {'$ref': '#/components/schemas/' + name}


def nullable(schema):
    if '$ref' in schema: return {'allOf': [schema], 'nullable': True}
    return dict(schema, nullable=True)


def arr(schema, **kw): return dict(type='array', items=schema, **kw)


def obj(name, props, required=None, **extra):
    schemas[name] = dict(type='object', properties=props, required=list(props) if required is None else required,
                         **extra)
    return ref(name)


def string(**kw): return dict(type='string', **kw)


def integer(**kw): return dict(type='integer', **kw)


num = {'type': 'number', 'format': 'double'}
bool_ = {'type': 'boolean'}
id_ = integer(format='int64', minimum=1)
date = string(format='date')
datetime = string(format='date-time')
role = string(enum=['frontend', 'backend', 'fullstack'])
level = string(enum=['junior', 'middle', 'senior'])
mode = string(enum=['demo', 'gigachat'])
status = string(enum=['active', 'completed'])
kind = string(enum=['theory', 'practice', 'interview'])
obj('Error', {'error': string()})
obj('Health', {'status': string(enum=['ok', 'unavailable'])})
obj('User',
    {'id': id_, 'name': string(), 'headline': string(), 'timezone': string(example='Europe/Moscow'), 'is_admin': bool_,
     'email': string(format='email')}, ['id', 'name', 'headline', 'timezone', 'is_admin'])
obj('BrowserUser', {key: value for key, value in schemas['User']['properties'].items() if key != 'is_admin'},
    ['id', 'name', 'headline', 'timezone'], additionalProperties=False)
credentials = {'email': string(format='email'),
               'password': string(format='password', description='Для регистрации от 8 символов и до 72 байт UTF-8.')}
obj('LoginInput', credentials, additionalProperties=False)
obj('RegisterInput', dict(credentials, display_name=string(maxLength=100)), ['email', 'password'],
    additionalProperties=False)
obj('AccountSession',
    {'user': ref('User'), 'session_token': string(pattern='^[a-f0-9]{64}$'), 'expires_in': integer(minimum=1)},
    description='Срок в expires_in указан в секундах. Express сохраняет идентификатор сессии в HttpOnly cookie.')
question_input = {'text': string(minLength=1), 'topic': string(minLength=1),
                  'difficulty': string(minLength=1, example='1')}
obj('QuestionInput', question_input, additionalProperties=False)
obj('Question', dict(id=id_, **question_input))
obj('QuestionOption', {'id': id_, 'question_id': id_, 'text': string(), 'position': integer(minimum=1)})
obj('CheckAnswerInput', {'option_id': id_, 'session_id': id_}, ['option_id'], additionalProperties=False,
    description='session_id связывает ответ с тренировкой. Точный повтор возвращает прежний результат; другой вариант для отвеченного вопроса — 409. Без session_id каждый вызов считается новой попыткой.')
obj('CheckAnswerResult', {'is_correct': bool_})
obj('AnswerStats', {'total_attempts': integer(minimum=0), 'correct_attempts': integer(minimum=0)})
goal_input = {'role': role, 'current_level': level, 'target_level': level, 'interview_date': date,
              'daily_minutes': integer(minimum=5, maximum=480)}
obj('GoalInput', goal_input, additionalProperties=False,
    description='Дата не раньше сегодняшней в часовом поясе пользователя; target_level не ниже current_level.')
obj('Goal', dict(goal_input, updated_at=datetime, days_until_interview=integer()))
obj('PlanTask', {'id': id_, 'topic': string(), 'title': string(), 'kind': string(enum=['theory', 'practice']),
                 'estimated_minutes': integer(minimum=1), 'scheduled_date': date, 'completed': bool_,
                 'completed_at': nullable(datetime),
                 'from_review': dict(bool_, description='Задание добавлено из разбора интервью или тренажёра.')},
    ['id', 'topic', 'title', 'kind', 'estimated_minutes', 'scheduled_date', 'completed', 'completed_at'])
obj('PlanTopic', {'topic': string(), 'total_tasks': integer(), 'completed_tasks': integer(), 'progress_percent': num})
obj('Plan', {'goal': nullable(ref('Goal')), 'topics': arr(ref('PlanTopic')), 'tasks': arr(ref('PlanTask')),
             'today': arr(ref('PlanTask')), 'total_tasks': integer(), 'completed_tasks': integer(),
             'progress_percent': num},
    description='today включает сегодняшние задания и незавершённые просроченные задания. Без цели goal равна null, но задания на повторение могут присутствовать.')
obj('TaskUpdate', {'completed': bool_}, additionalProperties=False)
obj('SavedReviewTopic', {'plan_task_id': id_})
obj('DocumentationSource', {'title': string(), 'publisher': string(), 'url': string(format='uri')})
obj('PracticeStart',
    {'topic': string(maxLength=100, example='JavaScript'), 'difficulty': string(maxLength=30, example='1'),
     'count': integer(minimum=1, maximum=20, default=3), 'mode': string(enum=['bank', 'generated'])},
    [], additionalProperties=False,
    description='В generated обязательны тема и уровень junior, middle или senior. Количество от 1 до 5. По умолчанию используется банк вопросов.')
obj('PracticeSelection', {'question_id': id_, 'option_ids': arr(id_, minItems=1, maxItems=4, uniqueItems=True)},
    additionalProperties=False)
obj('PracticeOptionReview',
    {'option_id': id_, 'selected': bool_, 'is_correct': bool_, 'explanation': string()})
obj('PracticeReview',
    {'is_correct': bool_, 'explanation': string(), 'options': arr(ref('PracticeOptionReview'), minItems=4, maxItems=4),
     'topic': string(), 'sources': arr(ref('DocumentationSource'), maxItems=3), 'plan_task_id': id_},
    ['is_correct', 'explanation', 'options', 'topic', 'sources'],
    description='is_correct для вопроса означает, что выбранный набор точно совпал с правильным. Разбор варианта показывает, был ли он выбран и почему он верен или ошибочен.')
obj('PracticeQuestion',
    dict(schemas['Question']['properties'], position=integer(minimum=1), options=arr(ref('QuestionOption')),
         answered=bool_, selected_option_id=nullable(id_), is_correct=nullable(bool_), multiple=bool_,
         review=ref('PracticeReview')),
    ['id', 'text', 'topic', 'difficulty', 'position', 'options', 'answered', 'selected_option_id', 'is_correct'])
obj('PracticeSession', {'id': id_, 'status': status, 'started_at': datetime, 'completed_at': nullable(datetime),
                        'total_questions': integer(), 'answered_questions': integer(), 'correct_answers': integer(),
                        'current_position': integer(minimum=0), 'questions': arr(ref('PracticeQuestion'))},
    description='Вопросы идут по position; current_position=0 после завершения. Сначала выбираются вопросы с меньшим числом попыток. Если вопросов меньше count, возвращается доступное количество.')
obj('InterviewStart', {'mode': mode, 'count': integer(minimum=1, maximum=5, default=3)}, [], additionalProperties=False)
obj('InterviewReview', {
    'verdict': string(enum=['correct', 'partial', 'incorrect', 'ungraded']),
    'topic': string(), 'explanation': string(), 'code': string(), 'sources': arr(ref('DocumentationSource'))},
    description='Источники взяты из каталога сервера. Пустой массив означает, что подтверждающий материал не подобран.')
obj('InterviewQuestion', {'id': id_, 'position': integer(minimum=1), 'text': string(), 'answer': nullable(string()),
                          'feedback': nullable(string()), 'score': nullable(integer(minimum=0, maximum=100)),
                          'answered_at': nullable(datetime), 'review': ref('InterviewReview'),
                          'plan_task_id': id_},
    ['id', 'position', 'text', 'answer', 'feedback', 'score', 'answered_at'])
obj('InterviewSession',
    {'id': id_, 'role': role, 'current_level': level, 'target_level': level, 'mode': mode, 'status': status,
     'started_at': datetime, 'completed_at': nullable(datetime), 'total_questions': integer(minimum=1, maximum=5),
     'answered_questions': integer(), 'current_position': integer(minimum=0), 'average_score': nullable(num),
     'questions': arr(ref('InterviewQuestion'), minItems=1, maxItems=5)},
    description='Содержит выбранное при запуске количество вопросов. В demo ответы сохраняются, а score и average_score равны null.')
obj('InterviewAnswer', {'question_id': id_, 'answer': string(minLength=1, maxLength=10000)}, additionalProperties=False)
obj('StudyStart', {'kind': kind}, additionalProperties=False)
obj('StudyReport',
    {'sequence': integer(minimum=1), 'active_seconds': integer(minimum=0, maximum=300), 'completed': bool_},
    ['sequence', 'active_seconds'], additionalProperties=False,
    description='Приращение активного времени, а не накопленный итог. sequence начинается с 1 и растёт на 1. 0 секунд допускается только при completed:true. Точный повтор не добавляет время. Нельзя заявить больше прошедшего времени или учитывать перекрывающиеся таймеры.')
obj('StudySession', {'id': id_, 'kind': kind, 'started_at': datetime, 'active_seconds': integer(minimum=0),
                     'last_sequence': integer(minimum=0), 'completed_at': nullable(datetime)})
obj('ProgressSummary', {'total_attempts': integer(), 'correct_attempts': integer(), 'questions_completed': integer(),
                        'accuracy_percent': num, 'study_seconds': integer(), 'streak_days': integer()},
    description='За всё время: questions_completed — число разных вопросов с попытками; accuracy_percent = correct_attempts / total_attempts * 100, при 0 попыток — 0. study_seconds — подтверждённое активное время. Серия дней сохраняется, если последняя активность была вчера.')
obj('DailyActivity',
    {'date': date, 'attempts': integer(), 'correct_attempts': integer(), 'study_seconds': integer(), 'active': bool_})
obj('TopicProgress', {'topic': string(), 'attempts': integer(), 'correct_attempts': integer(), 'accuracy_percent': num},
    description='Точность ответов по теме за всё время. Не является психологической оценкой уверенности.')
obj('Progress', {'from': date, 'to': date, 'timezone': string(), 'summary': ref('ProgressSummary'),
                 'days': arr(ref('DailyActivity')), 'topics': arr(ref('TopicProgress')),
                 'next_focus': nullable(ref('PlanTask')), 'last_practice': nullable(ref('PracticeSession'))},
    description='from/to ограничивают массив days; summary и topics за всё время. Дни без активности включены с нулями. Активность: попытка ответа, ответ интервью, отметка задания или положительный отчёт активного времени. Отчёт времени относится к локальному дню его получения.')
obj('Overview', {'user': ref('User'), 'plan': ref('Plan'), 'progress': ref('Progress')})

paths = {}
error_responses = {str(s): {'description': desc, 'content': {'application/json': {'schema': ref('Error')}}} for s, desc
                   in [(400, 'Некорректные параметры или JSON'), (401, 'Неверные учётные данные или истекла сессия'),
                       (403, 'Недостаточно прав'), (404, 'Ресурс не найден или принадлежит другому пользователю'),
                       (409, 'Конфликт состояния или повтор с другими данными'), (500, 'Ошибка сервера'),
                       (503, 'AI-провайдер недоступен'), (504, 'Истёк срок выполнения запроса')]}


def param(name, schema, location='query', required=False, description=''):
    return dict(name=name, **{'in': location}, required=required, schema=schema, description=description)


def op(path, method, tag, operation_id, summary, response=None, body=None, status_code=200, params=(), description='',
       errors=(400, 401, 404, 409, 500, 504), public=False):
    responses = {str(status_code): {'description': 'Успешно'}}
    if response is not None: responses[str(status_code)]['content'] = {'application/json': {'schema': response}}
    responses.update({str(s): error_responses[str(s)] for s in errors})
    operation = dict(tags=[tag], operationId=operation_id, summary=summary, description=description,
                     responses=responses)
    parameters = list(params)
    if '{id}' in path: parameters.insert(0, param('id', id_, 'path', True))
    if parameters: operation['parameters'] = parameters
    if body is not None: operation['requestBody'] = {'required': True,
                                                     'content': {'application/json': {'schema': ref(body)}}}
    if public: operation['security'] = []
    paths.setdefault(path, {})[method] = operation


op('/health', 'get', 'System', 'health', 'Проверить доступность PostgreSQL', ref('Health'), errors=(), public=True)
paths['/health']['get']['responses']['503'] = {'description': 'База данных недоступна',
                                               'content': {'application/json': {'schema': ref('Health')}}}
op('/api/auth/register', 'post', 'Auth', 'registerAccount', 'Создать аккаунт и сессию', ref('AccountSession'),
   body='RegisterInput', status_code=201, errors=(400, 409, 500, 504), public=True)
paths['/api/auth/register']['post']['responses']['409'] = dict(error_responses['409'],
                                                               description='Почта уже зарегистрирована')
op('/api/auth/login', 'post', 'Auth', 'loginAccount', 'Войти по почте и паролю', ref('AccountSession'),
   body='LoginInput', errors=(400, 401, 500, 504), public=True)
op('/api/auth/session', 'delete', 'Auth', 'logoutAccount', 'Отозвать текущую сессию', status_code=204,
   errors=(500, 504), description='Возвращает 204 и при отсутствии действующей сессии. API-токены не отзываются.')
paths['/api/auth/session']['delete']['security'] = [{'sessionAuth': []}, {}]
op('/api/me', 'get', 'Profile', 'getMe', 'Текущий пользователь', ref('User'), errors=(401, 500, 504))
op('/api/questions', 'get', 'Questions', 'listQuestions', 'Список вопросов', arr(ref('Question')),
   params=[param('topic', string(), description='Точное совпадение темы; без параметра — все вопросы')],
   errors=(401, 500, 504))
op('/api/questions', 'post', 'Questions', 'createQuestion', 'Создать вопрос (администратор)', ref('Question'),
   body='QuestionInput', status_code=201, errors=(400, 401, 403, 500, 504))
op('/api/questions/{id}', 'get', 'Questions', 'getQuestion', 'Получить вопрос', ref('Question'))
op('/api/questions/{id}', 'put', 'Questions', 'updateQuestion', 'Полностью обновить вопрос (администратор)',
   ref('Question'), body='QuestionInput', errors=(400, 401, 403, 404, 500, 504))
op('/api/questions/{id}', 'delete', 'Questions', 'deleteQuestion', 'Удалить вопрос (администратор)', status_code=204,
   errors=(400, 401, 403, 404, 409, 500, 504),
   description='Вопрос с историей ответов или связанный с тренировкой удалить нельзя: 409. Варианты неиспользованного вопроса удаляются каскадно.')
op('/api/questions/{id}/options', 'get', 'Questions', 'getOptions', 'Получить варианты ответа',
   arr(ref('QuestionOption')))
op('/api/questions/{id}/check', 'post', 'Practice', 'checkAnswer', 'Проверить и сохранить ответ',
   ref('CheckAnswerResult'), body='CheckAnswerInput')
op('/api/questions/answer-stats', 'get', 'Progress', 'answerStats', 'Счётчики попыток текущего пользователя',
   ref('AnswerStats'), errors=(401, 500, 504))
op('/api/goal', 'get', 'Goal', 'getGoal', 'Получить текущую цель', ref('Goal'))
op('/api/goal', 'put', 'Goal', 'saveGoal', 'Создать или обновить текущую цель', ref('Goal'), body='GoalInput',
   description='Создаёт шаблонный учебный план. Смена роли заменяет задания и их отметки; прочие изменения сохраняют существующие задания и отметки. Это локальные шаблоны, а не AI-генерация.')
op('/api/plan', 'get', 'Plan', 'getPlan', 'План, темы и задания на сегодня', ref('Plan'))
op('/api/plan/tasks/{id}', 'patch', 'Plan', 'updateTask', 'Изменить отметку выполнения задания', ref('PlanTask'),
   body='TaskUpdate')
op('/api/practice-sessions', 'post', 'Practice', 'startPractice', 'Начать тренировку', ref('PracticeSession'),
   body='PracticeStart', status_code=201, errors=(400, 401, 404, 409, 500, 503, 504))
op('/api/practice-sessions/{id}', 'get', 'Practice', 'getPractice', 'Восстановить тренировку и её результат',
   ref('PracticeSession'))
op('/api/practice-sessions/{id}/answers', 'post', 'Practice', 'checkPracticeSelection',
   'Проверить несколько вариантов AI-вопроса', ref('PracticeReview'), body='PracticeSelection',
   description='Вопросы проверяются по порядку. Повтор с тем же набором возвращает сохранённый результат. Другой набор для уже отвеченного вопроса даёт 409.')
op('/api/practice-sessions/{id}/plan-topics/{question_id}', 'put', 'Practice', 'savePracticeTopic',
   'Добавить тему из ошибки в план', ref('SavedReviewTopic'),
   params=[param('question_id', id_, 'path', True)], errors=(400, 401, 404, 500, 504),
   description='Сохраняет тему из разбора своего AI-вопроса с неверным ответом. Повтор возвращает ID существующего задания.')
op('/api/interview-sessions', 'post', 'Interview', 'startInterview', 'Начать интервью по сохранённой цели',
   ref('InterviewSession'), body='InterviewStart', status_code=201, errors=(400, 401, 409, 500, 503, 504),
   description='Поле count задаёт количество вопросов от 1 до 5. Тело {} запускает интервью на 3 вопроса, а {"count":5} — на 5. По умолчанию используется INTERVIEW_MODE сервера (demo, если не задан). Для gigachat необходим настроенный серверный ключ. В режиме gigachat учитываются выполненные задания пользователя по текущей роли. При отсутствии цели возвращается 409.')
op('/api/interview-sessions/latest', 'get', 'Interview', 'getLatestInterview',
   'Восстановить последнее интервью текущего пользователя', ref('InterviewSession'), errors=(401, 404, 500, 504),
   description='Возвращает последнее начатое интервью, активное или завершённое. Если интервью ещё не было, возвращает 404.')
op('/api/interview-sessions/{id}', 'get', 'Interview', 'getInterview', 'Восстановить интервью и результат',
   ref('InterviewSession'))
op('/api/interview-sessions/{id}/answers', 'post', 'Interview', 'answerInterview',
   'Ответить на текущий вопрос интервью', ref('InterviewSession'), body='InterviewAnswer',
   errors=(400, 401, 404, 409, 500, 503, 504),
   description='Строго по порядку. Точный повтор ответа возвращает текущее состояние; замена уже принятого ответа — 409. Ошибка провайдера не сохраняет ответ и не продвигает сессию.')
op('/api/interview-sessions/{id}/plan-topics/{question_id}', 'put', 'Interview', 'saveInterviewTopic',
   'Добавить тему из разбора в план', ref('SavedReviewTopic'),
   params=[param('question_id', id_, 'path', True)], errors=(400, 401, 404, 500, 504),
   description='Сохраняет тему из разбора отвеченного вопроса как задание на сегодня. Повтор возвращает ID существующего задания.')
op('/api/study-sessions', 'post', 'Activity', 'startStudy', 'Начать учёт активного времени', ref('StudySession'),
   body='StudyStart', status_code=201)
op('/api/study-sessions/{id}', 'patch', 'Activity', 'reportStudy', 'Добавить активные секунды или завершить учёт',
   ref('StudySession'), body='StudyReport')
period = [param('from', date, description='Начало включительно; по умолчанию сегодня минус 6 дней'), param('to', date,
                                                                                                           description='Конец включительно; по умолчанию сегодня. Часовой пояс пользователя, максимум 366 дней, без будущих дат.')]
op('/api/progress', 'get', 'Progress', 'getProgress', 'Прогресс, активность по дням и темам', ref('Progress'),
   params=period)
op('/api/overview', 'get', 'Overview', 'getOverview', 'Все данные экрана обзора одним запросом', ref('Overview'),
   params=period)

browser_request = param('X-SkillSprint-Request', string(enum=['1']), 'header', True)
browser_forbidden = dict(error_responses['403'],
                         description='Origin отсутствует или не разрешён либо X-SkillSprint-Request не равен 1')
set_cookie = {'Set-Cookie': {
    'description': 'HttpOnly cookie с Path=/api/browser. По умолчанию SameSite=Strict и Secure для HTTPS. '
                   'При BROWSER_SESSION_PARTITIONED=true используются SameSite=None, Secure и Partitioned.',
    'schema': string(),
}}
paths['/api/browser/health'] = {'get': dict(paths['/health']['get'], operationId='healthBrowser')}
for path in ('/auth/register', '/auth/login', '/auth/session', '/me', '/overview', '/goal', '/plan', '/plan/tasks/{id}',
             '/practice-sessions', '/practice-sessions/{id}', '/practice-sessions/{id}/answers',
             '/practice-sessions/{id}/plan-topics/{question_id}', '/questions/{id}/check',
             '/interview-sessions', '/interview-sessions/latest', '/interview-sessions/{id}',
             '/interview-sessions/{id}/answers', '/interview-sessions/{id}/plan-topics/{question_id}',
             '/study-sessions', '/study-sessions/{id}',
             '/progress'):
    browser_path = '/api/browser' + path
    operations = deepcopy(paths['/api' + path])
    paths[browser_path] = operations
    for method, operation in operations.items():
        operation['operationId'] += 'Browser'
        operation['security'] = [{'browserSessionAuth': []}]
        if method != 'get':
            operation.setdefault('parameters', []).append(browser_request)
            operation['responses']['403'] = browser_forbidden
        if path in ('/auth/register', '/auth/login'):
            operation['security'] = []
            response = operation['responses']['201' if path == '/auth/register' else '200']
            response['content']['application/json']['schema'] = ref('BrowserUser')
            response['headers'] = set_cookie
        elif path == '/auth/session':
            operation['security'].append({})
            operation[
                'description'] = 'Отзывает сессию из cookie и очищает cookie. Возвращает 204 и при отсутствии действующей сессии.'
            operation['responses']['204']['headers'] = set_cookie
        elif path == '/me':
            operation['responses']['200']['content']['application/json']['schema'] = ref('BrowserUser')

spec = {'openapi': '3.0.3', 'info': {'title': 'SkillSprint API', 'version': '1.0.0',
                                     'description': 'Go + Gin + PostgreSQL. /api/browser использует HttpOnly cookie. Для запросов на изменение данных нужны разрешённый Origin и X-SkillSprint-Request: 1. /api принимает Authorization: Bearer TOKEN для CLI и Authorization: Session TOKEN для Express. Для локальной разработки /api поддерживает явно включённый DEV_USER_ID. JSON: snake_case. Тела до 1 МиБ. Персональные ресурсы изолированы по пользователю.'},
        'servers': [{'url': '/', 'description': 'Текущий сервер'}], 'tags': [{'name': name} for name in
                                                                             ['Auth', 'Profile', 'Goal', 'Plan',
                                                                              'Questions', 'Practice', 'Interview',
                                                                              'Activity', 'Progress', 'Overview',
                                                                              'System']],
        'security': [{'bearerAuth': []}, {'sessionAuth': []}], 'paths': paths, 'components': {
        'securitySchemes': {'bearerAuth': {'type': 'http', 'scheme': 'bearer', 'bearerFormat': 'opaque API token'},
                            'sessionAuth': {'type': 'apiKey', 'in': 'header', 'name': 'Authorization',
                                            'description': 'Введи Session TOKEN целиком.'},
                            'browserSessionAuth': {'type': 'apiKey', 'in': 'cookie',
                                                   'name': 'skillsprint_browser_session'}}, 'schemas': schemas}}
output = Path(__file__).resolve().parents[1] / 'internal/docs/openapi.json'
output.write_text(json.dumps(spec, ensure_ascii=False, indent=2) + '\n')
print(f'{len(paths)} paths, {sum(len(p) for p in paths.values())} operations -> {output}')
