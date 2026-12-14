ALTER TABLE questions
    ADD COLUMN practice_session_id BIGINT REFERENCES practice_sessions(id) ON DELETE CASCADE,
    ADD COLUMN practice_explanation TEXT,
    ADD CONSTRAINT generated_practice_question CHECK ((practice_session_id IS NULL) = (practice_explanation IS NULL));

CREATE INDEX generated_practice_session ON questions(practice_session_id) WHERE practice_session_id IS NOT NULL;

ALTER TABLE question_options ADD COLUMN practice_explanation TEXT;

ALTER TABLE answer_attempts
    ALTER COLUMN option_id DROP NOT NULL,
    ADD COLUMN option_ids BIGINT[],
    ADD CONSTRAINT answer_attempt_selection CHECK (
        (option_id IS NOT NULL AND option_ids IS NULL) OR
        (option_id IS NULL AND session_id IS NOT NULL AND option_ids IS NOT NULL
            AND cardinality(option_ids) BETWEEN 1 AND 4)
    );
