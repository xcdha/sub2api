-- 扩充鹈鹕题库并新增糖果题库
INSERT INTO pelican_questions (prompt, criteria)
SELECT v.prompt, v.criteria
FROM (VALUES
  ('Generate a complete, self-contained animated SVG or HTML+SVG scene of a whale spraying a rainbow from a cloud. Return only the complete HTML or SVG document in a single code block.', '鲸鱼在云朵上；彩虹连续喷出；云朵飘动；画面循环自然。'),
  ('Generate a complete, self-contained animated SVG or HTML+SVG scene of a small robot watering a flower in a sunny garden. Return only the complete HTML or SVG document in a single code block.', '机器人手持水壶浇水；花朵生长或摆动；水滴落下；阳光和花园完整。'),
  ('Generate a complete, self-contained animated SVG or HTML+SVG scene of a tiny train traveling through a starry night sky. Return only the complete HTML or SVG document in a single code block.', '小火车在星空轨道行驶；车轮转动；烟囱冒烟；星星闪烁。'),
  ('Generate a complete, self-contained animated SVG or HTML+SVG scene of a tortoise and a rabbit racing on a winding forest path. Return only the complete HTML or SVG document in a single code block.', '乌龟和兔子都在移动；森林小路有纵深；角色动作连贯；循环无跳帧。'),
  ('Generate a complete, self-contained animated SVG or HTML+SVG scene of a fox playing a piano under warm stage lights. Return only the complete HTML or SVG document in a single code block.', '狐狸坐在钢琴前；琴键有按下动画；音符飘动；舞台灯光温暖。'),
  ('Generate a complete, self-contained animated SVG or HTML+SVG scene of a penguin making ice cream in a snowy shop. Return only the complete HTML or SVG document in a single code block.', '企鹅操作冰淇淋机；冰淇淋旋转或堆叠；雪花或冷气可见；场景完整。'),
  ('Generate a complete, self-contained animated SVG or HTML+SVG scene of an owl stargazing on a tree branch at night. Return only the complete HTML or SVG document in a single code block.', '猫头鹰站在树枝上；眼睛或头部有动作；星星闪烁；月亮和夜景完整。')
) AS v(prompt, criteria)
WHERE NOT EXISTS (SELECT 1 FROM pelican_questions q WHERE q.prompt = v.prompt);

CREATE TABLE IF NOT EXISTS pelican_candy_questions (
    id BIGSERIAL PRIMARY KEY,
    question TEXT NOT NULL,
    expected_answer TEXT NOT NULL DEFAULT '21',
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO pelican_candy_questions (question, expected_answer)
SELECT v.question, v.expected_answer
FROM (VALUES
  ('只回答数字：21 加 0 等于多少？', '21'),
  ('只回答数字：15 加 6 等于多少？', '21'),
  ('只回答数字：3 乘 7 等于多少？', '21'),
  ('只回答数字：30 减 9 等于多少？', '21'),
  ('只回答数字：42 除以 2 等于多少？', '21'),
  ('只回答数字：鹈鹕有 21 颗糖，吃掉 0 颗，还剩多少颗？', '21'),
  ('只回答数字：7 加 7 等于多少？', '14'),
  ('只回答数字：100 减 79 等于多少？', '21')
) AS v(question, expected_answer)
WHERE NOT EXISTS (SELECT 1 FROM pelican_candy_questions q WHERE q.question = v.question);
