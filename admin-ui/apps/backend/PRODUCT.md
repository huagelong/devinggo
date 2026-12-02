# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

- **Primary users — Open-source framework adopters (backend & full-stack developers):** Engineers building enterprise admin systems on top of GoFrame v2.10 + PostgreSQL + Redis/Asynq + Vue 3 (Vue Vben Admin 5 / TDesign Vue Next). They clone DevingGo as a production starter and repeatedly extend it with new business modules, CRUD screens, async workers, and scheduled jobs—often using AI-assisted Vibe Coding skills (`devinggo-generator`, `devinggo-project-init`).

## Product Purpose

DevingGo is an integrated GoFrame + Vue 3 enterprise development framework and administration console. It exists to eliminate boilerplate across authentication, RBAC/data-scope authorization, system configuration, task scheduling, monitoring, and full-stack CRUD scaffolding so developers can ship maintainable business modules rapidly. Success means a developer can stand up the console, generate or customize a module end to end, and trust the admin UI as a clean, consistent reference implementation without fighting layout breakage or rebuilding core system pages.

## Positioning

Unlike generic frontend-only admin templates or backend-only Go boilerplates, DevingGo pairs a modular GoFrame v2.10 backend (API → Controller → Logic → Service → DAO, PostgreSQL, Redis, Asynq, Pusher WebSocket, OpenTelemetry) with an embedded Vben 5 + TDesign Vue Next console and first-class AI code-generation skills (`.agents/skills/`) that keep generated backend endpoints, migrations, permissions, and frontend CRUD screens aligned.

## Operating Context

- **Primary environment:** Desktop web browser used during local development (`admin-ui` Vite dev server on `:5999` proxying GoFrame API on `:8070`) and production deployment (embedded or Nginx-served SPA backed by the GoFrame binary).
- **Core workflows:**
  - System administration: users, departments, posts, roles, menus, dictionaries, system config groups, apps, and APIs (RBAC + data scope).
  - Operations & observability: Cron scheduled tasks (`crontab`), Asynq queue monitor, database/cache/server/online-user/Pusher monitoring, and operation/login/API logs.
  - Developer tooling: code generator (`system/code`), data maintenance (`system/dataMaintain`), and AI Skill-driven CRUD/module/worker generation.
- **Repository architecture:** Backend and frontend share one repository (`modules/` in Go, `admin-ui/apps/backend/` in Vue 3 + TypeScript). Development happens on the `dev` branch; `master` holds verified releases.

## Capabilities and Constraints

- **Multi-tab workspace (binding):** Retain the multi-tab navigation bar (Tabbar) for switching across open management views.
- **Full data visibility in tables (binding):** Retain all existing data columns on system CRUD tables rather than stripping fields from default table schemas; optimize ergonomics through filter/layout polish and column settings rather than removing data capabilities.
- **Backend & generator contract (binding):** Preserve existing GoFrame API conventions (`{ code, message, data, timestamp }`, JWT auth, RBAC + menu permission checks, paired `up/down` migrations) and keep frontend CRUD patterns compatible with `devinggo-generator` output.
- **Technical foundation:** Vue 3, TypeScript, Pinia, Vue Router, Vue Vben Admin 5 monorepo (`@vben/*`), TDesign Vue Next (`tdesign-vue-next`), Tailwind CSS, ECharts, CodeMirror, TinyMCE, Pusher JS, and `zh-CN` / `en-US` localization.
- **Deliberately undecided:** Formal external accessibility certification target (not established yet); public marketing/landing surface scope (currently only the authenticated admin console and login screen exist).

## Brand Commitments

- **Name:** `DevingGo` (preserve exact capitalization in user-facing product chrome rather than lowercase `devinggo`).
- **Assets:** Brand mark at `admin-ui/apps/backend/public/logo.svg` (canonical copy at `docs/logo.svg`).
- **Voice:** Direct, technical, developer-oriented, and pragmatic—clear labels and operational terminology over marketing fluff.
- **Binding visual anchor (user-confirmed):** Classic Arco Design Pro dark-sidebar administration aesthetic (`#1D2129` dark sidebar with `#165DFF` active highlight, light `#F5F6F8` content canvas, unified flat cards, clear separation between inputs and buttons).

## Evidence on Hand

- Project overview, architecture, and feature list: `README.md`
- Engineering & branch rules: `AGENTS.md`
- Brand logo asset: `admin-ui/apps/backend/public/logo.svg` and `docs/logo.svg`
- Admin console application: `admin-ui/apps/backend/src/` (login, dashboard analytics/workspace/profile/message, system RBAC/CRUD, code generator, config, crontab, logs, and server/db/cache/queue/pusher monitors)
- Bilingual locale bundles: `admin-ui/apps/backend/src/locales/langs/zh-CN/` and `admin-ui/apps/backend/src/locales/langs/en-US/`
- AI scaffolding skills: `.agents/skills/devinggo-generator/` and `.agents/skills/devinggo-project-init/`
- **Absences not to fabricate:** No customer testimonials, case studies, pricing tiers, SLA claims, or benchmark numbers exist in the repository.

## Product Principles

1. **Reference-grade consistency for generated code:** Every built-in system page serves as the template developers and AI generators copy; patterns must be uniform and predictable across modules.
2. **Operational clarity over ornament:** Developers and administrators use the console to inspect state, filter records, and execute mutations quickly—hierarchy, scanability, and safe confirmation matter more than decorative flourish.
3. **Preserve full capability without visual clutter:** Keep multi-tab navigation and full column access intact, while eliminating redundant chrome and layout friction around them.
4. **Simple, maintainable engineering:** Prefer clean tokens and shared components over scattered overrides, so teams customizing DevingGo can evolve the UI without fighting brittle CSS layers.
