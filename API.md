# SurveyHub — API Documentation

**SurveyHub** is an online survey and form builder platform with a multi-workspace architecture, role-based access control (RBAC), survey versioning upon publication, idempotent public response collection, aggregate analytics, and asynchronous data export to CSV and XLSX.

- **Language & Runtime:** Go 1.25 (`net/http` standard library ServeMux)
- **Database:** SQLite (`modernc.org/sqlite`, WAL mode) by default, or PostgreSQL (`pgx/v5`) if `DATABASE_URL` is set (`postgres://...`)
- **Default Port:** `127.0.0.1:8080` (local via `ADDR`), `0.0.0.0:8080` (in Docker container), accessed in the browser via Vite proxy (`http://localhost:5173/api/...`) or Docker Nginx (`http://localhost:8088/api/...`)
- **API Scope:** 43 HTTP REST endpoints under the `/api/v1` prefix (service health, authentication & profile, workspaces & dashboard, surveys & form builder, public survey submission & file uploads, responses & analytics, asynchronous exports, team & invitation management, and platform administration)

---

## 1. General Information & Base URL

### Base URL
- **Direct backend (local development):** `http://127.0.0.1:8080/api/v1` (configured via `ADDR` env, default `127.0.0.1:8080`)
- **Via Vite Dev Proxy (frontend development):** `http://localhost:5173/api/v1` (forwards `/api` to `http://127.0.0.1:8080`)
- **Via Docker Compose (Nginx frontend):** `http://localhost:8088/api/v1` (Nginx forwards `/api/` to `http://backend:8080`)

### Request & Response Format
- **General Content-Type:** `application/json; charset=utf-8`
- **Content-Type Exceptions:**
  - `POST /api/v1/public/surveys/{token}/uploads`: uses `multipart/form-data` (maximum request size `6 MiB`).
  - `GET /api/v1/uploads/{upload}`: returns binary file according to stored MIME type (`application/pdf`, `image/png`, `image/jpeg`, `text/plain`) with `Content-Disposition: attachment` and `Content-Security-Policy: sandbox` headers.
  - `GET /api/v1/exports/{export}/download`: returns binary CSV (`text/csv; charset=utf-8`) or XLSX (`application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`) file with `Content-Disposition: attachment` header.
- **Strict JSON Validation:** All JSON endpoints use `json.Decoder.DisallowUnknownFields()` with a `2 MiB` body limit. Unknown JSON fields are rejected with HTTP `400`.
- **Timestamp & Date Format:**
  - System timestamps (`created_at`, `updated_at`, `submitted_at`, `deleted_at`, `expires_at`): UTC string in `RFC3339Nano` format (example: `2026-11-27T07:20:00.123456Z`).
  - Survey schedule (`start_at`, `end_at`): string in `RFC3339` format (example: `2026-12-01T00:00:00Z`).
  - Filter dates & date question bounds (`from`, `to`, `min_date`, `max_date`): `YYYY-MM-DD` string.
- **ID & Token Types:**
  - Entity IDs (`user`, `workspace`, `survey`, `version`, `upload`, `invitation`, `export`, `activity`): 32 lowercase hexadecimal characters (16 random bytes from `crypto/rand`).
  - Member ID (`member`): composite string `<workspace_id>:<user_id>`.
  - Response ID (`response`): SHA-256 hex of `<survey_token>:<Idempotency-Key>` (64 hex characters).
  - Session, password reset, and invitation tokens: 64 random hexadecimal characters (stored in the database as a SHA-256 hash).

---

## 2. Authentication & Authorization

### Authentication Mechanism
SurveyHub uses an HTTP-only **Session Cookie** named `surveyhub_session`:
1. When `POST /api/v1/auth/register` or `POST /api/v1/auth/login` succeeds, the server generates a random 64-character hex token, stores its SHA-256 hash in the `sessions` table with a **7-day** expiration (`604800` seconds), and sends the cookie:
   - `Name`: `surveyhub_session`
   - `Path`: `/`
   - `HttpOnly`: `true`
   - `SameSite`: `Lax`
   - `Secure`: `true` if `APP_ENV=production`, `false` otherwise
   - `MaxAge`: `604800`
2. On every private endpoint, the client simply sends the `surveyhub_session` cookie. The server verifies that the session exists, `expires_at >= now()`, and `user.status == "active"`.
3. On `POST /api/v1/auth/logout`, the session is deleted from the database and the cookie is expired (`MaxAge: -1`).
4. When `POST /api/v1/auth/reset-password` succeeds, all active sessions belonging to that user are automatically deleted, requiring the user to log in again.

### CSRF Protection / Origin Check
For all requests other than `GET` and `HEAD`, if the `Origin` header is sent by the client/browser, its value must match `PUBLIC_ORIGIN` exactly (default `http://localhost:5173`, in Docker `http://localhost:8088`). If it differs, the server immediately rejects with HTTP `403`.

### Roles & Permissions (RBAC)
SurveyHub has two authorization layers:
1. **Platform Administrator (`user.admin == true`):** Accesses the admin module (`/api/v1/admin` and `/api/v1/admin/users/{user}`).
2. **Workspace RBAC (`member.role` and granular flags):** Each workspace member has a `role` (`owner`, `editor`, or `analyst`), flags `can_publish`, `can_read`, `can_export`, and an optional survey scope restriction `survey_ids` (if `survey_ids` is non-empty, non-`owner` members can only access surveys whose IDs are listed in `survey_ids`).

| Role / Attribute | Description | Actual Permissions in Code (`authorize` & handlers) |
| :--- | :--- | :--- |
| **Platform Admin** (`user.admin=true`) | Platform-level administrator | Accesses the list of all users, platform aggregate metrics, activity logs (`GET /admin`), and enables/disables non-admin accounts (`PATCH /admin/users/{user}`). |
| **Owner** (`role="owner"`) | Workspace owner (automatic for workspace creator) | Full access to that workspace: update/delete workspace, invite/update/remove members, revoke invitations, create/edit/publish/close/archive/restore/delete surveys, read responses & analytics, download uploaded files, and create/download exports. Exempt from `survey_ids` restrictions. |
| **Editor** (`role="editor"`) | Survey content creator & manager | Can view workspace & dashboard (`view`), create new surveys, edit survey builder, and duplicate surveys (`edit`). Can update survey settings, publish, and close surveys (`publish`) **only if `can_publish == true`**. Can view responses/analytics/download attachments (`read`) **only if `can_read == true`**. Can create/download exports (`export`) **only if `can_export == true`**. Cannot archive, restore, delete surveys, or manage workspace/members. |
| **Analyst** (`role="analyst"`) | Data & analytics reviewer | Can view workspace, dashboard, and survey details (`view`), as well as read responses, response details, analytics, and download respondent-uploaded files (`read` is always active for `analyst` or if `can_read == true`). Can create & download exports **only if `can_export == true`** (when accepting an `analyst` invitation, `can_read` and `can_export` are automatically `true`). Cannot create, edit, duplicate, publish, close, archive, or delete surveys. |
| **Public (Unauthenticated)** | Survey respondent | Can access `GET /api/v1/health`, all `/api/v1/auth/*`, `GET /api/v1/public/surveys/{token}`, `POST /api/v1/public/surveys/{token}/uploads`, and `POST /api/v1/public/surveys/{token}/responses`. |

---

## 3. Standard Response Format & Error Handling

### Success Response Pattern
The SurveyHub API returns JSON data directly without a global wrapper envelope (`data`):
- **Single resource:** Directly a JSON object of the respective entity (e.g., `User`, `Survey`, `Response`, `Export` object, or `{"ok": true}`).
- **Collection / List:** Directly a JSON array (e.g., in `GET /api/v1/workspaces` and `GET /api/v1/workspaces/{workspace}/surveys`), or an object containing named arrays (e.g., `{"members": [...], "invitations": [...]}`).
- **Pagination (`GET /api/v1/surveys/{survey}/responses`):**
  ```json
  {
    "items": [ ... ],
    "total": 42,
    "page": 1,
    "size": 15
  }
  ```

