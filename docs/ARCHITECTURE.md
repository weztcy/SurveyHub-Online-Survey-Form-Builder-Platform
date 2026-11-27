# Desain teknis & keputusan produk

## Pemisahan modul

```text
SurveyHub - Online Survey & Form Builder Platform/
├── frontend/
│   ├── src/
│   │   ├── views/           # auth, dashboard, survei, publik, template, team, profile, admin
│   │   ├── components/      # builder, field renderer, form, respons, analitik, ekspor
│   │   ├── lib/             # API client, typed contracts, sesi/workspace state
│   │   ├── App.vue          # shell, navigasi responsif, dialog, toast
│   │   ├── main.ts          # router dan autentikasi route
│   │   └── style.css        # design system dan responsive breakpoints
│   ├── public/             # aset lokal
│   ├── nginx.conf          # SPA fallback dan reverse proxy API untuk Docker
│   └── Dockerfile
├── backend/
│   ├── cmd/server/         # entrypoint, env, seed, backup, purge
│   ├── internal/
│   │   ├── api/            # HTTP, auth, workspace, builder/publish, respons, analytics, exports, team
│   │   ├── model/          # domain entities dan JSON contracts
│   │   ├── store/          # database/sql, transaksi, adapter SQLite/pgx
│   │   └── seed/           # seed reproducible dan contoh 9 tipe pertanyaan
│   ├── migrations/        # embedded SQL dan migration ledger
│   ├── data/              # runtime privat (diabaikan Git)
│   └── bin/               # binary Windows lokal (diabaikan Git)
├── docs/
├── scripts/
├── start.ps1
├── stop.ps1
└── docker-compose.yml
```

Browser → Vue SPA → same-origin `/api/v1` → Go HTTP handler → domain validation/RBAC → SQL store. Vite melakukan proxy saat development; Nginx melakukan proxy pada Docker. Tidak ada penyimpanan respons atau autentikasi palsu di localStorage. LocalStorage hanya menyimpan workspace terakhir; sesi berada dalam cookie HttpOnly dengan token acak dan hash token di database.

