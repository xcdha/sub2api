-- 移除按源码语义标记判断缺胳膊少腿的误判规则，重置历史评分
UPDATE pelican_works SET score = 0 WHERE status = 'success';
