CREATE TABLE IF NOT EXISTS question_options
(
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    question_id BIGINT  NOT NULL REFERENCES public.questions (id) ON DELETE CASCADE,
    text        TEXT    NOT NULL,
    is_correct  BOOLEAN NOT NULL DEFAULT FALSE,
    position    INT     NOT NULL,
    UNIQUE (question_id, position)
);

WITH new_question AS (
    INSERT INTO public.questions (text, topic, difficulty)
        VALUES ('Что сохраняет функция, образующая замыкание?',
                'JavaScript',
                '1')
        RETURNING id)
INSERT
INTO public.question_options
    (question_id, text, is_correct, position)
SELECT new_question.id,
       options.text,
       options.is_correct,
       options.position
FROM new_question
         CROSS JOIN (VALUES ('Только свои аргументы', FALSE, 1),
                            ('Доступ к переменным внешней области видимости', TRUE, 2),
                            ('Копию всех глобальных переменных', FALSE, 3),
                            ('Только возвращаемое значение', FALSE, 4)) AS options(text, is_correct, position)
RETURNING question_id, id, text, is_correct, position;