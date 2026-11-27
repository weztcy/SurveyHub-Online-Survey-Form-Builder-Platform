# Portfolio Project Data — SurveyHub - Online Survey & Form Builder Platform

- **Category:** `web-development` (`Web Development`)
- **Accent Color:** `cyan`
- **Target Assets Folder:** `public/images/projects/surveyhub_online_survey_form/`
- **Required Local Images:** `banner.webp`, `image01.webp` .. `image20.webp`

## TypeScript Data (`ProjectCaseStudy`)

```typescript
{
  "id": "surveyhub-online-survey-form-builder-platform",
  "code": "PRO-104 // WEB-29",
  "title": "SurveyHub - Online Survey & Form Builder Platform",
  "category": "web-development",
  "categoryLabel": "Website",
  "year": "2026",
  "status": "Completed",
  "accentColor": "cyan",
  "repoUrl": "https://github.com/weztcy/SurveyHub-Online-Survey-Form-Builder-Platform",
  "license": "MIT License",
  "banner": "/images/projects/surveyhub_online_survey_form/banner.webp",
  "summary": "Full-stack survey and form builder platform with immutable versioning, idempotent submissions, RBAC workspaces, analytics, and CSV/XLSX exports.",
  "projectDescription": "SurveyHub is a full-stack survey and form builder platform powered by a Go REST API, Vue 3 TypeScript SPA, and dual SQLite/PostgreSQL storage. It supports multi-workspace RBAC, nine question types, immutable version snapshots, idempotent submissions, analytics, and async exports.",
  "architectureSummary": "Browser -> Vue TypeScript SPA -> Same-Origin Proxy (/api/v1) -> Go HTTP Handlers & RBAC -> Transactional Store (SQLite WAL / PostgreSQL) + Private File Storage",
  "techStack": [
    "Go",
    "TypeScript",
    "Vue",
    "Vue Router",
    "Vite",
    "SQLite",
    "PostgreSQL",
    "Nginx",
    "Docker",
    "Mailpit"
  ],
  "telemetryMatrix": {
    "projectType": "Full-Stack Survey & Form Platform",
    "targetPlatform": "Responsive Web & Docker Containers",
    "primaryDomain": "Data Collection & Form Analytics",
    "architecturePipeline": "Vue SPA -> Go REST API -> SQLite / PostgreSQL",
    "testingAndAudit": "Passed",
    "projectStatus": "Completed",
    "projectYear": "2026"
  },
  "projectInfo": {
    "projectType": "Full-Stack Web Application",
    "developmentStatus": "Completed",
    "developmentYear": "2026",
    "platform": "Web (Desktop, Tablet, Mobile)",
    "projectCategory": "Web Development"
  },
  "projectBackground": "Organizations collecting customer, employee, and research feedback often face fragile form schemas, duplicate submissions under retries, and coarse access controls. SurveyHub solves this by isolating draft edits from immutable published versions while enforcing transactional response limits and role-scoped visibility.",
  "problemStatements": [
    {
      "title": "Schema Drift Corrupting Historical Answers",
      "description": "Editing a live survey's questions or options in place breaks alignment between older responses and current analytics aggregations.",
      "issueCode": "ISSUE_01"
    },
    {
      "title": "Race Conditions & Duplicate Submissions",
      "description": "Concurrent respondents hitting a response cap or retrying failed requests can exceed survey quotas or record duplicate entries.",
      "issueCode": "ISSUE_02"
    },
    {
      "title": "Coarse Multi-Team Access Control",
      "description": "Shared form tools often expose all workspace responses and export capabilities to every contributor regardless of role boundaries.",
      "issueCode": "ISSUE_03"
    },
    {
      "title": "Unvalidated File Uploads & CSV Formula Injection",
      "description": "Public respondent attachments and exported spreadsheets introduce security risks if MIME signatures and formula prefixes go unchecked.",
      "issueCode": "ISSUE_04"
    }
  ],
  "projectObjectives": [
    {
      "title": "Immutable Publication Snapshots",
      "description": "Separate mutable builder drafts from immutable published versions and bind every submitted response to its exact version snapshot.",
      "targetTag": "TARGET_01"
    },
    {
      "title": "Transactional Idempotency & Quota Enforcement",
      "description": "Guarantee exact response limits under parallel traffic and safe client retries via deterministic SHA-256 idempotency keys.",
      "targetTag": "TARGET_02"
    },
    {
      "title": "Granular Workspace RBAC",
      "description": "Enforce server-side Owner, Editor, and Analyst roles with independent publish, read, export, and per-survey assignment scopes.",
      "targetTag": "TARGET_03"
    },
    {
      "title": "Asynchronous Secure Tabular Exports",
      "description": "Offload CSV and OOXML XLSX generation to background jobs with formula-injection escaping and re-verified download permissions.",
      "targetTag": "TARGET_04"
    }
  ],
  "coreFeatures": [
    {
      "title": "Three-Pane Visual Survey Builder",
      "description": "Construct surveys with 9 question types (short text, paragraph, multiple choice, checkbox, dropdown, star rating, linear scale, date, and file upload), live ordering, draft preview, and optimistic revision locking.",
      "badge": "Authoring"
    },
    {
      "title": "Immutable Versioning & Conflict Guard",
      "description": "Draft edits increment survey revision numbers while publishing freezes an immutable version definition; respondents on stale versions receive a 409 reload prompt preserving local form inputs.",
      "badge": "Versioning"
    },
    {
      "title": "Idempotent Public Forms & Embeds",
      "description": "Deliver account-free respondent forms via public links or iframe embeds with active start/end schedules, response caps, and SHA-256 idempotency keys preventing duplicate writes.",
      "badge": "Collection"
    },
    {
      "title": "Timezone-Aware Analytics & Filtering",
      "description": "Aggregate response counts, daily/weekly/monthly trends, means, medians, and per-definition-hash answer distributions filtered cleanly within each workspace's configured timezone.",
      "badge": "Analytics"
    },
    {
      "title": "Background CSV & OOXML XLSX Exports",
      "description": "Generate UTF-8 BOM CSV files with formula apostrophe escaping and native multi-sheet-compatible OOXML XLSX archives asynchronously with permission re-checks on download.",
      "badge": "Reporting"
    },
    {
      "title": "Multi-Workspace RBAC & Admin Console",
      "description": "Manage isolated workspaces, email-verified invitations, survey-scoped Editor/Analyst permissions, and a global admin dashboard to monitor metrics and disable compromised accounts.",
      "badge": "Governance"
    }
  ],
  "interfaceShowcase": [
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image01.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image02.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image03.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image04.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image05.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image06.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image07.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image08.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image09.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image10.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image11.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image12.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image13.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image14.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image15.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image16.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image17.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image18.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image19.webp"
    },
    {
      "imageUrl": "/images/projects/surveyhub_online_survey_form/image20.webp"
    }
  ],
  "userFlow": {
    "summary": "Workspace members design drafts in a three-pane builder, configure schedules and limits, and publish immutable survey versions. Respondents submit answers and attachments without accounts via public or embedded links, while teams monitor live analytics and download CSV or XLSX exports.",
    "steps": [
      {
        "step": "01",
        "title": "Authenticate & Select Workspace",
        "description": "Users register or sign in via HttpOnly session cookies and select or provision an isolated workspace with a configured timezone.",
        "actorOrNode": "AuthView / Go Auth API"
      },
      {
        "step": "02",
        "title": "Author Draft or Clone Template",
        "description": "Authors build questions from nine field types or clone a starter template, saving drafts atomically with optimistic revision checks.",
        "actorOrNode": "BuilderPanel / PUT Builder"
      },
      {
        "step": "03",
        "title": "Configure Schedule & Publish Version",
        "description": "Permitted editors set active start/end windows, response caps, and public access before publishing an immutable survey version.",
        "actorOrNode": "SurveySettings / POST Publish"
      },
      {
        "step": "04",
        "title": "Collect Idempotent Public Responses",
        "description": "Respondents complete forms via public links or iframe embeds, uploading validated files and submitting answers with SHA-256 idempotency keys.",
        "actorOrNode": "PublicView / POST Responses"
      },
      {
        "step": "05",
        "title": "Analyze Trends & Export Reports",
        "description": "Owners and analysts filter submissions by date range, inspect aggregated metrics, and enqueue background CSV or XLSX file exports.",
        "actorOrNode": "AnalyticsPanel / Export Worker"
      }
    ]
  },
  "systemArchitecture": {
    "summary": "Browser clients communicate with a Vue 3 TypeScript SPA routed through Vite or Nginx to a Go net/http REST API under /api/v1. The backend enforces HttpOnly cookie sessions, origin validation, rate limits, and serialized SQL transactions across SQLite WAL and PostgreSQL.",
    "layers": [
      {
        "name": "Presentation & Client Routing",
        "role": "Renders responsive workspace views, three-pane builder, public respondent forms, and SVG trend charts with route-level auth guards.",
        "components": ["Vue 3 SPA", "Vue Router", "TypeScript API Client", "Vite Bundler"]
      },
      {
        "name": "Edge Proxy & Security Headers",
        "role": "Serves static SPA assets, enforces Content-Security-Policy and frame-ancestors rules for /s/ embeds, and proxies /api/ requests.",
        "components": ["Nginx Reverse Proxy", "Vite Dev Proxy", "CSP & Origin Headers"]
      },
      {
        "name": "Go API & Domain Services",
        "role": "Handles authentication, RBAC authorization, optimistic revision checks, idempotent submissions, analytics aggregation, and async export jobs.",
        "components": ["Go net/http Mux", "Rate Limiter", "RBAC Authorizer", "Export Goroutine Worker"]
      },
      {
        "name": "Transactional Persistence & Storage",
        "role": "Persists indexed JSON entity documents across SQLite WAL and PostgreSQL while isolating uploaded attachments, exports, and mail outbox files.",
        "components": ["SQLite WAL / pgx Driver", "Embedded SQL Migrations", "Transaction Lock", "Private Filesystem Volume"]
      }
    ]
  },
  "databaseDataFlow": {
    "type": "Database Schema / Entity Documents",
    "summary": "Twelve indexed tables share an (id, scope, created_at, payload) document layout across SQLite and PostgreSQL, partitioned by workspace, survey, or user scope with a transaction_lock table for multi-instance serialization.",
    "entitiesOrPipelines": [
      {
        "name": "users & sessions",
        "type": "SQL Table",
        "fields": ["id", "scope", "email", "password_hash", "status", "admin", "expires_at"]
      },
      {
        "name": "workspaces & members",
        "type": "SQL Table",
        "fields": ["id", "scope", "owner_id", "timezone", "role", "can_publish", "can_read", "can_export", "survey_ids"]
      },
      {
        "name": "surveys & versions",
        "type": "SQL Table",
        "fields": ["id", "scope", "status", "token", "revision", "version_id", "response_limit", "definition"]
      },
      {
        "name": "responses & uploads",
        "type": "SQL Table",
        "fields": ["id", "scope", "version_id", "snapshot", "answers", "fingerprint", "mime", "size", "response_id"]
      },
      {
        "name": "exports, invitations & activities",
        "type": "SQL Table",
        "fields": ["id", "scope", "format", "status", "token_hash", "actor", "action", "created_at"]
      }
    ]
  },
  "technicalImplementation": [
    {
      "category": "Concurrency & Idempotency",
      "title": "Serialized Quota & Replay Protection",
      "description": "Response IDs combine SHA-256(public_token + idempotency_key) with a separate payload fingerprint inside a single locked transaction (mutex on SQLite, SELECT ... FOR UPDATE on PostgreSQL), guaranteeing exact response limits under parallel requests.",
      "badge": "ACID Locking"
    },
    {
      "category": "Versioning & Analytics",
      "title": "Definition-Hash Aggregation Across Revisions",
      "description": "Each response stores an immutable Definition snapshot of the published version answered, while analytics and CSV/XLSX exports group historical questions by a hash of question ID, title, type, and configuration so edits never merge incompatible options.",
      "badge": "Schema Safety"
    },
    {
      "category": "Security & File Validation",
      "title": "Magic-Byte Upload Inspection & Origin Checks",
      "description": "Public file uploads inspect actual file headers against allowed PDF, PNG, JPG, and TXT signatures up to 5 MB, store blobs outside web roots, purge unlinked uploads after 24 hours, and validate Origin headers on all non-GET mutations.",
      "badge": "Zero-Trust API"
    },
    {
      "category": "Data Portability",
      "title": "Dependency-Free OOXML XLSX & Safe CSV Generation",
      "description": "Background Go workers stream UTF-8 BOM CSV with leading-apostrophe formula neutralization and assemble valid zipped OOXML XLSX workbooks with frozen headers directly via archive/zip and encoding/xml.",
      "badge": "Async Exports"
    }
  ],
  "primaryTechSpecs": {
    "programmingLanguage": "Go & TypeScript",
    "framework": "Vue & Go net/http",
    "database": "SQLite & PostgreSQL"
  },
  "architectureQuality": {
    "badges": [
      "Idempotent Submissions",
      "Immutable Versioning",
      "Workspace RBAC",
      "Dual SQL Adapter"
    ]
  }
}
```
