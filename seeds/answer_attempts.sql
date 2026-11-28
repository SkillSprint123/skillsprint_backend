SELECT id, user_id, session_id, question_id, option_id, is_correct, answered_at
FROM public.answer_attempts
ORDER BY answered_at DESC, id DESC;
