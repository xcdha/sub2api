-- 保存每个作品实际使用的糖果测试题目
ALTER TABLE pelican_works ADD COLUMN IF NOT EXISTS candy_question TEXT NOT NULL DEFAULT '';
