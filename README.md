# Asaka Demo

[![CI](https://github.com/qalainau/asaka-demo/actions/workflows/ci.yml/badge.svg)](https://github.com/qalainau/asaka-demo/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

**Standalone 10,000-row demo application for [Asaka](https://github.com/qalainau/asaka)** — a server-driven admin panel framework for [Laravel Go](https://github.com/laravel/go) + PostgreSQL + Inertia v3 + React.

**[Live Demo (demo.asakago.com/admin)](https://demo.asakago.com/admin)** · **[Asaka Core Package](https://github.com/qalainau/asaka)** · **[Documentation](https://asakago.com/docs)**

![Asaka Dashboard](docs/dashboard.png)

![Asaka Orders Table](docs/screenshot.png)

## What's Inside

This repository is a complete, runnable Laravel Go application that imports `github.com/qalainau/asaka` (v0.63.0) as a regular Go module (`go.mod`), installs it as a package (`asaka.Package`) and demonstrates Asaka Core features out of the box. The panel has no login (`WithoutAuth()`) because this is a public demo; a real app needs its own access control.

- **10,000 seeded PostgreSQL rows** (`Orders`, `Customers`, `ActivityLogs`, plus a full 20-field `FormDemos` showcase)
- **Live Dashboard** with KPI stats & revenue charts
- **CRUD tables & dedicated pages** (List with tabs, Create, View / Infolist, Edit, Soft Deletes, Row Reordering)
- **BelongsTo relations**, inline cell editing, query builder filters, relation manager tabs
- **`Cmd+K` global search**, EN/JA i18n, dark mode
- **Real-time SSE notifications**, async CSV import/export, and native Go PDF export (`export.pdf` & `{id}/pdf`)
- **Form contract checks**: a Go test and a Playwright spec that check the form definitions and run generated form scenarios (nothing is submitted)
- **Feature tests (PostgreSQL)** and **Playwright E2E smoke tests**

> **Note:** The hosted preview at `demo.asakago.com/admin` also showcases optional commercial Pro views (Sheet, Pivot, Scheduler, Shift, Kanban, SplitView, Flow) which are maintained separately. Everything in Asaka Core is MIT and included here.

## Prerequisites

- **Go 1.27+**
- **Node.js 22+**
- **PostgreSQL 16+**

## Run Locally

```bash
git clone https://github.com/qalainau/asaka-demo.git
cd asaka-demo
cp .env.example .env
# Point DATABASE_URL in .env to your local PostgreSQL database

npm install && npm run build
go run . migrate --seed
go run .
```

Open `http://127.0.0.1:8000/admin`.

### Run with Laravel Herd

Laravel Herd 2.4 or later serves Laravel for Go apps. After running `cp .env.example .env`, pointing `DATABASE_URL` at a local PostgreSQL database, and running `npm install` and `go run . migrate --seed`, run this in the project folder:

```bash
herd link asaka-demo
```

`herd link` rewrites `APP_URL` in `.env` to the `.test` address. Open `http://asaka-demo.test/admin`.

When the site is first visited, Herd starts `laravel dev`: the server, a queue worker, and the Vite dev server. It rebuilds the Go server when a `.go` file, `go.mod`, `go.sum`, or `.env` changes.

```bash
# Stop the processes
herd processes:stop app

# Read their output
herd processes:output app
```

### Useful Commands

```bash
# Verify registered Asaka resources against your live PostgreSQL, MySQL, or SQLite schema
go run . asaka:doctor
go run . asaka:doctor --json

# Refresh the version-matched Asaka AI agent skill (.agents/skills/asaka/SKILL.md)
go run . asaka:skill

# Re-sync embedded Core React/TypeScript UI stubs & Agent Skill from github.com/qalainau/asaka
go run github.com/qalainau/asaka/cmd/asaka@v0.63.0 install --force
```

## Testing

```bash
# Go vet & PostgreSQL feature tests
go vet ./...
go test -count=1 ./tests/...

# Frontend typecheck & production build
npm run types:check && npm run build

# Playwright E2E smoke tests against a running app
E2E_BASE_URL=http://127.0.0.1:8000 npm run test:e2e
```

### Form contract checks

```bash
go test -count=1 -run Contract ./tests/feature          # Go check: definitions, invalid creates, hidden fields
ASAKA_CONTRACT=1 go run .                               # serve /admin/_contract/manifest.json for the browser spec
E2E_BASE_URL=http://127.0.0.1:8000 npx playwright test e2e/contract.spec.ts
```

## License

MIT

---

Built in Asaka, Japan.
