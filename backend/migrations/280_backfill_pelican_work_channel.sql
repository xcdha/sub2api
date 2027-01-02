-- 历史鹈鹕作品按分组绑定账号回填生成渠道
UPDATE pelican_works w
SET account_id = a.id,
    account_name = a.name,
    upstream_url = COALESCE(a.credentials::jsonb->>'base_url', '')
FROM account_groups ag
JOIN accounts a ON a.id = ag.account_id AND a.deleted_at IS NULL
WHERE ag.group_id = w.group_id
  AND (w.account_id = 0 OR COALESCE(w.account_name, '') = '')
  AND a.id = (
    SELECT ag2.account_id
    FROM account_groups ag2
    JOIN accounts a2 ON a2.id = ag2.account_id AND a2.deleted_at IS NULL
    WHERE ag2.group_id = w.group_id
    ORDER BY a2.id
    LIMIT 1
  );
