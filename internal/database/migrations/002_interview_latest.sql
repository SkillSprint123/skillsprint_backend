CREATE INDEX IF NOT EXISTS interview_sessions_user_latest
    ON interview_sessions (user_id, started_at DESC, id DESC);
