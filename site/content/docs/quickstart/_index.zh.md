---
title: 快速开始
linkTitle: 快速开始
weight: 2
description: >-
  环境准备、本地启动、默认账号与冒烟路径。
---

## 环境准备

- Go 1.27+
- Node 20.12+
- PostgreSQL 16（本机可用内嵌 PostgreSQL 免安装运行）

零依赖默认配置（`AUTH_MODE=local`、`eventbus.driver=inproc`、`workflow.driver=local`）无需 ZITADEL、Redis、NATS 或 Temporal 即可本地运行。

## 本地启动

```bash
# 1) 配置：configs/config.yml（环境变量优先级更高）
#    database: 127.0.0.1:54329 / clan_bs
#    app.port: 9680
#    auth.mode: local

# 2) 启动后端（goose 迁移 + M5 种子，幂等）
make dev          # 或 go run ./cmd/techbase → http://localhost:9680

# 3) 前端开发模式
make frontend-install && make dev-frontend   # http://localhost:5173，代理 → 9680
```

一键全栈（compose）：

```bash
cp .env.example .env
make compose-up
make compose-down
```

## 默认账号

| 账号 | 密码 | 角色 |
|---|---|---|
| `admin` | admin123 | 系统管理员（代码级注入超管） |

## 冒烟路径

1. 登录 `http://localhost:9680`（`admin / admin123`）。
2. 在「成员查询」按姓名或唯一 ID 检索，例如「宏芹」或 `360702031902690077`，打开人物卡片查看世代、父/祖父关联（括号内为唯一 ID 后 6 位）、事迹、备注与资料来源。
3. 在「统计报表」查看总览、世代分布、分支分布与数据校验问题统计。
4. 在「成谱导出」选择四版式之一（牒记式 / 欧式 / 苏式竖排 / 宗法苏式）生成 PDF，确认封面落款与印刷参数。
5. 在「数据校准」执行问题扫描，确认 R-01 对仍有有效关系引用的人员拦截删除。

## 构建与检查

```bash
make build                 # 后端二进制 → bin/techbase
make frontend-build        # 前端产物 → frontend/dist
make test                  # 单元测试
make lint                  # go vet
make migrate-status        # 迁移状态
```
