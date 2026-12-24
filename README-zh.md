> 📚 **完整工程文档 / Documentation**: <https://project-kintrace.github.io/KinTrace/>  
> 规范驱动开发：开工先读 [`AGENTS.md`](AGENTS.md)，本体模型见 [`models/`](models/)，开发手册见 [`docs/`](docs/)。

# KinTrace · 脉迹

> English: [README.md](README.md)

[![License](https://img.shields.io/badge/License-MulanPSL--2.0-2E7D32)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](go.mod)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=white)](frontend/package.json)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)](migrations)

[文档](https://project-kintrace.github.io/KinTrace/) | [架构](#架构) | [核心能力](#核心能力) | [使用](#使用) | [部署](#部署) | [许可证](#许可证)

**KinTrace（脉迹）是族谱管理与宗祠家谱 B/S 系统**：基于 [opic-techbase](https://github.com/Project-Opic/opic-techbase) 脚手架（gopherforge 工程模式）与七模型本体全量落地的家谱域可运行应用，覆盖人员、亲属关系、家庭与家庭子女、分支房派、字辈表、女儿详情、人生事件、导入批次、数据校验问题与替换词条的完整生命周期，并支持以四种传统版式渲染可印刷的家谱成谱。

系统关注家谱编修的一个核心问题：如何让 2,757 条真实族人记录保持「事实为真、可追溯」？每条导入记录都带唯一 ID 与源记录溯源，世代统一存整数世次（中文「十二世」解析为 12），子嗣数量按父子/父女关系只读派生，删除一律逻辑删除（`flag=0`）且 R-01 拦截仍有有效关系引用的人员，只有导入批次设一道人工审批（提交 / 通过 / 驳回 / 退回修改 / 撤回）。

本仓库包含后端服务（Gin）、控制台前端（React + Ant Design）、业务迁移、本体模型（YAML）、OINK 官方文档站（`site/`）、部署编排与开发文档。

## 文档

官方文档站基于 [OINK](https://oink.pgsty.com/) 构建，经 GitHub Pages 发布：

**<https://project-kintrace.github.io/KinTrace/>**

| 文档 | 内容 |
|---|---|
| [项目定位](https://project-kintrace.github.io/KinTrace/docs/overview/) | 定位、真实数据集、核心能力、与 opic-techbase 的关系 |
| [快速开始](https://project-kintrace.github.io/KinTrace/docs/quickstart/) | 环境、本地启动、默认账号、冒烟路径 |
| [架构](https://project-kintrace.github.io/KinTrace/docs/architecture/) | 两个运行单元、请求链路、数据面、七模型本体 |
| [数据模型](https://project-kintrace.github.io/KinTrace/docs/data-model/) | 十个业务对象（OBJ-01~10）与关键规则 |
| [成谱导出](https://project-kintrace.github.io/KinTrace/docs/export/) | 四版式 PDF、人物卡片契约、印刷参数 |
| [部署指南](https://project-kintrace.github.io/KinTrace/docs/deployment/) | 构建、compose、迁移与文档站 |
| [FAQ](https://project-kintrace.github.io/KinTrace/docs/faq/) | 数据、规则、审批与导出常见问题 |

## 架构

KinTrace 由两个运行单元组成，共享同一套 `internal/service` 业务层：

- **`techbase`** —— 后端主服务。Gin 提供 `/api/clan/*` REST 接口（40 个端点）与 `/health`、`/metrics` 探针，并托管构建后的前端产物；启动时自动执行 goose 迁移与 M5 种子（角色 / 权限 / 菜单 / 账号），全部幂等。
- **`frontend`** —— React SPA（React 19 + Ant Design 6 + Redux Toolkit + Vite），含十一个家谱业务屏与常驻 AI 工作区。

请求链路：

- 浏览器 → Gin（`app.port`，默认 `9680`）→ `/api/clan/*` 到族谱控制器，`/health` 与 `/metrics` 到探针，其余路径返回 `frontend/dist` SPA。

数据面依赖：PostgreSQL 16（业务库 `clan_bs`；平台表 `sys_*` / `flow_*` / `audit_logs` / `ai_*` 之外，另有十个族谱聚合主表）、Redis（可选，默认关闭）、NATS JetStream（可选，默认 `inproc`）、Temporal（可选，默认 `local`）。零依赖默认配置（`AUTH_MODE=local`、`eventbus.driver=inproc`、`workflow.driver=local`）使整套系统无需 ZITADEL、Redis、NATS、Temporal 即可本地运行。

所有业务接口使用统一的 `{"returnInfo":{"returnCode","errorMsg"},"data":...}` 信封，成功码 `SUC0000`；规则违反统一 `SYS1009`（ErrRule）+ 中文原因；权限拒绝 `SYS9103`。写接口按行为级权限码（`PERM-*`，M5 权限矩阵）鉴权。

### 核心能力

| 能力 | 说明 |
|---|---|
| **人员档案** | 维护 2,757 条真实族人（男 1,988 / 女 769），含唯一 ID、整数世代、排行、字号、生平、备注、资料来源与原谱影像/OCR 溯源 |
| **亲属与家庭** | 父母关系、家庭与家庭子女分组、只读派生子嗣数、世系树与关系图谱查询 |
| **分支与字辈** | 三大分支（远祖世系 220 / 珠系先祖 143 / 铺背兆昌系 2394）、最高 56 世、兆昌系 22 字辈「兆万陞天子志绍贡廷士裕经时学名成华国文宏才开」 |
| **导入与审批** | 字段选项驱动的预览、保存草稿、提交审核，仅对导入批次设一道人工审批（通过 / 驳回 / 退回修改 / 撤回） |
| **数据校验** | 问题扫描、跨代修正、合并、孤儿删除、回滚与状态处置；R-01 拦截删除仍有有效关系引用的人员 |
| **成谱导出** | 四版式：牒记式（`card_flow`）、欧式（`european_grid`）、苏式竖排（`su_vertical`）、宗法苏式（`su_classic`）；零依赖中文 PDF 引擎嵌入思源宋体 SC TTF（Type0 / Identity-H），支持封面、前后置页面、对开折痕与印刷参数 |
| **统一人物卡片** | PDF 与网站共用一套 `PersonCard` 契约，关联亲属显示「姓名（唯一ID后6位）」 |
| **统计与 AI 工作区** | 总览 / 世代 / 分支 / 问题统计，本体注册表注入与只读 SQL 工具 |

## 与其他工具的关系

KinTrace 是**家谱域应用**，不替代技术底座、数据库或身份提供方，而是在 opic-techbase 工程基线之上叠加中华家谱语义。

| 层次 | 相关工具 | 关系 |
|---|---|---|
| 工程基线 | [opic-techbase](https://github.com/Project-Opic/opic-techbase) | 平台级 fork：底座仅承载技术设施层，家谱业务语义层归本应用 |
| 工程模式与视觉体系 | [gopherforge](https://github.com/SuperiorChuo/gopherforge)（MIT） | 经基线 fork 继承的技术选型与工程布局基准 |
| 文档站引擎 | [OINK](https://oink.pgsty.com/)（Hugo Module `github.com/pgsty/oink`） | 数据驱动落地页、Docs 阅读外壳、离线搜索、每页 Markdown 与 `llms.txt`；由 `site/` 构建并发布到 GitHub Pages |
| 身份与认证 | ZITADEL（可选） | OIDC 身份提供方；`AUTH_MODE=local` 为零依赖本地回退（`admin` / `admin123`） |
| 授权 | Casbin RBAC | 行为级权限码 `PERM-*`（M5 权限矩阵） |
| 数据 | PostgreSQL 16 | 承载平台表与十个族谱聚合主表；本地离线开发使用内嵌 PostgreSQL |
| 数据来源 | 《铺背罗氏四修族谱》校勘数据 | 2,757 人真实数据集，含唯一 ID 与源记录溯源；不设 200 人上限或授权码限制 |

## 仓库结构

| 组件 | 路径 | 说明 |
|---|---|---|
| **后端服务** | [`cmd/techbase/`](cmd/techbase) | 组合根（继承基线）：配置 → 日志 → PostgreSQL（goose）→ 种子 → Gin → 优雅退出 |
| **HTTP 层** | [`internal/api/`](internal/api) | `routes.go` 路由表与 `clan/` 控制器（`/api/clan/*` 约 40 端点，写接口挂 `PERM-*`），以及 `assistant` / `sql` 路由组 |
| **业务层** | [`internal/service/clan/`](internal/service/clan) | CRUD、导入、校验、报表、联动、命名、导出配置与渲染、PDF 引擎（`pdf.go` / `pdf_ext.go`）、统一人物卡片（`person_card.go`） |
| **共享库** | [`pkg/`](pkg) | 错误码、日志、Redis、令牌、指标、健康检查、优雅退出、事件总线、工作流封装（继承基线） |
| **数据库迁移** | [`migrations/`](migrations) | goose 序号迁移；`000005_clan_business.sql` ~ `000007_export_preset.sql` 为家谱业务 DDL 与导出预设 |
| **本体模型** | [`models/`](models) | 七模型 YAML（M1/M2/M3/M5/M6/M7/MU）+ `manifest.json` |
| **前端** | [`frontend/`](frontend) | React 19 + Ant Design 6 + Redux Toolkit + Vite；`src/pages/clan/` 十一个业务屏 + AI 工作区 |
| **字体资源** | [`resources/fonts/`](resources/fonts) | 思源宋体 SC TTF（Regular / Bold），由 PDF 引擎嵌入 |
| **文档站** | [`site/`](site/) | OINK（Hugo Module）官方文档站，发布到 GitHub Pages |
| **开发手册** | [`docs/`](docs) | 入门、部署、运维、FAQ（继承基线手册） |
| **部署编排** | [`docker-compose.yml`](docker-compose.yml)、[`docker-compose.infra.yml`](docker-compose.infra.yml)、[`Dockerfile`](Dockerfile) | 应用栈与数据栈 |

## 基础软件依赖

版本以 `go.mod`、`frontend/package.json` 与 Dockerfile 为准。

### 运行时与基础设施

| 组件 | 版本 | 上游仓库 |
|---|---|---|
| Go | 1.27 | <https://github.com/golang/go> |
| PostgreSQL | 16 | <https://github.com/postgres/postgres> |
| Redis | 8（可选） | <https://github.com/redis/redis> |
| NATS Server | 2.14（可选） | <https://github.com/nats-io/nats-server> |
| Temporal | 1.29（可选） | <https://github.com/temporalio/temporal> |
| Node.js | 20+（构建阶段） | <https://github.com/nodejs/node> |
| Hugo（文档站） | 0.172+ | <https://github.com/gohugoio/hugo> |
| OINK（文档主题） | 固定见 `site/go.mod` | <https://github.com/pgsty/oink> |

### 后端（Go 模块）

| 模块 | 版本 | 上游仓库 |
|---|---|---|
| `github.com/gin-gonic/gin` | v1.12.0 | <https://github.com/gin-gonic/gin> |
| `gorm.io/gorm` | v1.31.0 | <https://github.com/go-gorm/gorm> |
| `gorm.io/driver/postgres` | v1.6.0 | <https://github.com/go-gorm/postgres> |
| `github.com/pressly/goose/v3` | v3.27.3 | <https://github.com/pressly/goose> |
| `github.com/golang-jwt/jwt/v5` | v5.3.0 | <https://github.com/golang-jwt/jwt> |
| `github.com/redis/go-redis/v9` | v9.22.0 | <https://github.com/redis/go-redis> |
| `github.com/nats-io/nats.go` | v1.54.0 | <https://github.com/nats-io/nats.go> |
| `go.temporal.io/sdk` | v1.49.0 | <https://github.com/temporalio/sdk-go> |
| `go.uber.org/zap` | v1.28.0 | <https://github.com/uber-go/zap> |
| `gopkg.in/yaml.v3` | v3.0.1 | <https://github.com/go-yaml/yaml> |

### 前端（npm）

| 包 | 版本 | 上游仓库 |
|---|---|---|
| `react` / `react-dom` | 19 | <https://github.com/facebook/react> |
| `antd` | 6 | <https://github.com/ant-design/ant-design> |
| `@reduxjs/toolkit` | 2.5 | <https://github.com/reduxjs/redux-toolkit> |
| `react-router-dom` | 7.2 | <https://github.com/remix-run/react-router> |
| `@xyflow/react` | 12.3 | <https://github.com/xyflow/xyflow> |
| `axios` | 1.8 | <https://github.com/axios/axios> |
| `xlsx` | 0.18.5 | <https://github.com/SheetJS/sheetjs> |
| `vite` | 8 | <https://github.com/vitejs/vite> |
| `typescript` | 5.8 | <https://github.com/microsoft/TypeScript> |

以上第三方组件均采用宽松许可证（MIT / Apache-2.0 / BSD），具体条款见各上游仓库。

## 使用

### 本地开发环境

前置条件：Go 1.27+、Node 20.12+ 与可达的 PostgreSQL 16 实例。零依赖默认配置无需 Redis、NATS、Temporal 或 ZITADEL。

```bash
# 1) 配置（configs/config.yml，或通过环境变量覆盖）
#    数据库：127.0.0.1:54329 / clan_bs，app.port: 9680，auth.mode: local

# 2) 启动后端（goose 迁移 + M5 种子，幂等）
make dev          # 或 go run ./cmd/techbase → http://localhost:9680

# 3) 前端（开发模式）
make frontend-install && make dev-frontend   # http://localhost:5173，代理 → 9680
```

默认账号（`AUTH_MODE=local`）：

| 账号 | 密码 | 角色 |
|---|---|---|
| `admin` | admin123 | 系统管理员（代码级注入超管） |

一键全栈（compose）：

```bash
cp .env.example .env
make compose-up           # 数据栈（--wait）→ 应用栈
make compose-down
```

### 构建与检查

```bash
make build                 # 后端二进制 → bin/techbase
make frontend-build        # 前端产物 → frontend/dist
make test                  # 单元测试
make lint                  # go vet
make migrate-status        # 迁移状态
```

### 文档站预览

```bash
cd site
make dev                   # 本地 OINK 预览（HUGO_MODULE_REPLACEMENTS）
make build                 # 生产构建 → site/public
```

## 部署

生产部署通过 `make deploy-prod` 执行：同步源码到目标主机、在目标机构建镜像、拷贝 compose 与配置文件，然后 `docker compose up -d`；容器启动时自动执行迁移与种子。官方文档站由 [`.github/workflows/github-pages.yaml`](.github/workflows/github-pages.yaml) 构建并发布到 GitHub Pages。

关键环境变量（完整列表见[部署指南](https://project-kintrace.github.io/KinTrace/docs/deployment/)）：

| 变量 | 说明 |
|---|---|
| `APP_PORT` | HTTP 端口（默认 `9680`） |
| `DB_HOST/DB_PORT/DB_USER/DB_PASSWORD/DB_NAME/DB_SSLMODE` | PostgreSQL 连接 |
| `AUTH_MODE` / `JWT_SECRET` | `local` 回退 / 会话密钥 |
| `EVENTBUS_DRIVER` / `WORKFLOW_DRIVER` | `inproc` / `local` 零依赖默认 |
| `REDIS_ENABLED` | Redis（可选，默认关闭） |
| `METRICS_ENABLED` | `/metrics` 探针 |

## 贡献

提交 PR 前请确认：

1. `go build ./...`、`go vet ./...` 与 `cd frontend && npm run build` 均通过。
2. 增删改接口保持 `returnInfo` 信封与 OPIC O-ARC 错误码不变。
3. 表结构变更以新的 goose 迁移提交（禁止 `AutoMigrate`），并提供可用的 `Down`。
4. 规则违反（`R-*`）在服务层保留中文说明；删除保持逻辑删除（`flag=0`）并遵守 R-01 引用拦截。

分支名与提交信息遵循 `feat|fix|docs|chore(scope): summary`。提交贡献即表示同意以 [Mulan PSL v2](LICENSE) 授权。

## 路线图

- **近期完成**：2,757 人真实数据集导入（含唯一 ID 与溯源）、十个业务对象、四版式 PDF 成谱（零依赖中文字体引擎）、统一人物卡片、数据校验规则、导入审批闸门与 OINK 文档站。
- **后续方向**：更丰富的关系图谱与世系树交互、更多字辈与分支统计、持续完善原谱影像/OCR 溯源关联。

## 社区

- **问题与建议**：提交仓库 issue，并附复现步骤与环境信息（版本、迁移号、部署方式）。

## 安全与支持

- **漏洞报告**：请勿公开 issue，直接联系维护者。安全基线包括 Casbin RBAC、写接口 `SYS9103` 权限拒绝、只读 SQL 白名单与强制 `LIMIT`、管理写操作审计日志。
- **支持范围**：当前 `main` 分支。

## 许可证

Copyright © 2026 wjluo

本项目采用 **木兰宽松许可证，第 2 版（Mulan PSL v2）** 授权，全文见 [`LICENSE`](LICENSE)，亦可见 <http://license.coscl.org.cn/MulanPSL2>。

### 第三方与移植代码

- **opic-techbase**（Mulan PSL v2）：本仓库为平台级 fork，技术设施层继承基线，基线的许可证继续适用于该部分。