### Error Response Pattern
All errors are handled centrally in `s.route(...)` or in the `Handler()` middleware:
1. **General business / validation error (`APIError` without field map):**
   ```json
   {
     "error": {
       "message": "Silakan masuk untuk melanjutkan.",
       "fields": null
     }
   }
   ```
2. **Per-field validation error (`422 invalid(fields)` in builder, publish, and response submission):**
   ```json
   {
     "error": {
       "message": "Periksa kembali isian Anda.",
       "fields": {
         "title": "Judul wajib diisi, maksimal 200 karakter.",
         "q1": "Pertanyaan ini wajib diisi."
       }
     }
   }
   ```
3. **Middleware errors (Origin `403`, Rate Limit `429`, Panic `500`) and unexpected internal errors (`500`):**
   ```json
   {
     "error": {
       "message": "Terlalu banyak permintaan. Coba lagi dalam satu menit."
     }
   }
   ```

### HTTP Status Code Table
| Status Code | Usage Condition |
| :--- | :--- |
| `200 OK` | Request succeeded (GET, PATCH, PUT, DELETE, login, logout, survey actions, idempotent response submit replay, accept invite). |
| `201 Created` | New resource created (`register`, `createSurvey`, new `submit` response, file `upload`, member `invite`). |
| `202 Accepted` | Asynchronous export job accepted and scheduled in the background (`createExport`). |
| `400 Bad Request` | Invalid JSON payload, wrong JSON data type, unknown field present (`DisallowUnknownFields`), or body > 2 MiB. |
| `401 Unauthorized` | Session cookie missing, session not found/expired, account status is `disabled`, or wrong login email/password. |
| `403 Forbidden` | Cross-origin request does not match `PUBLIC_ORIGIN`, not a workspace member, insufficient role/permissions (`can_publish`/`can_read`/`can_export`/`survey_ids`), not the export creator, or not a platform admin. |
| `404 Not Found` | Resource (`survey`, `workspace`, `response`, `upload`, `export`, `member`, `invitation`, `user`) not found, soft-deleted, or public survey has status `draft`/`archived`/`public=false`. |
| `409 Conflict` | Email already registered, active member/invitation already exists, optimistic locking `revision` mismatch, editing a `closed`/`archived` survey, restoring a non-`archived` survey, publishing an `archived`/`expired`/`limit_reached` survey, export file not `ready` yet, or `Idempotency-Key` reused with different answer payload / survey not accepting responses. |
| `410 Gone` | Physical export file no longer found on disk when downloading. |
| `422 Unprocessable Entity` | Input validation failed (email/date/timezone format, password strength, question definition, respondent answers, upload file size/type, analytics interval, user/export status, expired reset/invitation token, or invalid `Idempotency-Key` header). |
| `429 Too Many Requests` | Exceeded per-IP per-minute rate limit (accompanied by `Retry-After: 60` header). |
| `500 Internal Server Error` | Database/filesystem storage failure or internal panic caught by recovery. |
| `503 Service Unavailable` | Sending invitation email via SMTP failed. |

---

## 4. Endpoint Summary (Quick Reference)

| Module | Method | Endpoint | Auth / Role | Description |
| :--- | :--- | :--- | :--- | :--- |
| Health | `GET` | `/api/v1/health` | Public | Check API server status |
| Auth & Profile | `POST` | `/api/v1/auth/register` | Public | Register new account & create initial workspace |
| Auth & Profile | `POST` | `/api/v1/auth/login` | Public | Sign in & set session cookie |
| Auth & Profile | `POST` | `/api/v1/auth/logout` | Public / Session | Delete session & clear cookie |
| Auth & Profile | `POST` | `/api/v1/auth/forgot-password` | Public | Request password reset link |
| Auth & Profile | `POST` | `/api/v1/auth/reset-password` | Public | Reset password with token |
| Auth & Profile | `GET` | `/api/v1/me` | Logged In | Get current user profile |
| Auth & Profile | `PATCH` | `/api/v1/me` | Logged In | Update name & password |
| Workspace & Dashboard | `GET` | `/api/v1/workspaces` | Logged In | List user's workspaces |
| Workspace & Dashboard | `POST` | `/api/v1/workspaces` | Logged In | Create new workspace |
| Workspace & Dashboard | `GET` | `/api/v1/workspaces/{workspace}` | Member | Workspace details & membership |
| Workspace & Dashboard | `PATCH` | `/api/v1/workspaces/{workspace}` | Owner | Update workspace name & timezone |
| Workspace & Dashboard | `DELETE` | `/api/v1/workspaces/{workspace}` | Owner | Delete workspace (soft-deletes surveys) |
| Workspace & Dashboard | `GET` | `/api/v1/workspaces/{workspace}/dashboard` | Member (`view`) | Summary metrics, trends, & activity |
| Surveys & Builder | `GET` | `/api/v1/workspaces/{workspace}/surveys` | Member (`view`) | List surveys with `q` & `status` filters |
| Surveys & Builder | `POST` | `/api/v1/workspaces/{workspace}/surveys` | Owner / Editor | Create new survey draft |
| Surveys & Builder | `GET` | `/api/v1/surveys/{survey}` | Member (`view`) | Get survey details & summary stats |
| Surveys & Builder | `PATCH` | `/api/v1/surveys/{survey}` | Owner / Editor (`can_publish`) | Update distribution & limit settings |
| Surveys & Builder | `DELETE` | `/api/v1/surveys/{survey}` | Owner | Soft-delete survey (30-day retention) |
| Surveys & Builder | `PUT` | `/api/v1/surveys/{survey}/builder` | Owner / Editor | Save title, description, & questions |
| Surveys & Builder | `POST` | `/api/v1/surveys/{survey}/duplicate` | Owner / Editor | Duplicate survey into a new draft |
| Surveys & Builder | `POST` | `/api/v1/surveys/{survey}/archive` | Owner | Archive survey |
| Surveys & Builder | `POST` | `/api/v1/surveys/{survey}/restore` | Owner | Restore archived survey to `draft` |
| Surveys & Builder | `POST` | `/api/v1/surveys/{survey}/publish` | Owner / Editor (`can_publish`) | Publish & create new version snapshot |
| Surveys & Builder | `POST` | `/api/v1/surveys/{survey}/close` | Owner / Editor (`can_publish`) | Close survey response collection |
| Public & Uploads | `GET` | `/api/v1/public/surveys/{token}` | Public | Get published version definition |
| Public & Uploads | `POST` | `/api/v1/public/surveys/{token}/responses` | Public | Submit survey answers (idempotent) |
| Public & Uploads | `POST` | `/api/v1/public/surveys/{token}/uploads` | Public | Upload attachment for `file` question |
| Public & Uploads | `GET` | `/api/v1/uploads/{upload}` | Member (`read`) | Download respondent attachment file |
| Responses & Analytics | `GET` | `/api/v1/surveys/{survey}/responses` | Member (`read`) | Paginated & filtered list of responses |
| Responses & Analytics | `GET` | `/api/v1/responses/{response}` | Member (`read`) | Full detail of a single response |
| Responses & Analytics | `GET` | `/api/v1/surveys/{survey}/analytics` | Member (`read`) | Question statistics & submission trends |
| Data Export | `POST` | `/api/v1/surveys/{survey}/exports` | Member (`export`) | Create async CSV / XLSX export job |
| Data Export | `GET` | `/api/v1/exports/{export}` | Export creator (`export`) | Check export job status |
| Data Export | `GET` | `/api/v1/exports/{export}/download` | Export creator (`export`) | Download exported file |
| Team & Invitations | `GET` | `/api/v1/workspaces/{workspace}/members` | Member (`invites`: Owner) | List workspace members & invitations |
| Team & Invitations | `POST` | `/api/v1/workspaces/{workspace}/members` | Owner | Invite new member to workspace |
| Team & Invitations | `PATCH` | `/api/v1/workspaces/{workspace}/members/{member}` | Owner | Update member role, permissions, & `survey_ids` |
| Team & Invitations | `DELETE` | `/api/v1/workspaces/{workspace}/members/{member}` | Owner | Remove member from workspace |
| Team & Invitations | `DELETE` | `/api/v1/workspaces/{workspace}/invitations/{invitation}` | Owner | Revoke pending invitation |
| Team & Invitations | `POST` | `/api/v1/invitations/accept` | Logged In | Accept workspace invitation |
| Platform Admin | `GET` | `/api/v1/admin` | Platform Admin | List users, global stats, & logs |
| Platform Admin | `PATCH` | `/api/v1/admin/users/{user}` | Platform Admin | Enable or disable user account |

