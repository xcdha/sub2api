-- 评分规则微调：重置历史评分，启动时重新计算
UPDATE pelican_works SET score = 0 WHERE status = 'success';
