INSERT INTO public.questions (text, topic, difficulty)
SELECT sample.text, sample.topic, sample.difficulty
FROM (VALUES ('What is the capital of France?', 'Geography', '1'),
             ('What is the largest planet in our solar system?', 'Science', '2'),
             ('Who wrote "To Kill a Mockingbird"?', 'Literature', '3'),
             ('What is the chemical symbol for gold?', 'Chemistry', '2'),
             ('What year did the Titanic sink?', 'History', '3')) AS sample(text, topic, difficulty)
WHERE NOT EXISTS (
    SELECT 1
    FROM public.questions q
    WHERE (q.text, q.topic, q.difficulty) = (sample.text, sample.topic, sample.difficulty)
);