---

## 5. Endpoint Details by Module

### 5.1 Service Health

#### `GET /api/v1/health`
- **Description & Business Behavior:** Checks whether the HTTP API server is running. Does not perform any database queries.
- **Access / Authentication:** Public.
- **Success Response (`200 OK`):**
  ```json
  {
    "status": "ok",
    "service": "surveyhub-api"
  }
  ```
- **Error Response:** `429` if rate limit is exceeded.
- **Example `curl`:**
  ```bash
  curl -i http://127.0.0.1:8080/api/v1/health
  ```

---

### 5.2 Authentication & Profile

#### `POST /api/v1/auth/register`
- **Description & Business Behavior:** Registers a new user with `status: "active"` and `admin: false`. Atomically within a single database transaction, creates an initial workspace named `"<name>'s workspace"` with timezone `"Asia/Bangkok"` and assigns the user as `owner` (all permissions `can_publish`, `can_read`, `can_export` set to `true`). Automatically creates a login session and sets the `surveyhub_session` cookie.
- **Access / Authentication:** Public (Rate limit bucket `auth`: 30 req/min).
- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `name` | `string` | Yes | Non-empty after `trim`, max 100 chars | User full name |
| `email` | `string` | Yes | Valid RFC email format, no `\r`/`\n`, normalized to lowercase & unique | User email address |
| `password` | `string` | Yes | 10–72 chars, must contain at least 1 uppercase letter, 1 lowercase letter, and 1 digit | Account password (bcrypt-hashed) |

```json
{
  "name": "Budi Santoso",
  "email": "budi@example.com",
  "password": "PasswordKuat123"
}
```
- **Success Response (`201 Created`):** `User` object without `password_hash`, accompanied by `Set-Cookie: surveyhub_session=...` header.
  ```json
  {
    "id": "a1b2c3d4e5f60718293a4b5c6d7e8f90",
    "name": "Budi Santoso",
    "email": "budi@example.com",
    "status": "active",
    "admin": false,
    "created_at": "2026-11-27T07:20:00.123456Z"
  }
  ```
- **Error Response:** `400` (invalid JSON), `409` (`"Email sudah digunakan."`), `422` (name/email/password validation failed), `429` (rate limit), `500`.
- **Example `curl`:**
  ```bash
  curl -i -c cookies.txt -X POST http://127.0.0.1:8080/api/v1/auth/register \
    -H "Content-Type: application/json" \
    -d '{"name":"Budi Santoso","email":"budi@example.com","password":"PasswordKuat123"}'
  ```

#### `POST /api/v1/auth/login`
- **Description & Business Behavior:** Verifies email (case-insensitive) and bcrypt password and ensures `user.status == "active"`. If valid, creates a new session and sets the `surveyhub_session` cookie.
- **Access / Authentication:** Public (Rate limit bucket `auth`: 30 req/min).
- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `email` | `string` | Yes | Matched after `trim` and lowercase | Registered email |
| `password` | `string` | Yes | Matched against bcrypt hash | User password |

```json
{
  "email": "budi@example.com",
  "password": "PasswordKuat123"
}
```
- **Success Response (`200 OK`):** `User` object without `password_hash`, accompanied by `Set-Cookie` header.
- **Error Response:** `400`, `401` (`"Email atau kata sandi tidak sesuai."` — including when account status is `disabled`), `429`, `500`.
- **Example `curl`:**
  ```bash
  curl -i -c cookies.txt -X POST http://127.0.0.1:8080/api/v1/auth/login \
    -H "Content-Type: application/json" \
    -d '{"email":"budi@example.com","password":"PasswordKuat123"}'
  ```

#### `POST /api/v1/auth/logout`
- **Description & Business Behavior:** If the `surveyhub_session` cookie is present, deletes the session record in the database and clears the cookie in the browser (`MaxAge: -1`).
- **Access / Authentication:** Public / Authenticated user.
- **Request Body:** None.
- **Success Response (`200 OK`):**
  ```json
  {
    "ok": true
  }
  ```
- **Error Response:** `403` (Origin mismatch), `429`, `500`.

#### `POST /api/v1/auth/forgot-password`
- **Description & Business Behavior:** If the email is registered and `status == "active"`, generates a 64-char hex reset token with a 1-hour expiration, stores its hash in the `resets` table, and sends the link `<PUBLIC_ORIGIN>/reset-password?token=<token>` via SMTP (or writes a `.eml` file in `<DATA_DIR>/mail/` during development without `SMTP_HOST`). If email delivery fails, the reset record is deleted, but the response remains a generic success to prevent account enumeration.
- **Access / Authentication:** Public (Rate limit bucket `auth`: 30 req/min).
- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `email` | `string` | Yes | Email string | Email of the account to reset |

- **Success Response (`200 OK`):**
  ```json
  {
    "message": "Jika email terdaftar, instruksi reset akan dikirim. Pada development, periksa backend/data/mail."
  }
  ```
- **Error Response:** `400`, `429`, `500`.

#### `POST /api/v1/auth/reset-password`
- **Description & Business Behavior:** Validates the new password and reset token (SHA-256 hash must match and not be expired). If valid, updates the user's `password_hash`, then deletes **all** active sessions (`sessions`) and **all** reset tokens (`resets`) belonging to that user in a single transaction.
- **Access / Authentication:** Public (Rate limit bucket `auth`: 30 req/min).
- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `token` | `string` | Yes | Must match an active, unexpired reset token | Token from reset email link |
| `password` | `string` | Yes | 10–72 chars, uppercase, lowercase, and digit | New password |

- **Success Response (`200 OK`):** `{"ok": true}`
- **Error Response:** `400`, `422` (weak password or invalid/expired token), `429`, `500`.

#### `GET /api/v1/me`
- **Description & Business Behavior:** Returns the currently logged-in user's profile based on the `surveyhub_session` cookie.
- **Access / Authentication:** Authenticated user (`status == "active"`).
- **Success Response (`200 OK`):** `User` object without `password_hash`.
- **Error Response:** `401`, `429`, `500`.

#### `PATCH /api/v1/me`
- **Description & Business Behavior:** Updates the user's `name` and optionally changes the password if the `password` field is non-empty.
- **Access / Authentication:** Authenticated user.
- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `name` | `string` | Yes | Non-empty after `trim`, max 100 chars | New display name |
| `current_password` | `string` | Conditional | Must match current password if `password` is non-empty | Current password |
| `password` | `string` | No | If provided: 10–72 chars, uppercase, lowercase, and digit | New password |

