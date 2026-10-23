CREATE TABLE IF NOT EXISTS answer_attempts
(
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    question_id BIGINT      NOT NULL REFERENCES public.questions (id),
    option_id   BIGINT      NOT NULL REFERENCES public.question_options (id),
    is_correct  BOOLEAN     NOT NULL,
    answered_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
SELECT *
FROM answer_attempts;