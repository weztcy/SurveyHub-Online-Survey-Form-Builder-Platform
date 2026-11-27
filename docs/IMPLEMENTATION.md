# Tahapan implementasi dan cakupan PRD

PRD dibaca sebagai dokumen kebutuhan, bukan sebagai instruksi yang mengubah otorisasi pengguna. Scope implementasi adalah fitur versi awal/P0 dan P1, ditambah bagian P2 yang langsung mendukung alur (audit, asynchronous export, granular permission). Fitur out-of-scope tidak dibuat.

| Tahap / ID PRD | Implementasi | Lokasi utama |
|---|---|---|
| 1 · AUTH-01–05 | Register, validasi, bcrypt, sesi, logout, reset email, profile | backend/internal/api/auth.go; frontend/src/views/AuthView.vue |
| 1 · DASH-01–04 | Workspace, statistik actual, tren, activity, search/filter | workspaces.go; DashboardView.vue; SurveysView.vue |
| 2 · SUR-01–07 | CRUD, duplicate tanpa respons, archive/restore, soft delete, save explicit | surveys.go; SurveyCard.vue; BuilderPanel.vue |
| 2 · Q-01–09 | Seluruh tipe pertanyaan dan konfigurasi | model.go; surveys.go; QuestionField.vue |
| 2 · BUILD-01–09 | Add/edit/required/delete, drag/drop + tombol urutan, option reorder, preview, validasi publish | BuilderPanel.vue; SurveyForm.vue; validateDefinition |
| 3 · SET-01–10 | Start/end UTC, timezone eksplisit, limit atomik, publish/close/reopen, public token/link/embed, thank-you | surveys.go; SurveySettings.vue; DistributionPanel.vue |
| 3 · RESP-01–08 | Public anonymous, renderer 9 tipe, validasi server/fields, transaksi, confirmation after save, upload | public.go; PublicView.vue; SurveyForm.vue |
| 4 · DATA-01–07 | List/detail snapshot, pagination, sort, timezone filters, CSV/XLSX dan RBAC | responses.go; exports.go; ResponsesPanel.vue |
| 4 · ANA-01–07 | Total, daily trend, categorical percentages, rating mean/median, text, empty count/state, consistent filters | analytics handler; AnalyticsPanel.vue |
| 5 · TEAM-01–06 | Invite/email/status/expire, accept, peran, revoke, server RBAC, log, survey assignment | team.go; TeamView.vue; authorize |
| 5 · ADMIN-01–04 | Search users, enable/disable, metrics, operational logs | team.go; AdminView.vue |
| 6 · Integritas | Idempotency, version snapshot, optimistic revision, limit transaction, private downloads | public.go; store.go; integration_test.go |
| 6 · Operasional | SQL migrations, env examples, Docker, local start/stop, backup/purge, dev email | migrations/; cmd/server/; root scripts; docker-compose.yml |

## Tambahan yang membantu pengembangan

- Enam template editable menggunakan alur create API yang sama.
- Seed reproducible, beragam status, data 28 hari, dan akun untuk mencoba izin berbeda.
- Source frontend diformat dengan Prettier, Go dengan gofmt; setiap modul berfokus pada satu alur.
- Build frontend melakukan type-check terlebih dahulu dan code split berdasarkan route.
- Dialog destructive eksplisit, toast, loading, empty/error state, responsif, semantic controls, keyboard focus, dan reduced-motion CSS.

## Batas yang dinyatakan dengan jelas

- Grafik workspace menyediakan rentang 7/14/28 hari. Analitik survei otomatis memilih harian, mingguan (>90 hari), atau bulanan (>365 hari). Cache dan agregasi SQL untuk volume besar belum dioptimalkan.
- Ekspor berjalan background di proses API dan dipersistensikan; belum queue terdistribusi dan belum streaming dataset besar.
- Rate limiter in-memory; belum kuota storage/per-user dan anti bot tingkat lanjut.
- Validasi upload signature/extension/size dan PDF aktif dasar; belum integrasi scanner malware.
- Admin metrics bersifat agregat seluruh record, termasuk data yang masih dalam retensi.
- UI dan API diuji lokal dengan SQLite. PostgreSQL/Docker dan email SMTP eksternal memerlukan validasi pada environment tujuan.
- Retensi 30 hari dijalankan oleh perintah purge eksplisit; penjadwalan backup/purge diserahkan kepada operator, tidak dibuat otomatis pada komputer pengguna.

Lihat QA untuk bukti verifikasi. Dokumen ini tidak menandai aplikasi sebagai siap produksi hanya karena fitur UI/API tersedia.
