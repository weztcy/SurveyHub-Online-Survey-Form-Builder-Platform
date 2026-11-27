# Hasil verifikasi lokal

Tanggal: 16 November 2026. Environment Windows, Node 26, Go 1.27; database SQLite persisten.

## Build dan pemeriksaan source

- `npm run build`: PASS, termasuk vue-tsc TypeScript check dan Vite production bundle.
- `go test ./... -count=1`: PASS, 6 suite integrasi, 4 subtest konfigurasi, dan 1 unit test agregasi harian/mingguan/bulanan.
- `go vet ./...`: PASS.
- `npm audit --omit=dev --json`: 0 kerentanan dependency produksi yang dilaporkan registry saat pemeriksaan. Ini bukan audit keamanan menyeluruh.
- Source frontend diformat Prettier, backend gofmt.

## Suite integrasi API

| Suite | Skenario yang dibuktikan |
|---|---|
| EndToEndVersionsExportsAndValidation | Draft tidak publik; publish; 9 tipe jawaban; file signature; upload/download privat; required/range validation; submit; retry idempoten; tidak ada respons ganda; save tidak mereset angka respons; draft tidak bocor ke publik; snapshot historis; filter; analitik; CSV formula protection; XLSX zip; duplicate tanpa respons; archive/restore/delete |
| ConcurrentResponseLimitAndIdempotency | 12 submit paralel dengan limit 1: tepat 1 sukses dan 11 ditolak 409 |
| RBACIsolationInvitationsAndRevocation | Isolasi workspace, invite development, email acceptance mismatch, terima undangan, analyst dilarang edit/publish/admin, revoke export dan revoke membership langsung menolak API |
| PeriodsPasswordsCSRFAndOptimisticRevision | Start masa depan, revision konflik, origin berbahaya ditolak, forgot email generik, email outbox, reset sekali pakai, seluruh sesi dicabut, login baru/logout |
| PublishConfigurationAndAnswerBoundaries | Survei kosong tidak publish; opsi duplikat, rating/date/file config invalid; close/reopen; end masa lalu menolak submit dan reopen |
| AdministratorDisableAndWorkspaceIsolation | Admin search, workspace lain 403, disable menolak sesi aktif dan login, enable kembali, larangan disable admin |

## Browser end-to-end

- Login melalui tombol Owner berhasil; dashboard menampilkan metrik dari database.
- Buat survei melalui modal, tambah Short Answer, ubah teks, aktifkan wajib diisi, simpan dan publish berhasil.
- Formulir publik menampilkan pertanyaan; kirim jawaban menampilkan konfirmasi sesudah berhasil tersimpan.
- Daftar respons Owner menampilkan response ID, waktu, snapshot version, dan jawaban yang dikirim.
- Tombol XLSX UI menghasilkan file unduhan. Semua 5 bagian XML dapat diparse, berisi satu header dan satu baris respons.
- Survei uji dinamai ulang menjadi **Community Ideas & Feedback**. Jawaban historis mempertahankan snapshot judul lama.
- Stop/start server dan startup script diuji; data tetap tersimpan. Setelah pengujian: 17 survei (16 aktif non-arsip), 1.424 respons, 6 anggota.
- Pemeriksaan responsive desktop 1440x1000 dan mobile 390x844 dilakukan. Dashboard dan builder mobile tidak mengalami overflow horizontal; menu navigasi mobile dan halaman tim berfungsi. Console browser akhir tidak melaporkan error.

Bukti gambar disimpan di `docs/screenshots/`.

## Batas verifikasi

Docker daemon tidak berjalan, sehingga Compose/PostgreSQL belum diuji runtime. SMTP eksternal tidak digunakan; pengiriman reset/undangan diuji melalui outbox development. Belum ada load test volume besar, pengujian penetrasi, atau scanner antivirus. Screenshot dan smoke test tidak menggantikan evaluasi aksesibilitas formal.

