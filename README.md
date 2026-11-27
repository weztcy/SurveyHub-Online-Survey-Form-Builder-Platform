# SurveyHub - Online Survey & Form Builder Platform

![Project Banner](screenshots/banner.webp)

![Project Type](https://img.shields.io/badge/Project_Type-Full--Stack-blue)
![Primary Language](https://img.shields.io/badge/Primary_Language-Go_%26_TypeScript-blue)
![Framework](https://img.shields.io/badge/Framework-Vue_3_%26_Go_HTTP-orange)
![Runtime / Platform](https://img.shields.io/badge/Runtime_%2F_Platform-Go_%26_Node.js-green)
![Package Manager](https://img.shields.io/badge/Package_Manager-npm_%26_Go_Modules-red)
![Build Tool](https://img.shields.io/badge/Build_Tool-Vite-purple)
![Database](https://img.shields.io/badge/Database-SQLite_%26_PostgreSQL-informational)
![Project Status](https://img.shields.io/badge/Project_Status-Production--Ready-success)
![Project Year](https://img.shields.io/badge/Project_Year-2026-blue)
![License](https://img.shields.io/badge/License-MIT-yellow)

## Project Overview

SurveyHub is a full-stack online survey and form builder platform engineered to manage the complete lifecycle of data collection—from collaborative form authoring and controlled publishing to public response capture, timezone-aware analytics, and asynchronous tabular exports. It addresses common reliability pitfalls in web survey tools, including concurrent draft editing conflicts, schema drift corrupting historical answers, duplicate submissions on unstable networks, and overly broad team permissions. By pairing a responsive Vue 3 TypeScript single-page application with a concurrency-safe Go REST API backed by SQLite or PostgreSQL, SurveyHub provides isolated multi-workspace operations without external auth dependencies.

## Key Features

- **Three-Pane Visual Survey Builder**: Author forms with 9 question types (`short`, `paragraph`, `multiple`, `checkbox`, `dropdown`, `rating`, `scale`, `date`, and `file`), live reordering, per-question validation rules, and optimistic `revision` conflict detection (`409`).
- **Immutable Version Snapshots**: Separate working drafts from published form definitions so public respondents always interact with a locked `version_id` while historical responses retain full question snapshots.
- **Idempotent Public Submissions & Private Uploads**: Enforce `Idempotency-Key` request fingerprinting, transactional response limits, active collection windows, magic-byte file signature verification (`PDF`, `PNG`, `JPG`, `TXT` up to 5 MB), and 24-hour orphan upload cleanup.
- **Multi-Workspace RBAC & Team Invitations**: Isolate surveys across workspaces with `Owner`, `Editor`, and `Analyst` roles, granular `can_publish`, `can_read`, and `can_export` flags, survey-level assignment scoping, and email-verified team invitations.
- **Timezone-Aware Analytics & Asynchronous Exports**: Compute response trends (`day`, `week`, `month`), per-question distributions, means, and medians in workspace timezones, alongside background CSV (with formula-injection escaping and UTF-8 BOM) and OOXML XLSX exports.
- **Templates Gallery & Platform Administration**: Bootstrap surveys from 6 categorized starter templates, embed public forms via `<iframe>`, and manage platform-wide accounts, metrics, and audit logs from the admin console.

## Tech Stack

| Category | Technology | Purpose |
|---|---|---|
| Frontend Framework | Vue 3 & Vue Router | Reactive single-page interface, client-side routing, and route guards |
| Frontend Language | TypeScript | Strict type contracts across API clients, state, and form schemas |
| Build Tool & Icons | Vite & Lucide Vue Next | Fast HMR development, production bundling, and UI iconography |
| Backend Language & HTTP | Go (`net/http`) | High-concurrency REST API, middleware, validation, and export workers |
| Database Drivers | `modernc.org/sqlite` & `pgx/v5` | Dual-engine persistence supporting zero-config SQLite WAL and PostgreSQL |
| Security & Crypto | `golang.org/x/crypto` & SHA-256 | Bcrypt password hashing, HttpOnly session token hashing, and idempotency keys |
| Reverse Proxy & Containers | Nginx & Docker Compose | Same-origin `/api/` reverse proxy, CSP headers, and multi-service orchestration |
| Development Mail | Mailpit & Local `.eml` Outbox | Captures password reset and invitation emails in local development |

## Application Architecture

Browser clients load the Vue 3 TypeScript SPA and issue same-origin requests to `/api/v1`, proxied by Vite in local development or Nginx in containerized deployments. The Go backend applies security headers, `PUBLIC_ORIGIN` validation on mutations, and per-IP rate limiting before routing requests to domain handlers for auth, workspaces, survey builder/publishing, public submissions, analytics, exports, and administration. State mutations execute inside serialized database transactions (`sync.Mutex` for SQLite WAL and `SELECT ... FOR UPDATE` coordinator locks for PostgreSQL), while uploaded files and generated exports reside in private filesystem storage referenced by SQL metadata.

```mermaid
flowchart LR
    B["Browser / Respondent"] --> P["Vite Dev Proxy or Nginx"]
    P --> SPA["Vue 3 + TypeScript SPA"]
    P --> API["Go HTTP Server (/api/v1)"]
    API --> MW["Origin Check & Rate Limiter"]
    MW --> SVC["Domain Handlers & RBAC"]
    SVC --> TX["Transactional Store (Mutex / FOR UPDATE)"]
    TX --> DB[("SQLite WAL or PostgreSQL")]
    SVC --> FS[("Private Data Dir: Uploads, Exports, .eml")]
    SVC --> EXP["Async CSV / XLSX Export Worker"]
```

## Screenshots / Preview

### 1. Authentication & Demo Workspace Login
![Authentication Screen](screenshots/image1.webp)
The split-screen authentication page presents SurveyHub's editorial branding alongside email/password sign-in, password recovery, registration links, and one-click demo logins for Owner, Editor, and Analyst roles.

### 2. Public Respondent Form
![Public Survey Form](screenshots/image2.webp)
Respondents open published surveys via `/s/:token` without creating an account, completing clearly numbered question cards covering short text, star ratings, multiple choice, and checkboxes.

### 3. Workspace Overview Dashboard
![Workspace Overview Dashboard](screenshots/image3.webp)
The workspace overview aggregates total surveys, collected responses, active live forms, and team member counts alongside an interactive UTC response trend chart and recent survey shortcuts.

### 4. Survey Catalog — All Surveys
![Survey Catalog All Surveys](screenshots/image4.webp)
The survey management catalog lists all workspace forms with status filter tabs, title search, sorting controls, grid/list layout toggles, and live response counters per card.

### 5. Survey Catalog — Published Surveys
![Survey Catalog Published Filter](screenshots/image5.webp)
Filtering by `Published` isolates surveys currently deployed to public or private respondent endpoints, showing category labels, response totals, and last-updated dates.

### 6. Survey Catalog — Draft Surveys
![Survey Catalog Draft Filter](screenshots/image6.webp)
The `Draft` tab surfaces unpublished forms under active authoring so editors can refine questions and validation constraints before generating an immutable public version.

### 7. Survey Catalog — Closed Surveys
![Survey Catalog Closed Filter](screenshots/image7.webp)
The `Closed` view tracks forms that have stopped accepting new submissions while keeping their collected responses, analytics, and export history intact.

### 8. Survey Catalog — Archived Surveys
![Survey Catalog Archived Filter](screenshots/image8.webp)
Archived surveys remain accessible in a read-only state for historical reference and can be restored back to `Draft` status by workspace owners when needed.

### 9. Three-Pane Survey Builder
![Three-Pane Survey Builder](screenshots/image9.webp)
The builder organizes authoring into a 9-type question palette on the left, an interactive question canvas in the center, and a per-question validation inspector on the right, paired with preview and version publishing actions.

### 10. Isolated Draft Preview Mode
![Draft Survey Preview](screenshots/image10.webp)
Clicking Preview launches a full-screen rendering of the latest saved draft definition with a dismissible top bar so authors can verify layout and field ordering without recording test submissions.

### 11. Responses Table & Export Controls
![Responses Management Panel](screenshots/image11.webp)
Authorized team members inspect individual submissions filtered by workspace-timezone date ranges, view version badges and answer summaries, and trigger background CSV or XLSX exports.

### 12. Survey Analytics Dashboard
![Survey Analytics Panel](screenshots/image12.webp)
The analytics tab visualizes daily, weekly, or monthly response rhythms and summarizes total, first, and latest response timestamps within the selected date window.

### 13. Survey Collection & Access Settings
![Survey Settings Panel](screenshots/image13.webp)
Owners and permitted editors configure active collection start/end schedules in UTC with browser-timezone hints, enforce maximum response limits, toggle public availability, and customize confirmation messages.

### 14. Distribution & Embed Sharing
![Survey Distribution Panel](screenshots/image14.webp)
The share view displays real-time acceptance status, a one-click copyable public URL, a direct form launch link, and a responsive `<iframe>` embed snippet for external websites.

### 15. Categorized Templates Gallery
![Survey Templates Gallery](screenshots/image15.webp)
Users can browse six pre-built templates filtered by domain category—such as Customer Experience, Human Resources, Events, and Product Research—preview questions, or clone them into a new draft.

### 16. Team & Role-Based Access Management
![Team & Access Management](screenshots/image16.webp)
Workspace owners invite collaborators, assign Editor or Analyst roles, toggle granular `Publish`, `View Responses`, and `Export` permissions, and restrict members to specific assigned surveys.

### 17. Account & Workspace Settings
![Account and Workspace Settings](screenshots/image17.webp)
Users update profile names and passwords, provision additional isolated workspaces, review the 30-day soft-delete retention policy, or delete owned workspaces.

### 18. Analyst Role-Scoped Analytics View
![Analyst Workspace View](screenshots/image18.webp)
When signed in as an Analyst, the workspace interface tailors navigation and metrics to read-only survey performance and response insights while hiding administrative and builder controls.

### 19. Platform Administration Console
![Platform Administration Console](screenshots/image19.webp)
Platform administrators monitor global user, workspace, survey, and response totals, search accounts across the platform, and manage user activation states.

### 20. Account Deactivation Confirmation Modal
![Deactivate Account Confirmation Modal](screenshots/image20.webp)
Critical administrative actions require explicit confirmation through a modal dialog warning that disabling an account immediately invalidates active sessions and protected API access.

## Prerequisites

- **Go** `1.25.0+` (for building or running the backend API from source; `backend/bin/surveyhub.exe` is also included for Windows)
- **Node.js** `20+` and **npm** (for installing frontend dependencies and running Vite / TypeScript checks)
- **Docker & Docker Compose** (optional, required only for containerized PostgreSQL + Mailpit deployment)

## Installation & Setup

1. Clone the repository and enter the project directory:
   ```bash
   git clone https://github.com/weztcy/SurveyHub-Online-Survey-Form-Builder-Platform.git
   cd "SurveyHub - Online Survey & Form Builder Platform"
   ```

2. Install frontend dependencies:
   ```bash
   cd frontend
   npm ci
   cd ..
   ```

3. Build the Go backend binary and verify module dependencies:
   ```bash
   cd backend
   go mod download
   go build -o bin/surveyhub ./cmd/server
   cd ..
   ```

4. Optionally configure environment variables from the provided templates:
   ```bash
   cp .env.example .env
   cp backend/.env.example backend/.env
   ```

## Usage

SurveyHub can be launched locally with SQLite persistence using the PowerShell helper scripts on Windows or manual backend/frontend terminals on any OS.

1. **Quick start on Windows (starts seeded backend on `:8080` and Vite on `:5173`):**
   ```powershell
   .\start.ps1
   ```
   Open `http://localhost:5173` and sign in with the seeded demo owner (`dimas@surveyhub.demo` / `SurveyHub2026!`) or use the quick-login buttons on `/login`. Stop both services with `.\stop.ps1`.

2. **Manual start (cross-platform):**
   ```bash
   # Terminal 1 — Backend API with SQLite and demo seed
   cd backend
   go run ./cmd/server -seed

   # Terminal 2 — Frontend Vite dev server
   cd frontend
   npm run dev
   ```

3. **Administrative CLI flags (run from `backend/`):**
   ```bash
   # Consistent SQLite WAL snapshot backup
   go run ./cmd/server -backup ./surveyhub-backup.db

   # Permanently purge soft-deleted surveys older than 30 days
   go run ./cmd/server -purge
   ```

## Environment Variables

The Go server reads process environment variables directly (`backend/.env.example`) while Docker Compose reads root `.env` (`PUBLIC_ORIGIN` and `POSTGRES_PASSWORD`).

| Variable | Description | Example |
|---|---|---|
| `ADDR` | HTTP listen address and port for the Go API | `127.0.0.1:8080` |
| `PUBLIC_ORIGIN` | Allowed frontend origin verified on state-changing requests | `http://localhost:5173` |
| `APP_ENV` | Runtime mode (`development` or `production`) | `development` |
| `DATA_DIR` | Directory for SQLite DB, private uploads, exports, and `.eml` outbox | `data` |
| `DATABASE_URL` | PostgreSQL DSN; leave empty to use local SQLite WAL | `postgres://surveyhub:password@localhost:5432/surveyhub?sslmode=disable` |
| `SMTP_HOST` | SMTP server hostname (required in `production`; empty writes `.eml` files) | `mailpit` |
| `SMTP_PORT` | SMTP relay port | `587` |
| `SMTP_USER` | Optional SMTP authentication username | `hello@surveyhub.local` |
| `SMTP_PASSWORD` | Optional SMTP authentication password | `your-smtp-password` |
| `SMTP_FROM` | Sender email address for password resets and invitations | `hello@surveyhub.local` |

```env
ADDR=127.0.0.1:8080
PUBLIC_ORIGIN=http://localhost:5173
APP_ENV=development
DATA_DIR=data
DATABASE_URL=
SMTP_HOST=
SMTP_PORT=587
SMTP_FROM=hello@surveyhub.local
```

## API Documentation

All endpoints are served under `/api/v1` with JSON UTF-8 payloads, structured validation errors (`422`), optimistic concurrency checks (`409`), and HttpOnly cookie authentication (`surveyhub_session`).

| Method | Endpoint | Description | Authentication |
|---|---|---|---|
| `GET` | `/api/v1/health` | Service health check returning API status | Public |
| `POST` | `/api/v1/auth/register` | Register account, create session, and provision default workspace | Public |
| `POST` | `/api/v1/auth/login` | Authenticate credentials and issue HttpOnly session cookie | Public |
| `POST` | `/api/v1/auth/forgot-password` | Generate 1-hour single-use password reset token | Public |
| `GET` | `/api/v1/workspaces/{workspace}/dashboard` | Retrieve workspace KPIs, UTC trend series, and recent activity | Member |
| `GET / POST` | `/api/v1/workspaces/{workspace}/surveys` | Search/filter surveys or create a new draft survey | Member |
| `PUT` | `/api/v1/surveys/{survey}/builder` | Save draft title, description, and questions with `revision` check | Editor / Owner |
| `POST` | `/api/v1/surveys/{survey}/publish` | Validate draft and publish a new immutable `Version` snapshot | Publish Permission |
| `GET` | `/api/v1/public/surveys/{token}` | Fetch published survey definition, `version_id`, and availability | Public Token |
| `POST` | `/api/v1/public/surveys/{token}/uploads` | Upload attachment with MIME & magic-byte validation | Public Token |
| `POST` | `/api/v1/public/surveys/{token}/responses` | Submit respondent answers idempotently via `Idempotency-Key` | Public Token |
| `GET` | `/api/v1/surveys/{survey}/analytics` | Compute date-filtered trends and per-question stats in workspace TZ | Read Permission |
| `POST` | `/api/v1/surveys/{survey}/exports` | Enqueue asynchronous `csv` or `xlsx` export job (`202 Accepted`) | Export Permission |
| `GET` | `/api/v1/exports/{export}/download` | Download completed export artifact after re-verifying permissions | Export Creator |
| `GET / POST` | `/api/v1/workspaces/{workspace}/members` | List workspace members/invitations or invite collaborator | Member / Owner |
| `GET / PATCH` | `/api/v1/admin` / `/api/v1/admin/users/{user}` | Inspect platform metrics/logs or toggle user account status | Platform Admin |

```http
POST /api/v1/public/surveys/demo-survey-01/responses HTTP/1.1
Content-Type: application/json
Idempotency-Key: resp-20261127-9a8f12c4e7b30192

{
  "version_id": "ver_01",
  "answers": {
    "q1": "Dimas",
    "q2": 5
  }
}
```

```json
{
  "response_id": "3296ed6c5c77...",
  "submitted_at": "2026-11-27T11:30:00Z",
  "message": "Thank you for your feedback!",
  "replayed": false
}
```

## Database Configuration

SurveyHub uses embedded SQL migrations (`backend/migrations/001_initial.sql`) tracked in `schema_migrations` across both SQLite and PostgreSQL. Each entity table (`users`, `workspaces`, `members`, `surveys`, `versions`, `responses`, `uploads`, `sessions`, `invitations`, `resets`, `activities`, `exports`) stores `(id, scope, created_at, payload)` indexed on `(scope, created_at)` alongside a `transaction_lock` table for multi-instance PostgreSQL coordination.

1. **SQLite (Default Local Mode):** Leave `DATABASE_URL` empty; the server initializes `DATA_DIR/surveyhub.db` automatically with `WAL` journal mode, `busy_timeout(5000)`, and a single connection pool.
2. **PostgreSQL (Container / Production Mode):** Set `DATABASE_URL` to a valid PostgreSQL connection string (`pgx/v5` driver); migrations apply automatically on startup:
   ```bash
   export DATABASE_URL="postgres://surveyhub:surveyhub_local_dev_only@localhost:5432/surveyhub?sslmode=disable"
   cd backend && go run ./cmd/server
   ```

## Authentication & Authorization

Authentication and RBAC are enforced entirely in the Go backend without client-side token storage in `localStorage`.

- **Cookie Sessions & Password Security**: Passwords require 10–72 bytes with uppercase, lowercase, and numeric characters and are hashed with `bcrypt`. Sessions issue a random token stored in an `HttpOnly`, `SameSite=Lax` cookie (`surveyhub_session`, 7-day TTL; `Secure` when `APP_ENV=production`) with only its SHA-256 hash persisted in SQL.
- **CSRF Origin & Rate-Limit Protection**: Non-`GET`/`HEAD` requests validate the `Origin` header against `PUBLIC_ORIGIN`, while an in-memory per-IP sliding-window limiter throttles `/auth/` (30 req/min), `/public/` (240 req/min), and general routes (1,500 req/min).
- **Workspace RBAC & Scoping**: `Owner` holds full workspace control; `Editor` can modify drafts with optional `can_publish`, `can_read`, and `can_export` flags; `Analyst` holds read-only response/analytics access with toggleable `can_export`. Members can also be restricted to explicit `survey_ids`.
- **Platform Admin Guardrails**: Only accounts with `admin: true` can access `/api/v1/admin` to inspect global metrics or enable/disable non-admin accounts (which immediately revokes active sessions).

## Testing

SurveyHub includes Go backend integration and unit tests covering concurrency limits, idempotency, RBAC isolation, optimistic locking, export formatting, and trend interval aggregation, alongside frontend TypeScript type-checking and build verification.

- **Backend Integration & Unit Suites (`backend/internal/api/integration_test.go`)**: Covers `TestEndToEndVersionsExportsAndValidation`, `TestConcurrentResponseLimitAndIdempotency`, `TestRBACIsolationInvitationsAndRevocation`, `TestPeriodsPasswordsCSRFAndOptimisticRevision`, `TestPublishConfigurationAndAnswerBoundaries`, `TestAdministratorDisableAndWorkspaceIsolation`, and `TestTrendIntervals`.
- **Frontend Static Type Check & Bundle Build**: Runs `vue-tsc --noEmit` and Vite production bundling.

```bash
# Run full backend tests, Go vet, and frontend build check (Windows)
.\scripts\verify.ps1

# Or run checks individually
cd backend && go test ./... -count=1 && go vet ./...
cd ../frontend && npm run build
```

## Build & Deployment

SurveyHub ships multi-stage Dockerfiles for both the Go API (`golang:1.27-alpine` -> `alpine:3.23` non-root user) and the Vue/Nginx frontend (`node:24-alpine` -> `nginx:1.29-alpine` with CSP and `/api/` reverse proxy), orchestrated via `docker-compose.yml`.

1. **Containerized Stack with PostgreSQL & Mailpit:**
   ```bash
   docker compose up --build -d
   ```
   - Application UI & API Proxy: `http://localhost:8088`
   - Mailpit Web Inbox: `http://localhost:8025`

2. **Production Hardening Checklist:**
   - Set `APP_ENV=production`, `PUBLIC_ORIGIN=https://your-domain.example`, and a valid TLS-enabled `SMTP_HOST` (the server refuses to start in production without `SMTP_HOST` and rejects `-seed`).
   - Terminate HTTPS at your edge proxy so `Secure` cookies and `Origin` checks operate over TLS.

## Contributing

Contributions are welcome to improve form question types, export formats, and test coverage. Please follow this standard workflow:

1. Fork the repository.
2. Create a feature or fix branch (`git checkout -b feat/your-feature`).
3. Implement and verify your changes (`go test ./... -count=1` and `npm run build`).
4. Commit and push your branch (`git push origin feat/your-feature`).
5. Open a pull request with a clear explanation of your changes.

## License

This project is licensed under the MIT License.
See the [LICENSE](LICENSE) file for details.

## Author & Contact

**Yohanes Dimas Pratama**

- GitHub: [github.com/weztcy](https://github.com/weztcy)
- Portfolio: [yohanesdimas.com](https://yohanesdimas.com)
- LinkedIn: [linkedin.com/in/yohanes-dimas](https://www.linkedin.com/in/yohanes-dimas)
