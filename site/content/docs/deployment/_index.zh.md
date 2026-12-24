---
title: 部署指南
linkTitle: 部署指南
weight: 6
description: >-
  构建、compose、迁移与官方文档站发布。
---

## 构建

```bash
make build                 # 后端二进制 → bin/techbase
make frontend-build        # 前端产物 → frontend/dist
make test                  # 单元测试
make lint                  # go vet
```

## Compose 部署

```bash
cp .env.example .env
make compose-up            # 数据栈（--wait）→ 应用栈
make compose-down
```

`docker-compose.yml` 与 `docker-compose.infra.yml` 分别编排应用栈与数据栈；`Dockerfile` 构建后端镜像。容器启动时自动执行 goose 迁移与 M5 种子。

## 数据库迁移

`migrations/` 下为顺序 goose 迁移：

- `000001`~`000004`：opic-techbase 基础技术设施
- `000005_clan_business.sql`：家谱业务基础表
- `000006_clan_realdata_ext.sql`：真实数据扩展字段（唯一 ID、溯源等）
- `000007_export_preset.sql`：成谱导出预设

迁移以新文件提交，禁止 `AutoMigrate`，并提供可用的 `Down`。

## 关键环境变量

| 变量 | 说明 |
|---|---|
| `APP_PORT` | HTTP 端口（默认 `9680`） |
| `DB_HOST/DB_PORT/DB_USER/DB_PASSWORD/DB_NAME/DB_SSLMODE` | PostgreSQL 连接 |
| `AUTH_MODE` / `JWT_SECRET` | `local` 回退 / 会话密钥 |
| `EVENTBUS_DRIVER` / `WORKFLOW_DRIVER` | `inproc` / `local` 零依赖默认 |
| `REDIS_ENABLED` | Redis（可选，默认关闭） |
| `METRICS_ENABLED` | `/metrics` 探针 |

## 官方文档站

官方文档站已上线：<https://project-kintrace.github.io/KinTrace/>，并已登记在仓库主页右上方 About 区的 Website 字段。

文档站位于 `site/`，基于 OINK（Hugo Module `github.com/pgsty/oink`）构建，经 `.github/workflows/github-pages.yaml` 推送到 `main` 后自动发布。

```bash
cd site
make dev                   # 本地 OINK 预览
make build                 # 生产构建 → site/public
```

`go.mod` 固定 OINK 标签版本，不跟踪 `main`。发布用 `configure-pages` 生成 `base_url`，构建时仅补尾斜杠，避免出现 `/KinTrace/KinTrace/` 双路径。
