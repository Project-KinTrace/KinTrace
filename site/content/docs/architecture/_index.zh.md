---
title: 架构
linkTitle: 架构
weight: 3
description: >-
  两个运行单元、请求链路、数据面与七模型本体。
---

## 两个运行单元

KinTrace 由两个运行单元组成，共享同一套 `internal/service` 业务层：

- **`techbase`** —— 后端主服务。Gin 提供 `/api/clan/*` REST 接口（约 40 个端点）与 `/health`、`/metrics` 探针，并托管构建后的前端产物；启动时自动执行 goose 迁移与 M5 种子（角色 / 权限 / 菜单 / 账号），全部幂等。
- **`frontend`** —— React SPA（React 19 + Ant Design 6 + Redux Toolkit + Vite），含十一个家谱业务屏与常驻 AI 工作区。

## 请求链路

浏览器 → Gin（`app.port`，默认 `9680`）→ `/api/clan/*` 到族谱控制器，`/health` 与 `/metrics` 到探针，其余路径返回 `frontend/dist` SPA。

所有业务接口使用统一的 `{"returnInfo":{"returnCode","errorMsg"},"data":...}` 信封：

- 成功码 `SUC0000`
- 规则违反 `SYS1009`（ErrRule）+ 中文原因
- 权限拒绝 `SYS9103`

写接口按行为级权限码（`PERM-*`，M5 权限矩阵）鉴权。

## 数据面

- **PostgreSQL 16**（业务库 `clan_bs`）：平台表 `sys_*` / `flow_*` / `audit_logs` / `ai_*`，以及十个族谱聚合主表。
- **Redis**（可选，默认关闭）
- **NATS JetStream**（可选，默认 `inproc`）
- **Temporal**（可选，默认 `local`）

## 七模型本体

`models/` 目录保存七模型 YAML 与 `manifest.json`：

| 模型 | 文件 | 职责 |
|---|---|---|
| M1 对象模型 | `m1-object-model.yaml` | 聚合与对象定义，alias 经 toSnake 映射为物理表名并进入 SQL 白名单 |
| M2 行为模型 | `m2-behavior-model.yaml` | 行为与功能点 |
| M3 规则模型 | `m3-rule-model.yaml` | 业务规则与约束（INV / R） |
| M5 角色权限 | `m5-actor-model.yaml` | 角色、权限码与菜单 |
| M6 流程模型 | `m6-flow-model.yaml` | 审批流（导入批次审批） |
| M7 报表模型 | `m7-report-model.yaml` | 统计报表 |
| MU 界面模型 | `mu-ui-model.yaml` | 界面与品牌 |

`internal/pkg/ontology/registry.go` 支持 `model_type = OBJECT/BEHAVIOR/RULE/ACTOR/FLOW/REPORT/UI`。

## 目录结构

| 路径 | 说明 |
|---|---|
| `cmd/techbase/` | 组合根：配置 → 日志 → PostgreSQL（goose）→ 种子 → Gin → 优雅退出 |
| `internal/api/` | `routes.go` 路由表与 `clan/` 控制器 |
| `internal/service/clan/` | CRUD、导入、校验、报表、联动、命名、导出与 PDF 引擎、统一人物卡片 |
| `migrations/` | goose 序号迁移，`000005`~`000007` 为家谱业务 DDL 与导出预设 |
| `frontend/src/pages/clan/` | 十一个业务屏与 AI 工作区 |
| `resources/fonts/` | 思源宋体 SC TTF（PDF 引擎嵌入） |
| `site/` | OINK 官方文档站 |
