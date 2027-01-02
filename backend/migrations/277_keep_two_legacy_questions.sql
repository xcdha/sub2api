-- 保留我们自己的两条旧题：宇航员骑海豚、英文版鹈鹕骑自行车
INSERT INTO pelican_questions (prompt, criteria, enabled)
SELECT 'Generate a complete, self-contained animated SVG or HTML+SVG scene of an astronaut riding a dolphin underwater. Show bubbles rising, fish swimming past, and light rays from above. Return only the complete HTML or SVG document in a single code block.',
       '宇航员骑在海豚背上；气泡持续上升；鱼群横向游动；水下光束可见；海豚尾部摆动自然。', TRUE
WHERE NOT EXISTS (
  SELECT 1 FROM pelican_questions WHERE prompt LIKE 'Generate a complete, self-contained animated SVG or HTML+SVG scene of an astronaut riding a dolphin underwater.%'
);

INSERT INTO pelican_questions (prompt, criteria, enabled)
SELECT 'Generate a complete, self-contained animated SVG or HTML+SVG scene of a pelican riding a bicycle. Make the wheels rotate, pedals turn, legs follow the pedals, and keep the frame fixed. Return only the complete HTML or SVG document in a single code block.',
       '两个车轮持续转动；车架保持固定；鹈鹕双腿跟随踏板运动；鹈鹕有嘴和喉囊；循环无明显跳帧。', TRUE
WHERE NOT EXISTS (
  SELECT 1 FROM pelican_questions WHERE prompt LIKE 'Generate a complete, self-contained animated SVG or HTML+SVG scene of a pelican riding a bicycle.%'
);
