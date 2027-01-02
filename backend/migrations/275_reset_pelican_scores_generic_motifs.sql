-- 通用提示词主题匹配评分上线，重置历史评分
UPDATE pelican_works SET score = 0 WHERE status = 'success';