- **Success Response (`200 OK`):** Updated `User` object without `password_hash`.
- **Error Response:** `400`, `401`, `422` (invalid name, wrong `current_password`, or weak new `password`), `429`, `500`.

---

### 5.3 Workspace & Dashboard

#### `GET /api/v1/workspaces`
- **Description & Business Behavior:** Retrieves all workspaces where the user is registered as a member (`members`), along with the `membership` object details for each workspace.
- **Access / Authentication:** Authenticated user.
- **Success Response (`200 OK`):** JSON array of `{workspace, membership}` objects.
  ```json
  [
    {
      "workspace": {
        "id": "workspace-studio",
        "name": "Studio Workspace",
        "owner_id": "demo-owner",
        "timezone": "Asia/Bangkok",
        "created_at": "2026-08-27T07:00:00Z"
      },
      "membership": {
        "id": "workspace-studio:demo-owner",
        "workspace_id": "workspace-studio",
        "user_id": "demo-owner",
        "role": "owner",
        "can_publish": true,
        "can_read": true,
        "can_export": true,
        "survey_ids": []
      }
    }
  ]
  ```
- **Error Response:** `401`, `429`, `500`.

#### `POST /api/v1/workspaces`
- **Description & Business Behavior:** Creates a new workspace with the current user as `owner` (full permissions), logs the activity `"Workspace dibuat"`, and returns the updated list of all user workspaces (calls `s.workspaces`).
- **Access / Authentication:** Authenticated user.
- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `name` | `string` | Yes | Non-empty after `trim`, max 100 chars | Workspace name |
| `timezone` | `string` | Yes | Valid IANA timezone name for `time.LoadLocation` (e.g., `Asia/Jakarta`, `Asia/Bangkok`, `UTC`; empty string is treated as `UTC` by Go `LoadLocation("")`) | Workspace timezone for analytics & date filters |

- **Success Response (`200 OK`):** JSON array of all user workspaces (same as `GET /api/v1/workspaces`).
- **Error Response:** `400`, `401`, `422`, `429`, `500`.

#### `GET /api/v1/workspaces/{workspace}`
- **Description & Business Behavior:** Retrieves details of a single workspace along with the current user's membership data in that workspace.
- **Path Parameters:**

| Name | Type | Description |
| :--- | :--- | :--- |
| `workspace` | `string` | Workspace ID |

- **Access / Authentication:** Workspace member.
- **Success Response (`200 OK`):**
  ```json
  {
    "workspace": { "id": "...", "name": "...", "owner_id": "...", "timezone": "Asia/Bangkok", "created_at": "..." },
    "membership": { "id": "...", "workspace_id": "...", "user_id": "...", "role": "owner", "can_publish": true, "can_read": true, "can_export": true, "survey_ids": [] }
  }
  ```
- **Error Response:** `401`, `403` (not a workspace member), `429`, `500`.

#### `PATCH /api/v1/workspaces/{workspace}`
- **Description & Business Behavior:** Updates the workspace `name` and `timezone`, then logs the activity `"Workspace diperbarui"`.
- **Path Parameters:** `workspace` (`string`) — Workspace ID.
- **Access / Authentication:** Workspace `owner` only.
- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `name` | `string` | Yes | Non-empty after `trim`, max 100 chars | New workspace name |
| `timezone` | `string` | Yes | Valid for `time.LoadLocation` | New IANA timezone |

- **Success Response (`200 OK`):** Same as `GET /api/v1/workspaces/{workspace}`.
- **Error Response:** `400`, `401`, `403` (not `owner`), `422`, `429`, `500`.

#### `DELETE /api/v1/workspaces/{workspace}`
- **Description & Business Behavior:** Transactionally deletes the workspace: marks all surveys within it as `archived` with `deleted_at = now` (30-day retention before purge), deletes all workspace `members` records, logs `"Workspace dihapus"`, and deletes the `workspaces` record.
- **Path Parameters:** `workspace` (`string`) — Workspace ID.
- **Access / Authentication:** Workspace `owner` only.
- **Success Response (`200 OK`):** `{"ok": true}`
- **Error Response:** `401`, `403`, `429`, `500`.

#### `GET /api/v1/workspaces/{workspace}/dashboard`
- **Description & Business Behavior:** Returns a workspace summary scoped to the member's survey access (`scopedSurveys`): list of accessible active (non-deleted) surveys, survey counts per status (`draft`, `published`, `closed`, `archived`), total responses, daily trend map (`YYYY-MM-DD` UTC -> response count), up to 8 recent activities (for non-owners, filtered to activities whose `target` matches accessible survey titles), and total member count (`team_count`).
- **Path Parameters:** `workspace` (`string`) — Workspace ID.
- **Access / Authentication:** Workspace member.
- **Success Response (`200 OK`):**
  ```json
  {
    "surveys": [ ... ],
    "counts": { "draft": 5, "published": 8, "closed": 2, "archived": 1 },
    "total_responses": 1244,
    "trend": { "2026-11-26": 14, "2026-11-27": 9 },
    "activity": [
      {
        "id": "...",
        "workspace_id": "...",
        "actor": "Dimas Pratama",
        "action": "Survei dipublikasikan",
        "target": "Customer Satisfaction Survey",
        "created_at": "2026-11-27T06:00:00Z"
      }
    ],
    "team_count": 6
  }
  ```
- **Error Response:** `401`, `403`, `429`, `500`.

---

### 5.4 Surveys, Builder & Lifecycle Actions

#### Question Definition Validation Rules (`Question` & `Config`)
Used in `PUT /api/v1/surveys/{survey}/builder` (`publish=false`) and `POST /api/v1/surveys/{survey}/publish` (`publish=true`):
- `title`: Must be non-empty after `trim`, maximum 200 characters.
- `questions`: Maximum 100 questions. When `publish` is true, there must be at least **1 question**.
- Each `Question` item:
  - `id`: Must be unique within the survey and non-empty.
  - `title`: Must be non-empty, maximum 1,000 characters.
  - `type`: Must be one of:
    - `short` / `paragraph`: `config.min >= 0`, `config.max >= 0`, if `config.max > 0` then `min <= max`, both `<= 100000`.
    - `multiple` / `checkbox` / `dropdown`: `config.options` must contain 2–100 items; each option must be unique, non-empty, max 300 characters. Specifically for `checkbox`: `min >= 0`, `max >= 0`, if `max > 0` then `min <= max`, and `min <= len(options)` and `max <= len(options)`.
    - `rating` / `scale`: `config.min >= 0`, `config.max > config.min`, `config.max <= 10`; specifically for `rating`, `config.min` must be `1`.
    - `date`: `min_date` and `max_date` (if provided) in `YYYY-MM-DD` format, and if both are provided, `min_date <= max_date`.
    - `file`: `config.max_mb` between `1`–`5`, `config.allowed` has at least 1 element and may only contain `"pdf"`, `"png"`, `"jpg"`, or `"txt"`.

#### `GET /api/v1/workspaces/{workspace}/surveys`
- **Description & Business Behavior:** Lists non-deleted surveys in the workspace that the member is allowed to view (respecting `member.survey_ids`), enriched with `response_count`, `availability`, and `published_title`.
- **Path Parameters:** `workspace` (`string`).
- **Query Parameters:**

| Name | Type | Required | Description |
| :--- | :--- | :--- | :--- |
| `q` | `string` | No | Substring search filter on `title` (case-insensitive) |
| `status` | `string` | No | Exact filter by status (`draft`, `published`, `closed`, `archived`) |

- **Access / Authentication:** Workspace member.
- **Success Response (`200 OK`):** Array of `Survey` objects.
- **Error Response:** `401`, `403`, `429`, `500`.

