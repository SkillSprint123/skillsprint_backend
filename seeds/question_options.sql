WITH question_data (text, topic, difficulty) AS (
    VALUES ('Что сохраняет функция, образующая замыкание?', 'JavaScript', '1')
), existing_question AS (
    SELECT q.id
    FROM public.questions q
    JOIN question_data d USING (text, topic, difficulty)
    ORDER BY q.id
    LIMIT 1
), new_question AS (
    INSERT INTO public.questions (text, topic, difficulty)
    SELECT text, topic, difficulty FROM question_data
    WHERE NOT EXISTS (SELECT 1 FROM existing_question)
    RETURNING id
), question AS (
    SELECT id FROM existing_question
    UNION ALL
    SELECT id FROM new_question
)
INSERT INTO public.question_options (question_id, text, is_correct, position)
SELECT question.id,
       options.text,
       options.is_correct,
       options.position
FROM question
         CROSS JOIN (VALUES ('Только свои аргументы', FALSE, 1),
                            ('Доступ к переменным внешней области видимости', TRUE, 2),
                            ('Копию всех глобальных переменных', FALSE, 3),
                            ('Только возвращаемое значение', FALSE, 4)) AS options(text, is_correct, position)
ON CONFLICT (question_id, position) DO NOTHING
RETURNING question_id, id, text, is_correct, position;
