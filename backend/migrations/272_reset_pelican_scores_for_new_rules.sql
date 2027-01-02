-- 评分规则升级：重置历史评分，服务启动时按新规则重新计算
UPDATE pelican_works SET score = 0 WHERE status = 'success';