#### `POST /api/v1/workspaces/{workspace}/surveys`
- **Description & Business Behavior:** Creates a new survey with status `draft`, `revision: 1`, `public: true`, `color: "green"`, random 32-char hex public `token`, and default `thank_you` `"Terima kasih! Jawaban Anda telah tersimpan."`. If the creator is a member with a restricted `survey_ids` list (`len(m.SurveyIDs) > 0`), the new survey ID is automatically added to `m.SurveyIDs`. Logs the activity `"Survei dibuat"`.
- **Path Parameters:** `workspace` (`string`).
- **Access / Authentication:** `owner` or `editor`.
- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `title` | `string` | Yes | Non-empty after `trim`, max 200 chars | Survey title |
| `description` | `string` | No | Free string | Survey description |
| `category` | `string` | No | Free string | Survey category |
| `questions` | `Question[]` | No | Initialized to `[]` if `null`/empty | Initial list of questions |

- **Success Response (`201 Created`):** Newly created `Survey` object.
- **Error Response:** `400`, `401`, `403`, `422`, `429`, `500`.
- **Example `curl`:**
  ```bash
  curl -i -b cookies.txt -X POST http://127.0.0.1:8080/api/v1/workspaces/<WID>/surveys \
    -H "Content-Type: application/json" \
    -d '{"title":"Survei Kepuasan","description":"Feedback Q4","category":"Customer experience","questions":[]}'
  ```

#### `GET /api/v1/surveys/{survey}`
- **Description & Business Behavior:** Retrieves full details of a single survey along with `response_count`, `availability`, and `published_title`.
- **Path Parameters:** `survey` (`string`) — Survey ID.
- **Access / Authentication:** Workspace member (`view`) and within `survey_ids`.
- **Success Response (`200 OK`):** `Survey` object.
- **Error Response:** `401`, `403`, `404` (survey does not exist or is soft-deleted), `429`, `500`.

#### `PATCH /api/v1/surveys/{survey}`
- **Description & Business Behavior:** Updates survey distribution settings (`start_at`, `end_at`, `response_limit`, `thank_you`, `public`) using optimistic concurrency (`revision` must match). Increments `revision` by 1 and logs the activity `"Pengaturan survei diperbarui"`.
- **Path Parameters:** `survey` (`string`).
- **Access / Authentication:** `owner` or `editor` with `can_publish == true`.
- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `start_at` | `string` | No | Empty or `RFC3339` timestamp | Response collection start time |
| `end_at` | `string` | No | Empty or `RFC3339` timestamp; if `start_at` is set, must be after `start_at` | Response collection end time |
| `response_limit` | `integer` | No | `>= 0` (`0` means unlimited) | Maximum response limit |
| `thank_you` | `string` | No | Max 2,000 chars | Confirmation message after submit |
| `public` | `boolean` | No | `true` / `false` | Determines whether the public link is accessible |
| `revision` | `integer` | Yes | Must match current `survey.revision` | Optimistic locking token |

- **Success Response (`200 OK`):** Updated and enriched `Survey` object.
- **Error Response:** `400`, `401`, `403`, `404`, `409` (`revision` conflict), `422`, `429`, `500`.

#### `DELETE /api/v1/surveys/{survey}`
- **Description & Business Behavior:** Soft-deletes the survey by setting `deleted_at` and changing status to `"archived"`. Permanent data along with attachments and exports are automatically purged after 30 days via the `-purge` CLI flag. Logs the activity `"Survei dihapus (retensi 30 hari)"`.
- **Path Parameters:** `survey` (`string`).
- **Access / Authentication:** `owner` only.
- **Success Response (`200 OK`):** `{"ok": true}`
- **Error Response:** `401`, `403`, `404`, `429`, `500`.

#### `PUT /api/v1/surveys/{survey}/builder`
- **Description & Business Behavior:** Saves the survey structure draft (`title`, `description`, `questions`) with full validation (`validateDefinition(..., false)`). Does not alter the active published version snapshot (`Version`) until `/publish` is called. Rejects edits if the survey status is `closed` or `archived`, or if `revision` does not match. Increments `revision` by 1.
- **Path Parameters:** `survey` (`string`).
- **Access / Authentication:** `owner` or `editor`.
- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `title` | `string` | Yes | Non-empty, max 200 chars | Survey title |
| `description` | `string` | No | Free string | Survey description |
| `questions` | `Question[]` | Yes | Max 100 questions, per-type rules (see start of 5.4) | List of question structures |
| `revision` | `integer` | Yes | Must match current `survey.revision` | Optimistic locking token |

```json
{
  "title": "Survei Kepuasan Pelanggan",
  "description": "Evaluasi layanan Q4",
  "revision": 1,
  "questions": [
    {
      "id": "q_rating",
      "type": "rating",
      "title": "Seberapa puas Anda?",
      "required": true,
      "config": { "min": 1, "max": 5, "min_label": "Kurang", "max_label": "Puas" }
    }
  ]
}
```
- **Success Response (`200 OK`):** Updated `Survey` object.
- **Error Response:** `400`, `401`, `403`, `404`, `409` (survey `closed`/`archived` or `revision` conflict), `422` (with per-question/field `error.fields`), `429`, `500`.

#### `POST /api/v1/surveys/{survey}/duplicate`
- **Description & Business Behavior:** Clones the survey into a new survey with status `draft`, title `"<title> (salinan)"`, new `id` and `token`, empty `version_id`, `revision: 1`, empty `start_at` & `end_at`, and 0 responses. If the member has a restricted `survey_ids` list, the cloned ID is also added.
- **Path Parameters:** `survey` (`string`).
- **Access / Authentication:** `owner` or `editor`.
- **Success Response (`200 OK`):** Duplicated `Survey` object.
- **Error Response:** `401`, `403`, `404`, `429`, `500`.

#### `POST /api/v1/surveys/{survey}/archive`
- **Description & Business Behavior:** Changes the survey status to `"archived"`, increments `revision`, and logs the activity.
- **Path Parameters:** `survey` (`string`).
- **Access / Authentication:** `owner` only.
- **Success Response (`200 OK`):** Updated `Survey` object.
- **Error Response:** `401`, `403`, `404`, `429`, `500`.

#### `POST /api/v1/surveys/{survey}/restore`
- **Description & Business Behavior:** Restores an `"archived"` survey back to `"draft"` and increments `revision`. Returns `409` if the survey is not `"archived"`.
- **Path Parameters:** `survey` (`string`).
- **Access / Authentication:** `owner` only.
- **Success Response (`200 OK`):** Updated `Survey` object.
- **Error Response:** `401`, `403`, `404`, `409` (`"Survei bukan arsip."`), `429`, `500`.

#### `POST /api/v1/surveys/{survey}/publish`
- **Description & Business Behavior:** Validates the question definition with `publish=true` (at least 1 question), ensures status is not `"archived"` and not `"expired"` or `"limit_reached"`, then creates a new `Version` record (sequential version number) as an immutable snapshot, binds `survey.version_id` to that version, changes `status` to `"published"`, and increments `revision`.
- **Path Parameters:** `survey` (`string`).
- **Access / Authentication:** `owner` or `editor` with `can_publish == true`.
- **Success Response (`200 OK`):** Updated `Survey` object.
- **Error Response:** `401`, `403`, `404`, `409` (`archived`, `expired`, or `limit_reached`), `422` (`error.fields` if definition is not ready to publish), `429`, `500`.

#### `POST /api/v1/surveys/{survey}/close`
- **Description & Business Behavior:** Changes the survey status to `"closed"` so it no longer accepts public submissions, increments `revision`, and logs the activity.
- **Path Parameters:** `survey` (`string`).
- **Access / Authentication:** `owner` or `editor` with `can_publish == true`.
- **Success Response (`200 OK`):** Updated `Survey` object.
- **Error Response:** `401`, `403`, `404`, `429`, `500`.

