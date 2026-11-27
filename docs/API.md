# Kontrak REST API v1

Base: `/api/v1`. JSON UTF-8. Autentikasi cookie `surveyhub_session` HttpOnly/SameSite=Lax, 7 hari, hash token disimpan di DB. API mutasi dari browser harus mengirim Origin yang sama dengan `PUBLIC_ORIGIN`. Tidak perlu token di localStorage. Error:

```json
{"error":{"message":"Periksa kembali isian Anda.","fields":{"question-id":"Pertanyaan ini wajib diisi."}}}
```

Status: 400 payload, 401 sesi, 403 izin/origin, 404 resource, 409 konflik revision/status/idempotensi, 422 validasi, 429 rate limit, 500 penyimpanan. Token publik hanya mengizinkan membaca definisi published dan mengirim jawaban/upload; bukan data internal.

## Auth & workspace

| Method | Path | Payload / hasil |
|---|---|---|
| POST | `/auth/register` | `{name,email,password}` → user + sesi, workspace baru |
| POST | `/auth/login` | `{email,password}` → user + sesi |
| POST | `/auth/logout` | hapus sesi aktif |
| POST | `/auth/forgot-password` | `{email}` → pesan generik; token 1 jam |
| POST | `/auth/reset-password` | `{token,password}` → ganti hash, hapus seluruh sesi & token reset user |
| GET/PATCH | `/me` | PATCH `{name,current_password,password}` (password kosong = tidak berubah) |
| GET/POST | `/workspaces` | POST `{name,timezone}`; GET list `{workspace,membership}` |
| GET/PATCH/DELETE | `/workspaces/{wid}` | PATCH `{name,timezone}` owner; DELETE owner, soft delete survei |
| GET | `/workspaces/{wid}/dashboard` | survei terotorisasi, counts, total_responses, trend UTC, activity, team_count |

Password 10–72 byte, harus mengandung huruf besar, huruf kecil, dan angka; hash bcrypt. Email unik secara case insensitive. Daftar workspace/resource selalu mengikuti membership aktif.

## Survei & builder

| Method | Path | Payload / hasil |
|---|---|---|
| GET/POST | `/workspaces/{wid}/surveys` | GET `q,status`; POST `{title,description,category,questions}` |
| GET/PATCH/DELETE | `/surveys/{sid}` | detail; PATCH settings; DELETE owner soft delete |
| PUT | `/surveys/{sid}/builder` | `{title,description,questions,revision}` |
| POST | `/surveys/{sid}/duplicate` | draft baru tanpa respons/versi publik/periode |
| POST | `/surveys/{sid}/archive` | owner |
| POST | `/surveys/{sid}/restore` | owner, Archived → Draft |
| POST | `/surveys/{sid}/publish` | izin publish; validasi lalu versi immutable baru |
| POST | `/surveys/{sid}/close` | izin publish; hentikan respons |

Settings PATCH:

```json
{"start_at":"2026-11-20T02:00:00Z","end_at":"2026-12-01T10:00:00Z","response_limit":500,"thank_you":"Terima kasih!","public":true,"revision":2}
```

Waktu kosong = tanpa batas. Limit 0 = tanpa batas. Status tersimpan `draft/published/closed/archived`; availability `draft/accepting/scheduled/expired/limit_reached/private/closed/archived`.

Question:

```json
{"id":"unique-question-id","type":"multiple","title":"Dari mana Anda mengenal kami?","required":true,"config":{"options":["Media sosial","Rekomendasi"],"min":0,"max":0}}
```

Tipe: `short`, `paragraph`, `multiple`, `checkbox`, `dropdown`, `rating`, `scale`, `date`, `file`. Config: `min/max` (karakter, jumlah pilihan, atau nilai), `options`, `min_label/max_label`, `min_date/max_date`, `max_mb`, `allowed`. Rating dimulai 1, max ≤10; scale 0–10; pilihan minimal 2 opsi unik tidak kosong; tanggal ISO; file allowed pdf/png/jpg/txt dan max 1–5 MB. Question ID harus unik dalam survei. Urutan array adalah urutan formulir.

## Responden & data

| Method | Path | Payload / hasil |
|---|---|---|
| GET | `/public/surveys/{token}` | `{definition,version_id,availability,timezone,start_at,end_at}` |
| POST | `/public/surveys/{token}/uploads` | multipart `question_id,file` → `{id,filename,size}` |
| POST | `/public/surveys/{token}/responses` | header `Idempotency-Key` 16–150 karakter; body `{version_id,answers}` → `{response_id,submitted_at,message,replayed}` |
| GET | `/surveys/{sid}/responses` | `from,to,sort=newest|oldest,page,size` → `{items,total,page,size}`; size 1–100 |
| GET | `/responses/{rid}` | respons + snapshot; izin read |
| GET | `/uploads/{fid}` | attachment privat; izin read dan file telah terhubung ke response |
| GET | `/surveys/{sid}/analytics` | `from,to,interval=auto|day|week|month` → total, trend, interval, questions, first_at, last_at, timezone |

Jawaban `answers` adalah map question ID → string/number/string[]/file ID. Checkbox array, rating/skala integer dalam range, date `YYYY-MM-DD`. Pertanyaan opsional boleh tidak disertakan. File upload harus berasal dari survei, versi, dan pertanyaan yang sama serta belum terhubung ke respons lain.

Filter `from/to` berupa `YYYY-MM-DD`, inklusif menurut timezone workspace. Analytics mengembalikan `question`, `answered`, `empty`, `total`, `counts`, `percentages`, `mean`, `median`, `texts` per hash definisi. Percentages menggunakan jumlah yang menjawab pertanyaan versi tersebut, sehingga checkbox bisa >100%.

## Ekspor, tim, admin

| Method | Path | Payload / hasil |
|---|---|---|
| POST | `/surveys/{sid}/exports` | `{format:"csv"|"xlsx",from,to}` → 202 job |
| GET | `/exports/{eid}` | status `pending/ready/failed`; hanya pembuat yang masih berizin |
| GET | `/exports/{eid}/download` | attachment setelah ready; izin diverifikasi kembali |
| GET/POST | `/workspaces/{wid}/members` | list anggota/invitations; POST owner `{email,role}` |
| PATCH/DELETE | `/workspaces/{wid}/members/{mid}` | PATCH owner `{role,can_publish,can_read,can_export,survey_ids}`; DELETE revoke |
| DELETE | `/workspaces/{wid}/invitations/{iid}` | batalkan undangan |
| POST | `/invitations/accept` | `{token}`, harus login dengan email yang diundang |
| GET | `/admin` | admin; query `q`; akun, metrik, 100 log terbaru |
| PATCH | `/admin/users/{uid}` | admin; `{status:"active"|"disabled"}`; admin tidak dapat dinonaktifkan dari endpoint ini |

CSV UTF-8 BOM, checkbox digabung `; `, file berupa `file:<id>`. Kolom: Response ID, Submitted At UTC, Survey ID, Survey Title (snapshot), Version ID, satu kolom per hash definisi pertanyaan historis. XLSX adalah OOXML zip valid dengan sel inline string dan header frozen. Nilai yang tampak formula di CSV diawali apostrof. Referensi file tidak berisi kredensial atau URL privat.
