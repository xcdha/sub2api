-- 加入主体部件完整性检查后重算历史评分
UPDATE pelican_works SET score = 0 WHERE status = 'success';