---

### 5.5 Public Surveys & File Uploads

#### `GET /api/v1/public/surveys/{token}`
- **Description & Business Behavior:** Retrieves the published survey version definition (`Version.Definition`) along with availability status (`availability`: `accepting`, `scheduled`, `expired`, `limit_reached`, or `closed`) and workspace timezone. Denies access (`404`) if the survey status is `draft`, `archived`, `deleted`, or `public == false`.
- **Path Parameters:** `token` (`string`) — Public survey token (`survey.token`).
- **Access / Authentication:** Public (Rate limit bucket `public`: 240 req/min).
- **Success Response (`200 OK`):**
  ```json
  {
    "definition": {
      "title": "Customer Satisfaction Survey",
      "description": "...",
      "questions": [ ... ]
    },
    "version_id": "version-survey-01",
    "availability": "accepting",
    "timezone": "Asia/Bangkok",
    "start_at": "",
    "end_at": ""
  }
  ```
- **Error Response:** `404` (token not found or survey not publicly available), `429`, `500`.

#### `POST /api/v1/public/surveys/{token}/uploads`
- **Description & Business Behavior:** Uploads a single file for a `file`-type question on a survey whose status is `availability == "accepting"`. The file is validated against the question's maximum size (`1–5 MB`), allowed extensions (`pdf`, `png`, `jpg`/`jpeg`, `txt`), actual magic bytes / MIME via `http.DetectContentType`, valid UTF-8 without null bytes for `.txt`, and rejection of PDFs containing `/javascript`, `/embeddedfile`, or `/launch`. The file is stored temporarily at `<DATA_DIR>/uploads/<upload_id>` with an empty `response_id` (automatically cleaned up by background cleanup after 24 hours if never linked to a response).
- **Path Parameters:** `token` (`string`) — Public survey token.
- **Access / Authentication:** Public (Rate limit bucket `public`: 240 req/min).
- **Request Body (`multipart/form-data`, max request `6 MiB`):**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `question_id` | `string` | Yes | Must reference a `file`-type question ID in the active survey version | Target question ID |
| `file` | `file` | Yes | Non-empty, `<= max_mb` MB (max 5 MB), matching extension & MIME (`pdf`, `png`, `jpg`, `txt`), filename max 180 chars | Uploaded file |

- **Success Response (`201 Created`):**
  ```json
  {
    "id": "e1f2a3b4c5d6e7f80910111213141516",
    "filename": "feedback.txt",
    "size": 24
  }
  ```
- **Error Response:** `404` (survey not found), `409` (`"Survei tidak menerima unggahan."`), `422` (size exceeds limit, invalid multipart format, file question not found, MIME/extension mismatch, unsafe PDF/TXT content), `429`, `500`.
- **Example `curl`:**
  ```bash
  curl -i -X POST http://127.0.0.1:8080/api/v1/public/surveys/<TOKEN>/uploads \
    -F "question_id=attachment" \
    -F "file=@./dokumen.pdf"
  ```

#### `POST /api/v1/public/surveys/{token}/responses`
- **Description & Business Behavior:** Submits respondent answers transactionally and **idempotently**:
  - The response ID is deterministically computed from `SHA-256("<token>:<Idempotency-Key>")`, while the fingerprint is computed from the JSON payload hash (`version_id` + `answers`).
  - If `response_id` already exists with the same `fingerprint`, returns `200 OK` with `"replayed": true` without duplicating data. If `fingerprint` differs, returns `409 Conflict`.
  - Ensures the survey status is `availability == "accepting"`, `version_id` matches the active `survey.version_id`, and all answers pass per-question-type validation (including disallowing unknown `question_id`s).
  - Links uploaded files (`uploads`) referenced by `file` questions to the corresponding `response_id`.
- **Path Parameters:** `token` (`string`) — Public survey token.
- **Custom Request Headers:**

| Header | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- |
| `Idempotency-Key` | Yes | Length 16–150 chars | Unique submission key to prevent duplicates from network retries |

- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `version_id` | `string` | Yes | Must match the currently published `survey.version_id` | Survey definition version ID |
| `answers` | `object` (`map[string]any`) | Yes | Keys must be question IDs existing in that version; values validated per type (`string`, `string[]`, integer `number` for `rating`/`scale`, `YYYY-MM-DD` for `date`, unused `upload_id` for `file`) | Map of respondent answers |

```json
{
  "version_id": "version-survey-01",
  "answers": {
    "name": "Siti Aminah",
    "satisfaction": 5,
    "discovery": "Media sosial",
    "features": ["Kemudahan penggunaan", "Desain & tampilan"],
    "recommend": 9
  }
}
```
- **Success Response (`201 Created` for new submission, `200 OK` for idempotent replay):**
  ```json
  {
    "response_id": "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
    "submitted_at": "2026-11-27T07:25:00.000000Z",
    "message": "Terima kasih! Jawaban Anda telah tersimpan.",
    "replayed": false
  }
  ```
- **Error Response:** `400`, `404`, `409` (survey not `accepting`, stale `version_id`, or `Idempotency-Key` conflict), `422` (invalid `Idempotency-Key` or invalid answer `error.fields`), `429`, `500`.
- **Example `curl`:**
  ```bash
  curl -i -X POST http://127.0.0.1:8080/api/v1/public/surveys/<TOKEN>/responses \
    -H "Content-Type: application/json" \
    -H "Idempotency-Key: resp-client-uuid-0001" \
    -d '{"version_id":"version-survey-01","answers":{"satisfaction":5,"discovery":"Media sosial","recommend":9}}'
  ```

#### `GET /api/v1/uploads/{upload}`
- **Description & Business Behavior:** Downloads an uploaded file that is already linked to a response (`f.ResponseID != ""`). Verifies `read` permission on the owning survey, then streams the file with `Content-Security-Policy: sandbox` and `Content-Disposition: attachment` headers.
- **Path Parameters:** `upload` (`string`) — Upload ID.
- **Access / Authentication:** Workspace member with `read` permission (`owner`, `analyst`, or `editor` with `can_read=true`) matching `survey_ids`.
- **Success Response (`200 OK`):** Binary file stream.
- **Error Response:** `401`, `403`, `404` (record missing, `response_id` still empty, or physical file missing), `429`, `500`.

---

### 5.6 Responses & Analytics

#### `GET /api/v1/surveys/{survey}/responses`
- **Description & Business Behavior:** Retrieves a list of survey responses with date filtering based on workspace timezone, sorting, and pagination. The `fingerprint` field is stripped before returning.
- **Path Parameters:** `survey` (`string`) — Survey ID.
- **Query Parameters:**

| Name | Type | Required | Default / Limits | Description |
| :--- | :--- | :--- | :--- | :--- |
| `from` | `string` | No | `YYYY-MM-DD` (workspace timezone) | Start submission date (inclusive) |
| `to` | `string` | No | `YYYY-MM-DD` (workspace timezone) | End submission date (inclusive until end of day) |
| `sort` | `string` | No | Default newest (`DESC`), set `oldest` for oldest (`ASC`) | Sort order by `submitted_at` |
| `page` | `integer` | No | Default `1` (`< 1` normalized to `1`) | Page number |
| `size` | `integer` | No | Default `15`, valid range `1–100` (out of range falls back to `15`) | Items per page |

- **Access / Authentication:** Member with `read` permission.
- **Success Response (`200 OK`):**
  ```json
  {
    "items": [
      {
        "id": "...",
        "survey_id": "survey-01",
        "version_id": "version-survey-01",
        "snapshot": { "title": "...", "description": "...", "questions": [ ... ] },
        "answers": { "satisfaction": 5 },
        "submitted_at": "2026-11-27T07:25:00Z"
      }
    ],
    "total": 348,
    "page": 1,
    "size": 15
  }
  ```
