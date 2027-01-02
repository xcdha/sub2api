-- 随机题库模式不需要持久化固定提示词，清理历史默认提示词
UPDATE pelican_plans
SET prompt = ''
WHERE use_random_question = TRUE
  AND prompt = '创建一个HTML，内容是SVG绘制一个鹈鹕骑自行车的2D动画，你不需要任何测试';
