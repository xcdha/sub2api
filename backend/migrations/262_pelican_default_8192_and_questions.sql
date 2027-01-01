-- 默认输出上限统一为 8192
ALTER TABLE pelican_plans ALTER COLUMN max_tokens SET DEFAULT 8192;
ALTER TABLE pelican_self_tests ALTER COLUMN max_tokens SET DEFAULT 8192;
UPDATE pelican_plans SET max_tokens = 8192 WHERE max_tokens = 24576;
UPDATE pelican_self_tests SET max_tokens = 8192 WHERE max_tokens = 24576;

-- 预置随机题库
INSERT INTO pelican_questions (prompt, criteria)
SELECT v.prompt, v.criteria
FROM (VALUES
  ('Generate a complete, self-contained animated SVG or HTML+SVG scene of a pelican riding a bicycle. Make the wheels rotate, pedals turn, legs follow the pedals, and keep the frame fixed. Return only the complete HTML or SVG document in a single code block.',
   '两个车轮持续转动；车架保持固定；鹈鹕双腿跟随踏板运动；鹈鹕有嘴和喉囊；循环无明显跳帧。'),
  ('Generate a complete, self-contained animated SVG or HTML+SVG scene of a cat playing a guitar on the moon. Show Earth in the sky, moving stars, and the cat strumming the strings. Return only the complete HTML or SVG document in a single code block.',
   '猫的爪子与琴弦动作连贯；月亮表面有环形山；地球清晰可见；星星缓慢移动；动画循环自然。'),
  ('Generate a complete, self-contained animated SVG or HTML+SVG scene of a small dinosaur cooking an omelette in a cozy kitchen. Show the pan flipping, steam rising, and the dinosaur reacting. Return only the complete HTML or SVG document in a single code block.',
   '恐龙在灶台前操作平底锅；煎蛋有翻面动作；热气上升；角色有表情或动作反应；场景结构完整。'),
  ('Generate a complete, self-contained animated SVG or HTML+SVG scene of an astronaut riding a dolphin underwater. Show bubbles rising, fish swimming past, and light rays from above. Return only the complete HTML or SVG document in a single code block.',
   '宇航员骑在海豚背上；气泡持续上升；鱼群横向游动；水下光束可见；海豚尾部摆动自然。'),
  ('Generate a complete, self-contained animated SVG or HTML+SVG scene of a panda practicing tai chi in a bamboo forest. Show bamboo swaying, leaves falling, and the panda moving slowly and smoothly. Return only the complete HTML or SVG document in a single code block.',
   '熊猫动作缓慢连贯；竹林随风摇摆；竹叶飘落；太极姿势清晰；画面有前后景层次。'),
  ('Generate a complete, self-contained animated SVG or HTML+SVG scene of an octopus organizing books in a library. Show tentacles placing books on shelves, a rolling ladder, and dust motes in warm light. Return only the complete HTML or SVG document in a single code block.',
   '章鱼触手与书本互动明确；书架和梯子结构合理；暖光与浮尘可见；动作循环不突兀。'),
  ('Generate a complete, self-contained animated SVG or HTML+SVG scene of a fox driving a tiny steam train through a snowy forest. Show wheels turning, smoke puffing, snow falling, and pine trees passing by. Return only the complete HTML or SVG document in a single code block.',
   '狐狸坐在驾驶位；火车轮子转动；烟囱冒烟；雪花飘落；松树相对运动形成前进感。'),
  ('Generate a complete, self-contained animated SVG or HTML+SVG scene of a penguin playing beach volleyball with a crab. Show the ball bouncing, waves rolling, and seagulls in the sky. Return only the complete HTML or SVG document in a single code block.',
   '企鹅与螃蟹交替击球；排球弹跳轨迹合理；海浪持续起伏；海鸥在空中；沙滩场景完整。')
) AS v(prompt, criteria)
WHERE NOT EXISTS (
  SELECT 1 FROM pelican_questions q WHERE q.prompt = v.prompt
);