- **Error Response:** `401`, `403`, `404`, `422` (`from`/`to` format not `YYYY-MM-DD` or `to < from`), `429`, `500`.

#### `GET /api/v1/responses/{response}`
- **Description & Business Behavior:** Retrieves full details of a single response (including the question `snapshot` at submission time and `answers`).
- **Path Parameters:** `response` (`string`) — Response ID.
- **Access / Authentication:** Member with `read` permission on the response's owning survey.
- **Success Response (`200 OK`):** `Response` object without `fingerprint`.
- **Error Response:** `401`, `403`, `404`, `429`, `500`.

#### `GET /api/v1/surveys/{survey}/analytics`
- **Description & Business Behavior:** Computes aggregate statistics across all survey responses matching the date filter: groups identical questions across revisions by `questionKey` (first 12 characters of the question definition SHA-256), calculates `answered`, `empty`, `total`, `counts` and `percentages` distributions, `mean` and `median` (for `rating` & `scale`), up to 30 text answer samples (`short` & `paragraph`), and submission trends (`day`, `week`, or `month`).
- **Path Parameters:** `survey` (`string`) — Survey ID.
- **Query Parameters:**

| Name | Type | Required | Default / Limits | Description |
| :--- | :--- | :--- | :--- | :--- |
| `from` | `string` | No | `YYYY-MM-DD` | Start date filter |
| `to` | `string` | No | `YYYY-MM-DD` | End date filter |
| `interval` | `string` | No | `auto` (or `day`, `week`, `month`) | Trend granularity (`auto`: `day` ≤90 days, `week` >90 days, `month` >365 days) |

- **Access / Authentication:** Member with `read` permission.
- **Success Response (`200 OK`):**
  ```json
  {
    "total": 348,
    "trend": { "2026-11-26": 12, "2026-11-27": 8 },
    "interval": "day",
    "questions": [
      {
        "key": "a1b2c3d4e5f6",
        "question": { "id": "satisfaction", "type": "rating", "title": "...", "required": true, "config": { "min": 1, "max": 5 } },
        "answered": 348,
        "empty": 0,
        "total": 348,
        "counts": { "1": 0, "2": 0, "3": 110, "4": 120, "5": 118 },
        "percentages": { "1": 0, "2": 0, "3": 31.6, "4": 34.48, "5": 33.9 },
        "mean": 4.02,
        "median": 4,
        "texts": []
      }
    ],
    "first_at": "2026-10-30T08:00:00Z",
    "last_at": "2026-11-27T07:00:00Z",
    "timezone": "Asia/Bangkok"
  }
  ```
- **Error Response:** `401`, `403`, `404`, `422` (invalid date range or `interval`), `429`, `500`.

---

### 5.7 Data Export (Asynchronous)

#### `POST /api/v1/surveys/{survey}/exports`
- **Description & Business Behavior:** Schedules an asynchronous export job (`status: "pending"`) to generate a CSV file (with UTF-8 BOM and CSV formula injection protection prefixing `'` on `=`, `+`, `-`, `@` characters) or XLSX file in the `<DATA_DIR>/exports/` directory. If the server restarts before completion, `pending` jobs are automatically resumed by `ResumeExports()`.
- **Path Parameters:** `survey` (`string`) — Survey ID.
- **Access / Authentication:** Member with `export` permission (`owner` or `can_export == true`).
- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `format` | `string` | Yes | Must be `"csv"` or `"xlsx"` | Output file format |
| `from` | `string` | No | Empty or `YYYY-MM-DD` | Response start date filter |
| `to` | `string` | No | Empty or `YYYY-MM-DD` | Response end date filter |

- **Success Response (`202 Accepted`):**
  ```json
  {
    "id": "f0e1d2c3b4a5968778695a4b3c2d1e0f",
    "survey_id": "survey-01",
    "user_id": "demo-owner",
    "format": "csv",
    "from": "",
    "to": "",
    "status": "pending",
    "created_at": "2026-11-27T07:30:00Z"
  }
  ```
- **Error Response:** `400`, `401`, `403`, `404`, `422` (invalid format or date range), `429`, `500`.

#### `GET /api/v1/exports/{export}`
- **Description & Business Behavior:** Checks the status of an export job (`pending`, `ready`, or `failed`). Only the export creator (`job.UserID == currentUser.ID`) who still has `export` permission on the related survey can access it.
- **Path Parameters:** `export` (`string`) — Export ID.
- **Access / Authentication:** Export creator with `export` permission.
- **Success Response (`200 OK`):** `Export` object.
- **Error Response:** `401`, `403` (export belongs to another user or lacks `export` permission), `404`, `429`, `500`.

#### `GET /api/v1/exports/{export}/download`
- **Description & Business Behavior:** Downloads the exported file with status `"ready"` under the filename `surveyhub-<8_char_id>.<format>`.
- **Path Parameters:** `export` (`string`) — Export ID.
- **Access / Authentication:** Export creator with `export` permission.
- **Success Response (`200 OK`):** CSV or XLSX file with `Content-Disposition: attachment` header.
- **Error Response:** `401`, `403`, `404`, `409` (`"File ekspor belum siap."`), `410` (`"File ekspor tidak tersedia. Buat ekspor baru."`), `429`, `500`.

---

### 5.8 Workspace Team & Invitations

#### `GET /api/v1/workspaces/{workspace}/members`
- **Description & Business Behavior:** Retrieves the list of workspace members (along with profile summaries `id`, `name`, `email`, `status`). If the caller is `owner`, also returns the `invitations` list (without `token_hash`; `pending` invitations past `expires_at` are shown with status `"expired"`). For non-`owner`s, `invitations` is an empty array `[]`.
- **Path Parameters:** `workspace` (`string`).
- **Access / Authentication:** Workspace member.
- **Success Response (`200 OK`):**
  ```json
  {
    "members": [
      {
        "membership": { "id": "ws:uid", "workspace_id": "ws", "user_id": "uid", "role": "owner", "can_publish": true, "can_read": true, "can_export": true, "survey_ids": [] },
        "user": { "id": "uid", "name": "Dimas Pratama", "email": "dimas@surveyhub.demo", "status": "active" }
      }
    ],
    "invitations": []
  }
  ```
- **Error Response:** `401`, `403`, `429`, `500`.

#### `POST /api/v1/workspaces/{workspace}/members`
- **Description & Business Behavior:** Invites a user via email to join as `editor` or `analyst` with a 7-day invitation expiration. Rejects if the email is already a member or has an active `pending` invitation. Sends an email with the link `<PUBLIC_ORIGIN>/invite?token=<token>` via SMTP (or `.eml` in dev mode) and includes `development_link` in the JSON response if `APP_ENV != "production"`. Logs the activity `"Anggota diundang"`.
- **Path Parameters:** `workspace` (`string`).
- **Access / Authentication:** `owner` only.
- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `email` | `string` | Yes | Valid email, normalized to lowercase | Invitee email |
| `role` | `string` | Yes | Must be `"editor"` or `"analyst"` | Workspace role |

- **Success Response (`201 Created`):**
  ```json
  {
    "invitation": {
      "id": "...",
      "workspace_id": "...",
      "email": "rekan@example.com",
      "role": "editor",
      "status": "pending",
      "expires_at": "2026-12-04T07:30:00Z",
      "created_at": "2026-11-27T07:30:00Z"
    },
    "development_link": "http://localhost:5173/invite?token=..."
  }
  ```
  *(The `development_link` field is omitted when `APP_ENV=production`.)*
- **Error Response:** `400`, `401`, `403`, `409` (already a member / active invitation exists), `422`, `429`, `500`, `503` (SMTP email delivery failed).

