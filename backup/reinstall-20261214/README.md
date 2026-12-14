# 服务器重装备份（2026-12-14）

本备份分支 `server-reinstall-backup-20261214` 基于 `official-main-checkin-appearance` 的当前修复版提交 `4d52a961b5183b4fd5fd6a27d636d5c22b480e21`。分支源码树本身就是当前线上 Sub2API 修复版源码（只保留这一个版本）。

## 文件
- `site-data.tar.zst.enc.part-*`：AES-256-CBC / PBKDF2（600000 轮，SHA-512）加密的站点数据完整包分片，明文为 `site-data.tar.zst`，解包后目录为 `payload/`。
- `site-data.tar.zst.enc.sha256`：拼接并解密后的完整加密包 SHA256。
- `site-data.tar.zst.enc.parts.sha256`：加密包分片 SHA256。
- `site-data.tar.zst.sha256`：解密后 `tar.zst` 的 SHA256。
- `sub2api-fixed-4d52-linux-amd64.gz.part-*`：当前线上 Sub2API 修复版二进制压缩包分片；拼回并解压后 SHA256 为 `48773a57f756ce89b0ca8d576fc7f6122618044d4bff2862e99c175c780e7bf7`。
- `sub2api-fixed-4d52-linux-amd64.gz.sha256`：压缩完整包 SHA256。
- `sub2api-fixed-4d52-linux-amd64.gz.parts.sha256`：压缩包分片 SHA256。
- `README.md`：本说明。

## 解密与解包
解密口令**不在仓库中**，保存于本地备份目录的 `BACKUP_PASSWORD.txt`（仅保留在该本地副本，权限 600）。

```bash
cat site-data.tar.zst.enc.part-* > site-data.tar.zst.enc
sha256sum -c site-data.tar.zst.enc.sha256
openssl enc -d -aes-256-cbc -pbkdf2 -iter 600000 -md sha512 \
  -in site-data.tar.zst.enc -pass file:BACKUP_PASSWORD.txt -out site-data.tar.zst
sha256sum -c site-data.tar.zst.sha256
tar -I zstd -xpf site-data.tar.zst
# 解包后查看 payload/RESTORE.md

cat sub2api-fixed-4d52-linux-amd64.gz.part-* > sub2api-fixed-4d52-linux-amd64.gz
sha256sum -c sub2api-fixed-4d52-linux-amd64.gz.sha256
gzip -dc sub2api-fixed-4d52-linux-amd64.gz > sub2api-linux-amd64
sha256sum sub2api-linux-amd64
# 期望：48773a57f756ce89b0ca8d576fc7f6122618044d4bff2862e99c175c780e7bf7
```

## 备份内容
`payload/` 包含：
- `wwwroot.tar.zst`：四个站点程序（api、blog、www、sub.bysqh.cn），已排除重复 WordPress 安装 zip、主题 `.bak`、日志与空升级缓存。
- `mysql/`：`api_bysqh_cn`、`blog_lgycloud_cn`、`www_lgycloud`、`www_liuguangyun` 四个库的逻辑备份、用户/库重建 SQL 与 manifest。表数分别为 0、17、0、18。
- `postgres/sub2api_xcdha.dump`：当前使用的 PostgreSQL 18 `sub2api_xcdha` custom-format 备份，包含 users=2、user_checkins=4（备份时点）。
- `config/`：站点 Nginx 配置、rewrite、TLS 证书与私钥、PHP 8.1/8.4 配置、`my.cnf`、当前 Sub2API compose/`.env`/`data` 配置，以及 PostgreSQL+Redis 恢复用 `docker-compose.infra.yml`。
- `RESTORE.md`：环境映射和逐步恢复命令。

## 说明
- 只保留当前修复版 Sub2API；不包含旧版镜像、旧 `sub2api` / `sub2api_ranxi` 数据库、旧构建目录、宝塔面板大目录和站点安装包。
- `payload/` 内 `MANIFEST.sha256` 可用于逐文件校验。