Vue SPA dipilih dibanding Nuxt karena SSR tidak dibutuhkan untuk dashboard terlindungi dan formulir publik MVP. API Go tetap terpisah. Referensi resmi: [Vue Quick Start](https://vuejs.org/guide/quick-start.html), [Vite server proxy](https://vite.dev/config/server-options).

## Persistensi

Tabel `users`, `workspaces`, `members`, `surveys`, `versions`, `responses`, `uploads`, `sessions`, `invitations`, `resets`, `activities`, `exports`. Masing-masing memiliki `id`, `scope`, `created_at`, dan `payload` JSON serialized TEXT. `scope` berisi workspace ID, survey ID, atau user ID sesuai entitas. Indeks `(scope, created_at)` menjaga pemisahan resource dan urutan. `schema_migrations` mencatat file SQL yang telah diterapkan. Ini desain entity document yang sama untuk SQLite dan PostgreSQL; bukan skema relasional Question/Answer terpisah. Pertanyaan dan opsi disimpan dalam dokumen survei/versi; jawaban disimpan dalam dokumen response. Data file ada di filesystem privat/volume, bukan payload SQL.

MVP membaca dokumen dalam scope dan menghitung agregat di Go. Peningkatan volume berikutnya: normalisasi tabel response/answer, indeks tanggal bertipe timestamp, agregasi SQL, cache per filter/version, pagination SQL, dan streaming ekspor. Hasil ekspor sudah dikerjakan asynchronous agar request browser tidak menunggu proses file selesai.

SQLite menggunakan WAL dan satu koneksi. Semua transaksi mutasi yang berkaitan dengan integritas menggunakan mutex proses. PostgreSQL menggunakan tambahan `SELECT ... FOR UPDATE` pada satu baris coordinator sehingga pemeriksaan limit/idempotency konsisten bahkan dengan beberapa instance. Lock global ini sengaja konservatif; untuk skala besar pindahkan lock ke baris survey per survei. Rate limiting saat ini in-memory per IP/kategori per proses, bukan limiter terdistribusi. Reverse proxy production harus mengimplementasikan limiter yang mengenali IP asli; API tidak mempercayai sembarang `X-Forwarded-For`.

## Versioning dan konflik

- Builder menyimpan working draft dan menaikkan `revision`.
- Request builder/settings menyertakan revision; perubahan bersamaan menghasilkan 409.
- Publish menyalin judul/deskripsi/pertanyaan ke versi immutable.
- Formulir publik hanya membaca versi published, bukan draft.
- Submit menyertakan `version_id`. Jika versi berubah saat responden mengisi, server menolak 409 dan meminta reload; jawaban dalam form dipertahankan agar bisa disalin.
- Respons menyimpan snapshot lengkap versi yang dijawab. Edit opsi, judul, atau tipe tidak mengubah data lama.
- Analitik dan ekspor mengelompokkan pertanyaan menggunakan hash definisi termasuk ID, teks, tipe, dan konfigurasi. Kolom yang berbeda definisi tidak dicampur diam-diam.

## Pengiriman respons

Id response adalah SHA-256 public token + idempotency key. Payload memiliki fingerprint terpisah. Dalam satu transaksi: cek replay → cek status/periode/limit → cek version → validasi seluruh jawaban dan file → simpan response → hubungkan file. Replay identik menghasilkan response ID yang sama, walaupun batas sudah tercapai. Key sama dengan payload berbeda menghasilkan 409. Request gagal tidak memakan batas. Tidak ada pembatasan identitas responden.

## Keputusan atas poin PRD yang terbuka

| Poin | Keputusan MVP |
|---|---|
| Beberapa workspace | Didukung; register membuat workspace pribadi pertama. |
| Editor publish | Default tidak; owner mengaktifkan izin publish secara eksplisit. Editor demo Nadia diberi izin. |
| Editor melihat/ekspor respons | Izin terpisah `can_read` dan `can_export`; Analyst selalu dapat membaca, ekspor dapat dicabut. |
| Penugasan survei | `survey_ids` kosong = semua; array terisi membatasi semua akses resource survei. |
| Edit jawaban setelah submit | Tidak didukung pada MVP. |
| Satu respons per perangkat | Tidak diterapkan; idempotensi hanya mencegah retry tidak sengaja. |
| CAPTCHA | Tidak diterapkan; ada rate limiting dasar, kebutuhan publik besar perlu evaluasi lanjutan. |
| Upload | PDF/PNG/JPG/TXT, 1–5 MB per pertanyaan, sistem maksimum 5 MB. |
| Hapus respons individual | Tidak disediakan pada MVP; retensi mengikuti penghapusan survei/workspace. |
| Edit survei Published | Disimpan sebagai draft, perlu publikasi versi baru. |
| Email | SMTP configurable; file outbox privat saat development, Mailpit pada Compose. |
| Autentikasi | Dikelola Go saja; Supabase tidak digunakan. |
| File storage | Filesystem privat/volume dengan metadata SQL; dapat diganti adapter S3/R2/Supabase. |
| Zona waktu | Workspace default Asia/Bangkok; input datetime menggunakan zona browser yang ditampilkan; disimpan UTC. Filter tanggal/analitik survei mengikuti timezone workspace. Grafik agregat workspace diberi label UTC. |
| Retensi | Soft delete langsung; purge eksplisit untuk data yang lebih dari 30 hari. Upload tak terhubung dibersihkan setelah 24 jam. |

## Penguatan produksi

Gunakan HTTPS dan Secure cookies; environment production tidak boleh memuat demo seed. Sediakan secret management, backup DB+file yang konsisten, monitoring, kuota storage, job worker terdedikasi, expiry file ekspor, scanner malware, anti abuse terdistribusi, dan kebijakan privasi sesuai deployment Anda. SMTP package mendukung STARTTLS server SMTP; gunakan penyedia yang mengharuskan koneksi terlindungi. Belum ada klaim pemindaian malware menyeluruh atau hasil uji beban.
