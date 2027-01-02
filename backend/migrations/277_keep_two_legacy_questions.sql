-- 保留我们自己的两条旧题：宇航员骑海豚、英文版鹈鹕骑自行车
INSERT INTO pelican_questions (prompt, criteria, enabled)
SELECT '生成一个完整、可独立运行的动画 SVG 或 HTML+SVG 场景：一名宇航员在水下骑着海豚。气泡持续上升，鱼群游过，上方透下光束。只返回完整的 HTML 或 SVG 文档，放在一个代码块里。',
       '宇航员骑在海豚背上；气泡持续上升；鱼群横向游动；水下光束可见；海豚尾部摆动自然。', TRUE
WHERE NOT EXISTS (
  SELECT 1 FROM pelican_questions WHERE prompt LIKE '生成一个完整、可独立运行的动画 SVG 或 HTML+SVG 场景：一名宇航员在水下骑着海豚%'
);

INSERT INTO pelican_questions (prompt, criteria, enabled)
SELECT '生成一个完整、可独立运行的动画 SVG 或 HTML+SVG 场景：一只鹈鹕骑着自行车。车轮持续转动，踏板转动，双腿跟随踏板，车架保持固定。只返回完整的 HTML 或 SVG 文档，放在一个代码块里。',
       '两个车轮持续转动；车架保持固定；鹈鹕双腿跟随踏板运动；鹈鹕有嘴和喉囊；循环无明显跳帧。', TRUE
WHERE NOT EXISTS (
  SELECT 1 FROM pelican_questions WHERE prompt LIKE '生成一个完整、可独立运行的动画 SVG 或 HTML+SVG 场景：一只鹈鹕骑着自行车%'
);