#### `PATCH /api/v1/workspaces/{workspace}/members/{member}`
- **Description & Business Behavior:** Updates a non-`owner` member's role (`editor`/`analyst`), permission flags (`can_publish`, `can_read`, `can_export`), and `survey_ids` assignment list. Returns the updated list of members & invitations (calls `s.members`).
- **Path Parameters:**
  - `workspace` (`string`) — Workspace ID.
  - `member` (`string`) — Member ID (`<workspace_id>:<user_id>`).
- **Access / Authentication:** `owner` only.
- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `role` | `string` | Yes | Must be `"editor"` or `"analyst"` | New member role |
| `can_publish` | `boolean` | No | Boolean | Permission to publish & update settings |
| `can_read` | `boolean` | No | Boolean | Permission to view responses, analytics, & uploads |
| `can_export` | `boolean` | No | Boolean | Permission to export CSV/XLSX |
| `survey_ids` | `string[]` | No | Each ID must be a non-deleted survey belonging to this workspace; empty `[]` means access to all surveys | Survey access restriction |

- **Success Response (`200 OK`):** Same as `GET /api/v1/workspaces/{workspace}/members`.
- **Error Response:** `400`, `401`, `403` (not `owner` or attempting to modify `owner`), `404`, `422`, `429`, `500`.

#### `DELETE /api/v1/workspaces/{workspace}/members/{member}`
- **Description & Business Behavior:** Removes a non-`owner` member's membership from the workspace and logs the activity `"Akses anggota dicabut"`.
- **Path Parameters:** `workspace` (`string`), `member` (`string`).
- **Access / Authentication:** `owner` only.
- **Success Response (`200 OK`):** `{"ok": true}`
- **Error Response:** `401`, `403` (not `owner` or attempting to remove `owner`), `404`, `429`, `500`.

#### `DELETE /api/v1/workspaces/{workspace}/invitations/{invitation}`
- **Description & Business Behavior:** Changes the invitation status to `"revoked"` and logs the activity `"Undangan dibatalkan"`.
- **Path Parameters:** `workspace` (`string`), `invitation` (`string`).
- **Access / Authentication:** `owner` only.
- **Success Response (`200 OK`):** `{"ok": true}`
- **Error Response:** `401`, `403`, `404`, `429`, `500`.

#### `POST /api/v1/invitations/accept`
- **Description & Business Behavior:** Accepts an invitation using the raw token. Verifies `pending` status, non-expiration, and `invitation.email == currentUser.email`. Creates a `Member` record (if `role == "analyst"`, automatically sets `can_read: true` and `can_export: true`; if `editor`, all flags default to `false`), changes invitation status to `"accepted"`, and logs the activity `"Undangan diterima"`.
- **Access / Authentication:** Authenticated user (must be logged in with the invitee's email).
- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `token` | `string` | Yes | Must match the hash of an active `pending` invitation | Token from invitation link |

- **Success Response (`200 OK`):** `{"ok": true}`
- **Error Response:** `400`, `401`, `403` (account email does not match invitation email), `404` (invitation or workspace not found), `409` (already a member), `422` (invitation already used or expired), `429`, `500`.

---

### 5.9 Platform Administration

#### `GET /api/v1/admin`
- **Description & Business Behavior:** Returns the list of all platform users (without `password_hash`, filterable via `q` query), total counts `user_count`, `survey_count`, `response_count`, `workspace_count`, and up to 100 latest platform-wide activity logs.
- **Query Parameters:** `q` (`string`, optional) — Case-insensitive substring filter on combined `name + email`.
- **Access / Authentication:** User with `user.admin == true`.
- **Success Response (`200 OK`):**
  ```json
  {
    "users": [ ... ],
    "user_count": 6,
    "survey_count": 16,
    "response_count": 1383,
    "workspace_count": 1,
    "logs": [ ... ]
  }
  ```
- **Error Response:** `401`, `403` (`"Akses administrator diperlukan."`), `429`, `500`.

#### `PATCH /api/v1/admin/users/{user}`
- **Description & Business Behavior:** Changes the target user's account status (`"active"` or `"disabled"`). Accounts with `admin == true` cannot be disabled/modified via this endpoint (`403`). Logs activity under the `"platform"` scope. Users with status `"disabled"` are immediately rejected on login as well as when accessing active sessions (`401`).
- **Path Parameters:** `user` (`string`) — Target user ID.
- **Access / Authentication:** User with `user.admin == true`.
- **Request Body:**

| Name | Type | Required | Validation / Rules | Description |
| :--- | :--- | :--- | :--- | :--- |
| `status` | `string` | Yes | Must be `"active"` or `"disabled"` | New account status |

- **Success Response (`200 OK`):** `{"ok": true}`
- **Error Response:** `400`, `401`, `403` (not admin or target is an admin account), `404`, `422`, `429`, `500`.

---

## 6. Real-Time / WebSocket / SSE / Webhooks

SurveyHub **does not use** WebSockets, Server-Sent Events (SSE), or Webhooks. All communication runs purely over **HTTP REST** (including checking asynchronous export status by polling `GET /api/v1/exports/{export}`).

---

## 7. Rate Limiting, Security & Operational Notes

- **Rate Limiting (`internal/api/server.go`):** Per-IP (`r.RemoteAddr`) limiting in a 1-minute sliding window (in-memory, cleans up old entries if bucket count > 10,000):
  - Endpoints containing `/auth/`: **30 requests / minute**
  - Endpoints containing `/public/`: **240 requests / minute**
  - Other endpoints (general): **1,500 requests / minute**
  - When exceeded, returns HTTP `429` with `Retry-After: 60` header.
- **Security Headers & Origin Check:**
  - The backend always sets `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, and `Cache-Control: no-store`.
  - Mutation requests (other than `GET`/`HEAD`) that include an `Origin` header must match `PUBLIC_ORIGIN` exactly.
  - Frontend Nginx (Docker) limits `client_max_body_size 6m` and only allows `frame-ancestors *` embedding on the public `/s/` route.
- **Payload & File Size Limits:**
  - JSON payload: max **2 MiB** (`2<<20` bytes).
  - Multipart upload request: max **6 MiB** (`6<<20` bytes); file content per question: max **5 MiB** (`1–5 MB` per question config).
  - Supported file types: `pdf`, `png`, `jpg`/`jpeg`, `txt` (with magic bytes / `http.DetectContentType` validation and blocking of risky PDFs containing `/javascript`, `/embeddedfile`, `/launch`).
- **Default & Maximum Pagination:**
  - `GET /api/v1/surveys/{survey}/responses`: default `page` `1`, default `size` `15`, maximum `100`.
  - `GET /api/v1/workspaces/{workspace}/dashboard`: `activity` limited to a maximum of `8` latest entries.
  - `GET /api/v1/admin`: `logs` limited to a maximum of `100` latest entries.
  - `GET /api/v1/surveys/{survey}/analytics`: `texts` per text question limited to a maximum of `30` samples.
- **Background Jobs & CLI Flags (`cmd/server/main.go`):**
  - `StartMaintenance()` runs at server startup and every 1 hour to delete orphan uploaded files (`response_id == ""`) older than 24 hours.
  - `ResumeExports()` automatically resumes `pending` export jobs when the server starts.
  - Available CLI flags: `-seed` (non-production only, populates 6 demo accounts & 16 sample surveys), `-backup <path>` (`VACUUM INTO` for SQLite only), and `-purge` (permanently deletes surveys soft-deleted more than 30 days ago along with all related versions, responses, uploads, and exports).
- **Development Email:** If `SMTP_HOST` is empty in non-production mode, password reset and invitation emails are not sent over the network, but saved as `.eml` files in `<DATA_DIR>/mail/`. In `APP_ENV=production` mode, `SMTP_HOST` is required.
