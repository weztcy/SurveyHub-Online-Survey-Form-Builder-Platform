# Menjalankan, mencadangkan, dan memulihkan

## Konfigurasi

| Env | Default | Makna |
|---|---|---|
| ADDR | 127.0.0.1:8080 | bind API |
| PUBLIC_ORIGIN | http://localhost:5173 | origin frontend yang diizinkan melakukan mutasi |
| DATA_DIR | data | relatif terhadap working directory server |
| DATABASE_URL | kosong | kosong = SQLite; postgres://… = pgx |
| APP_ENV | development | production → Secure cookie, SMTP wajib, demo seed dilarang |
| SMTP_HOST / PORT | kosong / 587 | tanpa host = file outbox hanya di development |
| SMTP_USER / PASSWORD | kosong | SMTP auth opsional untuk relay development |
| SMTP_FROM | hello@surveyhub.local | sender |

Contoh environment PowerShell:

```powershell
$env:PUBLIC_ORIGIN='http://localhost:5173'
$env:DATA_DIR='data'
# Untuk PostgreSQL milik Anda:
$env:DATABASE_URL='postgres://surveyhub:your-password@localhost:5432/surveyhub?sslmode=disable'
go run ./cmd/server -seed
```

`-seed` idempotent: jika demo-owner sudah ada, seed tidak diulang atau mereset data. Jangan gunakan seed pada production.

## Backup SQLite

Jalankan dari backend, gunakan path backup baru yang belum ada:

```powershell
.\bin\surveyhub.exe -backup 'D:\backups\surveyhub-2026-11-16.db'
```

Command memakai `VACUUM INTO` sehingga konsisten termasuk database WAL. Untuk backup lengkap, hentikan server lalu backup DB serta direktori `data/uploads` dan `data/exports` bersama-sama. Folder email development berisi token dan tidak boleh disajikan atau dibagikan.

Restore: hentikan API terlebih dahulu, simpan salinan database/data lama, pulihkan DB ke `data/surveyhub.db`, pulihkan upload yang cocok, lalu mulai API. Jangan menimpa DB saat server aktif; jangan mencampur file WAL dari backup berbeda. Backup dan restore perlu diuji berkala pada environment terpisah.

## Backup PostgreSQL

Dengan utilitas PostgreSQL dan `DATABASE_URL` yang benar:

```powershell
pg_dump --dbname="$env:DATABASE_URL" --format=custom --file=surveyhub.backup
```

Restore ke database kosong/terpisah menggunakan `pg_restore --dbname=... surveyhub.backup`. Snapshot volume upload harus cocok dengan titik backup database. Contoh Compose menyimpan data di volume `postgres_data` dan `upload_data`; jangan jalankan `docker compose down -v` bila data ingin dipertahankan.

## Retensi dan file

- Delete survei/workspace langsung menghentikan akses publik dan internal.
- Respons, versi, metadata file, dan file fisik ditahan 30 hari.
- Command purge memeriksa umur soft delete, menghapus file fisik, kemudian record terkait. Kegagalan file dilaporkan dan dapat diulang.
- Unggahan yang tidak pernah terhubung ke respons dibersihkan setelah 24 jam, saat startup dan tiap jam.
- File ekspor aktif belum memiliki expiry otomatis. Operator perlu kebijakan expiry sesuai kapasitas dan kebutuhan.

```powershell
# Destruktif: hanya menjalankan untuk data terhapus yang sudah melewati retensi.
.\bin\surveyhub.exe -purge
```

Perintah purge tidak dijalankan otomatis oleh project ini. Jadwalkan hanya setelah operator menetapkan kebijakan backup/retensi.

## Email

Development lokal: periksa `data/mail/*.eml`. Reset token berlaku satu jam, sekali pakai; semua sesi user dicabut setelah reset. Undangan berlaku tujuh hari dan hanya diterima email yang sama. Development UI menampilkan acceptance link kepada owner. Production tidak mengembalikan link tersebut.

Compose: Mailpit di http://localhost:8025. Untuk layanan sesungguhnya, atur SMTP dengan TLS, domain pengirim, dan `PUBLIC_ORIGIN` HTTPS. Startup production menolak SMTP kosong. Tidak ada credential SMTP nyata disimpan dalam source.

## Troubleshooting

- 403 origin: buka tepat `PUBLIC_ORIGIN`. `localhost` dan `127.0.0.1` adalah origin berbeda.
- Login sukses lalu kembali login pada production HTTP: cookie Secure memerlukan HTTPS.
- 409 revision: ada perubahan lain; muat ulang sebelum menimpa draft/settings.
- 409 saat submit: periksa availability dan version; server tidak menampilkan sukses jika commit gagal.
- File tidak tersedia: pastikan volume upload dipulihkan bersama database dan akses read masih aktif.
- Reset email tidak terlihat: periksa outbox lokal/SMTP/Mailpit, bukan inbox email nyata bila SMTP belum diatur.
- Nama folder mengandung `&`: selalu gunakan `-LiteralPath`, quote path, dan script npm yang tersedia.
- Binary lama setelah edit Go: stop API, `go build -o bin/surveyhub.exe ./cmd/server`, lalu start ulang.

Health API: `/api/v1/health`. Log tidak mencetak password/session token. Tidak ada integrasi monitoring/alert eksternal otomatis.
