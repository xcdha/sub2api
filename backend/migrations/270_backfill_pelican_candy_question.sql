-- 历史作品按糖果答案回填可匹配的糖果题目（仅用于旧数据，新作品实时保存）
UPDATE pelican_works w
SET candy_question = q.question
FROM (
    SELECT DISTINCT ON (expected_answer) expected_answer, question
    FROM pelican_candy_questions
    WHERE enabled = TRUE
    ORDER BY expected_answer, id
) q
WHERE w.candy_enabled = TRUE
  AND COALESCE(w.candy_question, '') = ''
  AND COALESCE(w.candy_answer, '') <> ''
  AND lower(w.candy_answer) LIKE '%' || lower(q.expected_answer) || '%';
