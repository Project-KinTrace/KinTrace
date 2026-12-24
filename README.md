> 📚 **Full Documentation**: <https://project-kintrace.github.io/KinTrace/>  
> Specification-driven development: start with [`AGENTS.md`](AGENTS.md); the ontology models are in [`models/`](models/) and the developer guides in [`docs/`](docs/).

# KinTrace

> 简体中文: [README-zh.md](README-zh.md)

[![License](https://img.shields.io/badge/License-MulanPSL--2.0-2E7D32)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](go.mod)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=white)](frontend/package.json)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)](migrations)

[Documentation](https://project-kintrace.github.io/KinTrace/) | [Architecture](#architecture) | [Capabilities](#capabilities) | [Usage](#usage) | [Deployment](#deployment) | [License](#license)

**KinTrace (脉迹) is a clan genealogy and ancestral-hall management B/S system**: a runnable domain application for compiling, verifying, querying and publishing Chinese family genealogy, built on the [opic-techbase](https://github.com/Project-Opic/opic-techbase) scaffold (gopherforge engineering pattern) and the seven-model ontology. It manages the full genealogy lifecycle — person records, kinship relations, families and children, branches, generation-name tables, daughter details, life events, import batches, data-quality issues and replacement entries — and renders print-ready genealogy books in four traditional layouts.

The system answers a recurring question for genealogy compilation: how do you keep 2,757 real person records truthful and traceable? Every imported row carries a unique ID and source-record provenance, every generation is stored as an integer ordinal (parsed from Chinese such as 「十二世」→ 12), child counts are derived read-only from father/child relations, deletions are logical (`flag=0`) with an R-01 guard against removing a person still referenced by a valid relation, and only import batches go through a single human approval gate (submit / approve / reject / return / withdraw).

This repository contains the backend service (Gin), the console frontend (React + Ant Design), business migrations, ontology models (YAML), an OINK documentation site under [`site/`](site/), deployment manifests, and developer documentation.

## Documentation

The official documentation site is built with [OINK](https://oink.pgsty.com/) and published via GitHub Pages:

**<https://project-kintrace.github.io/KinTrace/>**

| Document | Contents |
|---|---|
| [Project Overview](https://project-kintrace.github.io/KinTrace/docs/overview/) | Positioning, real dataset, core capabilities, relationship to opic-techbase |
| [Quick Start](https://project-kintrace.github.io/KinTrace/docs/quickstart/) | Environment, local startup, default accounts, smoke path |
| [Architecture](https://project-kintrace.github.io/KinTrace/docs/architecture/) | Two-unit layout, request path, data plane, seven-model ontology |
| [Data Model](https://project-kintrace.github.io/KinTrace/docs/data-model/) | The ten business objects (OBJ-01~10) and key rules |
| [Genealogy Export](https://project-kintrace.github.io/KinTrace/docs/export/) | Four PDF layouts, person-card contract, print parameters |
| [Deployment](https://project-kintrace.github.io/KinTrace/docs/deployment/) | Build, compose, migrations and the documentation site |
| [FAQ](https://project-kintrace.github.io/KinTrace/docs/faq/) | Common questions on data, rules, approval and export |

## Architecture

KinTrace runs as two units that share a single `internal/service` business layer:

- **`techbase`** — the primary backend. Gin serves the `/api/clan/*` REST surface (40 endpoints) plus `/health` and `/metrics` probes, and hosts the built frontend assets. On startup it runs goose migrations and imports M5 seeds (roles / permissions / menus / accounts) idempotently.
- **`frontend`** — a React SPA (React 19 + Ant Design 6 + Redux Toolkit + Vite) covering eleven genealogy screens plus the persistent AI workspace.

Request path:

- Browser → Gin (`app.port`, default `9680`) → `/api/clan/*` to the clan controllers, `/health` and `/metrics` to probes, everything else to the `frontend/dist` SPA.

Data plane: PostgreSQL 16 (business database `clan_bs`; platform tables `sys_*` / `flow_*` / `audit_logs` / `ai_*` plus the ten clan aggregate tables), Redis (optional, disabled by default), NATS JetStream (optional, `inproc` by default), Temporal (optional, `local` by default). The zero-dependency defaults (`AUTH_MODE=local`, `eventbus.driver=inproc`, `workflow.driver=local`) let the whole system run locally without ZITADEL, Redis, NATS or Temporal.

All business responses use a uniform envelope — `{"returnInfo":{"returnCode","errorMsg"},"data":...}` with `SUC0000` on success, rule violations reported as `SYS1009` (ErrRule) with a Chinese reason, and permission denials as `SYS9103`. Write endpoints are gated by behavior-level permission codes (`PERM-*` from the M5 matrix).

### Capabilities

| Capability | What it does |
|---|---|
| **Person records** | Maintain 2,757 real persons (1,988 male / 769 female) with unique ID, generation ordinal, rank, courtesy name, biography, remark, source provenance and original-image/OCR traceability |
| **Kinship & families** | Father/mother relations, family + family-children groups, derived read-only child counts, lineage tree and relation-graph queries |
| **Branches & generation names** | Three branches (远祖世系 220 / 珠系先祖 143 / 铺背兆昌系 2394), up to 56 generations, the 22-character generation-name poem of the 兆昌 line |
| **Import & approval** | Field-option driven preview, draft save, submit, and a single human approval gate (approve / reject / return / withdraw) for import batches only |
| **Data quality** | Issue scanning, span fix, merge, orphan deletion, rollback and status handling; R-01 blocks deleting a person still referenced by a valid relation |
| **Genealogy export** | Four print layouts — 牒记式 (`card_flow`), 欧式 (`european_grid`), 苏式竖排 (`su_vertical`), 宗法苏式 (`su_classic`) — with a zero-dependency Chinese PDF engine embedding Source Han Serif SC TTF (Type0 / Identity-H), cover, pre/post pages, duplex folding and print parameters |
| **Unified person card** | One `PersonCard` contract shared by PDF and web, with related persons shown as `姓名（唯一ID后6位）` |
| **Reports & AI workspace** | Overview / generation / branch / issue statistics, ontology-registry injection and a read-only SQL tool |

## How KinTrace Relates to Other Tools

KinTrace is a **domain application**, not a replacement for the technology foundation, a database, or an identity provider. It inherits the opic-techbase engineering baseline and layers Chinese genealogy semantics on top.

| Layer | Tools | Relationship |
|---|---|---|
| Engineering baseline | [opic-techbase](https://github.com/Project-Opic/opic-techbase) | Platform-level fork; the baseline carries the technology layer only, while genealogy business semantics belong to this application |
| Engineering model and visual system | [gopherforge](https://github.com/SuperiorChuo/gopherforge) (MIT) | Technology selection and repository layout baseline (inherited via the baseline fork) |
| Documentation site engine | [OINK](https://oink.pgsty.com/) (Hugo Module `github.com/pgsty/oink`) | Data-driven landing page, Docs reading shell, offline search, per-page Markdown and `llms.txt`; built and deployed to GitHub Pages from [`site/`](site/) |
| Identity and authentication | ZITADEL (optional) | OIDC provider; `AUTH_MODE=local` is the zero-dependency local fallback (`admin` / `admin123`) |
| Authorization | Casbin RBAC | Behavior-level permission codes `PERM-*` (M5 permission matrix) |
| Data | PostgreSQL 16 | Holds platform tables and the ten clan aggregate tables; embedded local PostgreSQL is used for offline development |
| Data source | 《铺背罗氏四修族谱》校勘数据 | Real 2,757-person dataset with unique IDs and source-record provenance; no 200-person cap or license-code restriction |

## Repository Map

| Component | Path | Description |
|---|---|---|
| **Backend service** | [`cmd/techbase/`](cmd/techbase) | Composition root inherited from the baseline: config → logging → PostgreSQL (goose) → seeds → Gin → graceful shutdown |
| **HTTP layer** | [`internal/api/`](internal/api) | `routes.go` route table and `clan/` controllers (`/api/clan/*`, ~40 endpoints, writes gated by `PERM-*`), plus `assistant` / `sql` route groups |
| **Business layer** | [`internal/service/clan/`](internal/service/clan) | CRUD, importer, quality, reports, linkage, names, export config/render, PDF engine (`pdf.go`, `pdf_ext.go`), unified person card (`person_card.go`) |
| **Shared libraries** | [`pkg/`](pkg) | Error codes, logging, Redis, tokens, metrics, health checks, graceful shutdown, event bus, workflow wrappers (inherited from the baseline) |
| **Migrations** | [`migrations/`](migrations) | Sequential goose migrations; `000005_clan_business.sql` ~ `000007_export_preset.sql` carry the genealogy DDL and export presets |
| **Ontology models** | [`models/`](models) | Seven-model YAML (M1/M2/M3/M5/M6/M7/MU) + `manifest.json` |
| **Frontend** | [`frontend/`](frontend) | React 19 + Ant Design 6 + Redux Toolkit + Vite; `src/pages/clan/` eleven screens plus the AI workspace |
| **Fonts** | [`resources/fonts/`](resources/fonts) | Source Han Serif SC TTF (Regular / Bold) embedded by the PDF engine |
| **Documentation site** | [`site/`](site/) | OINK (Hugo Module) official docs site, deployed to GitHub Pages |
| **Developer docs** | [`docs/`](docs) | Onboarding, deployment, operations, FAQ (inherited baseline guides) |
| **Deployment** | [`docker-compose.yml`](docker-compose.yml), [`docker-compose.infra.yml`](docker-compose.infra.yml), [`Dockerfile`](Dockerfile) | Application stack and data stack |

## Base Software

Versions are pinned in `go.mod`, `frontend/package.json`, and the Dockerfiles.

### Runtime and infrastructure

| Component | Version | Upstream repository |
|---|---|---|
| Go | 1.27 | <https://github.com/golang/go> |
| PostgreSQL | 16 | <https://github.com/postgres/postgres> |
| Redis | 8 (optional) | <https://github.com/redis/redis> |
| NATS Server | 2.14 (optional) | <https://github.com/nats-io/nats-server> |
| Temporal | 1.29 (optional) | <https://github.com/temporalio/temporal> |
| Node.js | 20+ (build stage) | <https://github.com/nodejs/node> |
| Hugo (docs site) | 0.172+ | <https://github.com/gohugoio/hugo> |
| OINK (docs theme) | pinned in `site/go.mod` | <https://github.com/pgsty/oink> |

### Backend (Go modules)

| Module | Version | Upstream repository |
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

### Frontend (npm)

| Package | Version | Upstream repository |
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

All third-party components above ship under permissive licenses (MIT / Apache-2.0 / BSD). Refer to each upstream repository for the exact terms.

## Usage

### Local Development Environment

Prerequisites: Go 1.27+, Node 20.12+, and a reachable PostgreSQL 16 instance. The zero-dependency defaults need no Redis, NATS, Temporal or ZITADEL.

```bash
# 1) Configure (configs/config.yml, or override via environment variables)
#    database: 127.0.0.1:54329 / clan_bs, app.port: 9680, auth.mode: local

# 2) Start the backend (goose migrations + M5 seeds, idempotent)
make dev          # or go run ./cmd/techbase → http://localhost:9680

# 3) Frontend (development mode)
make frontend-install && make dev-frontend   # http://localhost:5173, proxy → 9680
```

Default account (`AUTH_MODE=local`):

| Account | Password | Role |
|---|---|---|
| `admin` | admin123 | System administrator (super-admin injected at code level) |

One-command full stack (compose):

```bash
cp .env.example .env
make compose-up           # data stack (--wait) → app stack
make compose-down
```

### Building & Checking

```bash
make build                 # backend binary → bin/techbase
make frontend-build        # frontend assets → frontend/dist
make test                  # unit tests
make lint                  # go vet
make migrate-status        # migration status
```

### Docs Site Preview

```bash
cd site
make dev                   # local OINK preview with HUGO_MODULE_REPLACEMENTS
make build                 # production build into site/public
```

## Deployment

Production deployment runs through `make deploy-prod`: it syncs the source to the target host, builds the images there, copies compose and config files, then runs `docker compose up -d`. Migrations and seeds execute automatically when the container starts. The official documentation site is built and published to GitHub Pages by [`.github/workflows/github-pages.yaml`](.github/workflows/github-pages.yaml).

Key environment variables (see the [Deployment Guide](https://project-kintrace.github.io/KinTrace/docs/deployment/) for the full list):

| Variable | Description |
|---|---|
| `APP_PORT` | HTTP port (default `9680`) |
| `DB_HOST/DB_PORT/DB_USER/DB_PASSWORD/DB_NAME/DB_SSLMODE` | PostgreSQL connection |
| `AUTH_MODE` / `JWT_SECRET` | `local` fallback / session secret |
| `EVENTBUS_DRIVER` / `WORKFLOW_DRIVER` | `inproc` / `local` zero-dependency defaults |
| `REDIS_ENABLED` | Redis (optional, disabled by default) |
| `METRICS_ENABLED` | `/metrics` probe |

## Contributing

Before opening a pull request, please confirm:

1. `go build ./...`, `go vet ./...`, and `cd frontend && npm run build` all pass.
2. Any added or changed endpoint keeps the `returnInfo` envelope and OPIC O-ARC error codes intact.
3. Schema changes ship as a new goose migration (never `AutoMigrate`), with a working `Down`.
4. Rule violations (`R-*`) keep their Chinese explanations in the service layer; deletions stay logical (`flag=0`) and respect the R-01 reference guard.

Branch names and commit messages follow `feat|fix|docs|chore(scope): summary`. By submitting a contribution, you agree to license it under the [Mulan PSL v2](LICENSE).

## Roadmap

- **Recently completed**: 2,757-person real dataset import with unique IDs and provenance, ten business objects, four-layout PDF genealogy export with a zero-dependency Chinese font engine, unified person card, data-quality rules, import approval gate, and the OINK documentation site.
- **Next directions**: richer relation-graph and lineage-tree interactions, more generation-name and branch statistics, and continued provenance linking to original scans/OCR.

## Community

- **Issues and suggestions**: open a repository issue with reproduction steps and environment details (version, migration number, deployment mode).

## Security & Support

- **Reporting a vulnerability**: please do not open a public issue; contact the maintainer directly. The security baseline includes Casbin RBAC, `SYS9103` permission denials on writes, a read-only SQL whitelist with forced `LIMIT`, and audit logs for administrative writes.
- **Support scope**: the current `main` branch.

## License

Copyright © 2026 wjluo

This project is licensed under the **Mulan Permissive Software License, Version 2 (Mulan PSL v2)**. The full text is in [`LICENSE`](LICENSE) and is also available at <http://license.coscl.org.cn/MulanPSL2>.

### Third-Party and Ported Code

- **opic-techbase** (Mulan PSL v2): this repository is a platform-level fork; the technology layer inherits the baseline, and the baseline's license continues to apply to that portion.
