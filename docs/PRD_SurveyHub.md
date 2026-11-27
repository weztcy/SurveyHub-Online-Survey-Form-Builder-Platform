# Product Requirements Document (PRD)

## SurveyHub --- Online Survey & Form Builder Platform

**Versi:** 1.0\
**Tanggal:** 11 November 2026\
**Status:** Draft untuk pengembangan\
**Platform:** Web responsif (desktop, tablet, dan mobile)

------------------------------------------------------------------------

## 1. Ringkasan Produk

SurveyHub adalah platform berbasis web untuk membuat, membagikan,
mengisi, dan menganalisis survei atau formulir secara online tanpa
memerlukan kemampuan pemrograman. Pengguna dapat menyusun pertanyaan
melalui form builder, mengatur publikasi dan akses responden,
mengumpulkan jawaban, memantau hasil melalui dashboard analitik, serta
mengekspor data.

Fokus utama produk adalah alur end-to-end: **membuat survei →
mengonfigurasi → memublikasikan → mengumpulkan respons → menganalisis →
mengekspor**.

## 2. Tujuan Produk

1.  Memungkinkan pengguna membuat survei secara mandiri tanpa menulis
    kode.
2.  Menyediakan tipe pertanyaan yang cukup beragam untuk kebutuhan
    survei umum.
3.  Memudahkan distribusi survei melalui tautan publik dan embed.
4.  Menjamin respons tersimpan dan dapat ditinjau secara terstruktur.
5.  Menyediakan analitik dasar yang membantu pengguna memahami hasil
    survei.
6.  Mendukung kerja kolaboratif dengan pengaturan hak akses.
7.  Menyediakan ekspor data untuk analisis lanjutan.

### 2.1 Indikator Keberhasilan Produk

-   Pengguna dapat membuat dan memublikasikan survei tanpa bantuan
    administrator.
-   Responden dapat mengisi survei tanpa membuat akun.
-   Respons yang berhasil dikirim tercatat dan dapat ditemukan di
    dashboard pemilik survei.
-   Pengguna dapat memfilter respons dan mengunduh data dalam format CSV
    atau XLSX.
-   Perubahan status survei, batas respons, dan periode aktif diterapkan
    secara konsisten.
-   Anggota tim hanya dapat mengakses fitur sesuai peran yang diberikan.

## 3. Target Pengguna dan Peran

  -----------------------------------------------------------------------
  Peran                   Deskripsi               Hak akses utama
  ----------------------- ----------------------- -----------------------
  Visitor                 Pengunjung yang belum   Melihat halaman publik
                          masuk ke akun           dan mengisi survei yang
                                                  terbuka

  Account Owner           Pengguna pemilik        Mengelola workspace,
                          workspace/survei        survei, anggota,
                                                  respons, analitik, dan
                                                  ekspor

  Editor                  Anggota tim yang diberi Membuat dan mengubah
                          akses mengedit          survei sesuai izin

  Analyst / Viewer        Anggota yang hanya      Melihat respons dan
                          membutuhkan akses hasil analitik; tidak
                                                  mengubah struktur
                                                  survei

  Administrator           Pengelola platform      Mengelola akun,
                                                  workspace, dan
                                                  operasional platform
  -----------------------------------------------------------------------

**Catatan akses:** Pemilik survei dapat mengundang anggota dan
menetapkan peran. Hak akses spesifik dapat dibatasi pada tingkat survei
apabila diperlukan.

## 4. Ruang Lingkup

### 4.1 In Scope --- Fitur Versi Awal

-   Registrasi, login, logout, dan pengelolaan profil.
-   Workspace dan dashboard survei.
-   Pembuatan, pengeditan, duplikasi, pengarsipan, dan penghapusan
    survei.
-   Form builder dengan tipe pertanyaan yang ditentukan.
-   Pengaturan wajib/opsional, urutan pertanyaan, dan konfigurasi
    pilihan.
-   Preview survei.
-   Publikasi, penutupan, tautan publik, dan embed.
-   Pengisian survei oleh responden tanpa akun.
-   Penyimpanan dan pengelolaan respons.
-   Dashboard analitik dasar.
-   Filter respons berdasarkan rentang waktu.
-   Ekspor CSV dan Excel.
-   Batas jumlah respons dan periode aktif.
-   Kolaborasi anggota tim berbasis peran.

### 4.2 Out of Scope --- Tidak Termasuk Versi Awal

-   Pembayaran, paket berlangganan, dan billing otomatis.
-   Logic branching kompleks dan conditional piping.
-   Skor otomatis untuk ujian atau asesmen.
-   Integrasi pemasaran/CRM pihak ketiga.
-   Analisis AI atas jawaban teks.
-   Aplikasi native Android/iOS.
-   Mode survei offline.
-   Kustomisasi tema tingkat lanjut dan domain khusus.
-   Tanda tangan elektronik dan workflow persetujuan formal.

Fitur di luar ruang lingkup dapat dipertimbangkan pada versi berikutnya
berdasarkan kebutuhan pengguna.

## 5. Struktur Navigasi dan Modul

1.  **Authentication**
    -   Register, login, logout, lupa kata sandi, reset kata sandi.
2.  **Workspace Dashboard**
    -   Ringkasan survei, status, jumlah respons, dan aktivitas terbaru.
3.  **Survey Management**
    -   Daftar survei, pencarian, filter status, duplikasi, arsip, dan
        hapus.
4.  **Survey Builder**
    -   Editor judul/deskripsi, daftar pertanyaan, pengaturan
        pertanyaan, dan pengurutan.
5.  **Survey Settings**
    -   Pengaturan publikasi, periode aktif, batas respons, dan akses
        responden.
6.  **Distribution**
    -   Tautan publik, salin tautan, kode embed, dan status publikasi.
7.  **Respondent Form**
    -   Tampilan survei publik dan proses pengiriman jawaban.
8.  **Responses**
    -   Daftar respons, detail jawaban, filter, dan ekspor.
9.  **Analytics**
    -   Ringkasan statistik, grafik, distribusi jawaban, dan tabel.
10. **Team & Access**
    -   Undangan anggota, perubahan peran, pencabutan akses.
11. **Profile & Account**
    -   Informasi profil, kredensial, dan preferensi akun.
12. **Platform Administration**
    -   Pengelolaan akun dan pemantauan operasional platform.

## 6. Persyaratan Fungsional

### 6.1 Authentication dan Account

  -----------------------------------------------------------------------
  ID                      Kebutuhan fungsional    Kriteria penerimaan
  ----------------------- ----------------------- -----------------------
  AUTH-01                 Pengguna dapat          Sistem memvalidasi
                          mendaftar menggunakan   format email dan
                          nama, email, dan kata   kekuatan kata sandi
                          sandi.                  serta menolak email
                                                  yang telah digunakan.

  AUTH-02                 Pengguna dapat login    Kredensial valid
                          menggunakan email dan   membuat sesi pengguna;
                          kata sandi.             kredensial tidak valid
                                                  menampilkan pesan
                                                  kesalahan yang aman.

  AUTH-03                 Pengguna dapat logout.  Sesi aktif diakhiri dan
                                                  halaman terlindungi
                                                  tidak dapat diakses
                                                  tanpa autentikasi.

  AUTH-04                 Pengguna dapat meminta  Sistem mengirim
                          tautan reset kata       instruksi reset melalui
                          sandi.                  email terdaftar tanpa
                                                  membocorkan apakah
                                                  email terdaftar.

  AUTH-05                 Pengguna dapat          Perubahan tersimpan dan
                          memperbarui nama dan    tampil pada sesi
                          informasi profil.       berikutnya.
  -----------------------------------------------------------------------

### 6.2 Workspace dan Dashboard

  -----------------------------------------------------------------------
  ID                      Kebutuhan fungsional    Kriteria penerimaan
  ----------------------- ----------------------- -----------------------
  DASH-01                 Sistem menampilkan      Dashboard menampilkan
                          ringkasan survei milik  jumlah survei
                          workspace.              berdasarkan status dan
                                                  jumlah respons agregat.

  DASH-02                 Pengguna dapat melihat  Daftar menampilkan
                          survei terbaru dan      judul, status, tanggal
                          aktivitas penting.      perubahan, dan jumlah
                                                  respons.

  DASH-03                 Pengguna dapat mencari  Hasil pencarian hanya
                          survei berdasarkan      menampilkan survei yang
                          judul.                  dapat diakses pengguna.

  DASH-04                 Pengguna dapat          Filter Draft,
                          memfilter daftar survei Published, Closed, dan
                          berdasarkan status.     Archived bekerja sesuai
                                                  status aktual.
  -----------------------------------------------------------------------

### 6.3 Survey Management

  -----------------------------------------------------------------------
  ID                      Kebutuhan fungsional    Kriteria penerimaan
  ----------------------- ----------------------- -----------------------
  SUR-01                  Pengguna dapat membuat  Survei baru tersimpan
                          survei baru.            dengan status Draft dan
                                                  memiliki identitas
                                                  unik.

  SUR-02                  Pengguna dapat mengubah Perubahan tersimpan dan
                          judul dan deskripsi     tampil pada builder
                          survei.                 serta halaman responden
                                                  setelah dipublikasikan.

  SUR-03                  Pengguna dapat mengedit Perubahan tervalidasi
                          survei yang belum       dan tidak mengubah
                          ditutup.                respons lama secara
                                                  diam-diam.

  SUR-04                  Pengguna dapat          Duplikasi menghasilkan
                          menduplikasi survei.    survei baru berstatus
                                                  Draft; respons survei
                                                  sumber tidak ikut
                                                  disalin.

  SUR-05                  Pengguna dapat          Survei tidak tampil
                          mengarsipkan survei.    pada daftar aktif,
                                                  tetapi tetap dapat
                                                  dilihat pemilik sesuai
                                                  hak akses.

  SUR-06                  Pengguna dapat          Sistem meminta
                          menghapus survei.       konfirmasi dan
                                                  menerapkan kebijakan
                                                  penghapusan data yang
                                                  ditetapkan.

  SUR-07                  Sistem menyimpan        Pengguna memperoleh
                          perubahan builder       indikator status
                          secara otomatis atau    penyimpanan; perubahan
                          melalui tindakan        yang belum tersimpan
                          simpan.                 tidak disamarkan
                                                  sebagai tersimpan.
  -----------------------------------------------------------------------

### 6.4 Survey Builder dan Question Types

Pengguna menyusun survei dari komponen pertanyaan. Setiap pertanyaan
memiliki minimal: teks pertanyaan, tipe, status wajib diisi, urutan, dan
konfigurasi khusus sesuai tipe.

  -----------------------------------------------------------------------
  ID                      Tipe pertanyaan         Perilaku dan
                                                  konfigurasi
  ----------------------- ----------------------- -----------------------
  Q-01                    Short Answer            Responden mengisi satu
                                                  baris teks. Mendukung
                                                  batas karakter
                                                  minimum/maksimum
                                                  opsional.

  Q-02                    Paragraph               Responden mengisi teks
                                                  panjang. Mendukung
                                                  batas karakter
                                                  opsional.

  Q-03                    Multiple Choice         Responden memilih satu
                                                  opsi. Pembuat survei
                                                  dapat menambah,
                                                  mengubah, menghapus,
                                                  dan mengurutkan opsi.

  Q-04                    Checkbox                Responden dapat memilih
                                                  satu atau beberapa
                                                  opsi. Dapat diatur
                                                  batas minimum/maksimum
                                                  pilihan.

  Q-05                    Dropdown                Responden memilih satu
                                                  opsi dari daftar.

  Q-06                    Rating                  Responden memberikan
                                                  penilaian dalam skala
                                                  yang ditentukan,
                                                  misalnya 1--5.

  Q-07                    Linear Scale            Responden memilih nilai
                                                  dalam rentang angka
                                                  dengan label batas
                                                  bawah dan atas.

  Q-08                    Date                    Responden memilih
                                                  tanggal. Sistem
                                                  memvalidasi format dan
                                                  rentang tanggal jika
                                                  ditentukan.

  Q-09                    File Upload             Responden mengunggah
                                                  file sesuai tipe dan
                                                  batas ukuran yang
                                                  diizinkan sistem.
  -----------------------------------------------------------------------

Persyaratan builder:

  -----------------------------------------------------------------------
  ID                      Kebutuhan fungsional    Kriteria penerimaan
  ----------------------- ----------------------- -----------------------
  BUILD-01                Pengguna dapat          Pertanyaan baru tampil
                          menambahkan pertanyaan  di builder dengan tipe
                          dari daftar tipe yang   yang dipilih.
                          tersedia.               

  BUILD-02                Pengguna dapat mengubah Teks yang disimpan
                          teks pertanyaan.        tampil pada preview dan
                                                  formulir publik.

  BUILD-03                Pengguna dapat menandai Responden tidak dapat
                          pertanyaan wajib atau   mengirim formulir jika
                          opsional.               pertanyaan wajib belum
                                                  dijawab.

  BUILD-04                Pengguna dapat          Pertanyaan hilang dari
                          menghapus pertanyaan.   versi survei yang aktif
                                                  setelah perubahan
                                                  disimpan.

  BUILD-05                Pengguna dapat mengubah Urutan baru tersimpan
                          urutan pertanyaan       dan konsisten pada
                          melalui drag-and-drop.  preview serta formulir
                                                  publik.

  BUILD-06                Pengguna dapat mengatur Opsi dapat ditambah,
                          opsi jawaban untuk tipe diedit, dihapus, dan
                          pilihan.                diurutkan.

  BUILD-07                Pengguna dapat mengatur Konfigurasi tervalidasi
                          konfigurasi spesifik    dan ditampilkan sesuai
                          tipe pertanyaan.        tipe pertanyaan.

  BUILD-08                Pengguna dapat melihat  Preview menampilkan
                          preview survei.         tampilan responden
                                                  tanpa membuat respons
                                                  baru.

  BUILD-09                Sistem memvalidasi      Sistem memberi tahu
                          survei sebelum          jika judul kosong,
                          publikasi.              tidak ada pertanyaan,
                                                  atau konfigurasi
                                                  pertanyaan tidak valid.
  -----------------------------------------------------------------------

**Aturan konfigurasi tambahan:** - Pertanyaan pilihan harus memiliki
minimal dua opsi yang tidak kosong. - Rating dan linear scale harus
memiliki nilai batas yang valid. - Batas minimum pilihan tidak boleh
melebihi batas maksimum. - File upload harus memiliki batas ukuran dan
daftar tipe file yang diizinkan. - Perubahan struktur survei setelah
respons masuk harus ditangani dengan versioning atau snapshot definisi
pertanyaan agar respons historis tetap dapat ditafsirkan sesuai struktur
saat dijawab.

### 6.5 Survey Settings dan Publishing

  -----------------------------------------------------------------------
  ID                      Kebutuhan fungsional    Kriteria penerimaan
  ----------------------- ----------------------- -----------------------
  SET-01                  Pengguna dapat          Sebelum waktu mulai,
                          menentukan tanggal dan  halaman publik
                          waktu mulai survei.     menampilkan status
                                                  belum aktif.

  SET-02                  Pengguna dapat          Setelah waktu berakhir,
                          menentukan tanggal dan  respons baru ditolak
                          waktu berakhir.         dan halaman menampilkan
                                                  status survei ditutup.

  SET-03                  Pengguna dapat          Sistem menolak respons
                          menetapkan batas        baru setelah jumlah
                          maksimum respons.       respons valid mencapai
                                                  batas.

  SET-04                  Pengguna dapat          Survei hanya dapat
                          memublikasikan survei.  dipublikasikan jika
                                                  lolos validasi.

  SET-05                  Pengguna dapat menutup  Responden tidak dapat
                          survei secara manual.   mengirim respons baru
                                                  setelah survei ditutup.

  SET-06                  Pengguna dapat membuka  Status publikasi
                          kembali survei jika     diperbarui dan tautan
                          ketentuan periode dan   publik kembali dapat
                          batas respons           menerima respons.
                          mengizinkan.            

  SET-07                  Sistem menyediakan      Tautan dapat dibuka
                          tautan publik unik.     tanpa login selama
                                                  survei aktif dan akses
                                                  publik diizinkan.

  SET-08                  Pengguna dapat menyalin Tautan yang disalin
                          tautan publik.          mengarah ke survei yang
                                                  benar.

  SET-09                  Pengguna dapat          Kode embed dapat
                          memperoleh kode embed.  digunakan untuk
                                                  menampilkan survei pada
                                                  website eksternal.

  SET-10                  Pengguna dapat mengatur Responden melihat pesan
                          pesan setelah           konfirmasi yang telah
                          pengiriman.             ditentukan setelah
                                                  respons berhasil
                                                  disimpan.
  -----------------------------------------------------------------------

**Status survei:** - **Draft:** belum tersedia bagi responden. -
**Published:** tersedia untuk menerima respons jika periode dan batas
belum terpenuhi. - **Closed:** tidak menerima respons baru. -
**Archived:** disimpan sebagai arsip dan tidak ditampilkan sebagai
survei aktif.

Status Published dapat tetap tercatat sebagai status publikasi,
sementara sistem menentukan ketersediaan penerimaan respons berdasarkan
periode dan batas respons. UI harus menampilkan kondisi operasionalnya
dengan jelas.

### 6.6 Public Respondent Experience

  -----------------------------------------------------------------------
  ID                      Kebutuhan fungsional    Kriteria penerimaan
  ----------------------- ----------------------- -----------------------
  RESP-01                 Responden dapat membuka Halaman dapat diakses
                          survei melalui tautan   tanpa proses login.
                          publik tanpa akun.      

  RESP-02                 Formulir menampilkan    Setiap tipe pertanyaan
                          pertanyaan sesuai       menggunakan kontrol
                          urutan dan tipe.        input yang sesuai.

  RESP-03                 Responden dapat mengisi Sistem menerima jawaban
                          jawaban.                yang sesuai format dan
                                                  aturan pertanyaan.

  RESP-04                 Responden dapat         Sistem memvalidasi
                          mengirim formulir.      seluruh jawaban sebelum
                                                  menyimpan respons.

  RESP-05                 Sistem menampilkan      Responden dapat
                          kesalahan validasi pada memperbaiki jawaban
                          pertanyaan terkait.     tanpa kehilangan
                                                  seluruh input yang
                                                  telah diisi.

  RESP-06                 Sistem menampilkan      Konfirmasi hanya
                          halaman konfirmasi      ditampilkan setelah
                          setelah pengiriman      respons berhasil
                          berhasil.               tersimpan.

  RESP-07                 Responden dapat         File divalidasi
                          mengunggah file pada    berdasarkan ukuran,
                          pertanyaan File Upload. ekstensi, dan MIME type
                                                  serta disimpan secara
                                                  aman.

  RESP-08                 Formulir dapat          Input, tombol, dan
                          digunakan pada          navigasi dapat
                          perangkat mobile dan    digunakan pada layar
                          desktop.                kecil maupun besar.
  -----------------------------------------------------------------------

**Aturan pengiriman respons:** 1. Setiap pengiriman yang berhasil
menghasilkan `response_id` unik dan waktu pengiriman. 2. Sistem harus
mencegah satu kali klik atau retry jaringan menghasilkan duplikasi
respons yang tidak disengaja. Gunakan idempotency key atau mekanisme
setara. 3. Jika penyimpanan gagal, responden memperoleh pesan kegagalan
dan instruksi untuk mencoba kembali; sistem tidak boleh menampilkan
konfirmasi sukses. 4. Respons hanya dihitung terhadap batas maksimum
setelah berhasil disimpan. 5. Kebijakan satu respons per orang/perangkat
tidak termasuk default versi awal, karena responden tidak diwajibkan
memiliki akun. Pencegahan duplikasi berbasis identitas dapat ditambahkan
kemudian.

### 6.7 Response Management

  -----------------------------------------------------------------------
  ID                      Kebutuhan fungsional    Kriteria penerimaan
  ----------------------- ----------------------- -----------------------
  DATA-01                 Pemilik dan anggota     Daftar menampilkan ID,
                          berizin dapat melihat   waktu pengiriman, dan
                          daftar respons.         ringkasan jawaban yang
                                                  relevan.

  DATA-02                 Pengguna dapat membuka  Semua jawaban
                          detail satu respons.    ditampilkan berdasarkan
                                                  snapshot pertanyaan
                                                  saat respons dikirim.

  DATA-03                 Pengguna dapat          Hanya respons pada
                          memfilter respons       rentang waktu yang
                          berdasarkan rentang     dipilih yang
                          waktu.                  ditampilkan.

  DATA-04                 Pengguna dapat          Urutan terbaru/terlama
                          mengurutkan daftar      diterapkan dengan
                          respons berdasarkan     benar.
                          waktu pengiriman.       

  DATA-05                 Pengguna dapat          File dapat dibuka
                          mengekspor respons ke   sebagai data tabular
                          CSV.                    dan memuat kolom
                                                  pertanyaan serta
                                                  metadata respons.

  DATA-06                 Pengguna dapat          File XLSX valid dan
                          mengekspor respons ke   berisi data sesuai
                          Excel (XLSX).           filter yang diterapkan.

  DATA-07                 Ekspor menghormati hak  Pengguna tidak dapat
                          akses dan filter.       mengekspor survei yang
                                                  tidak dapat diakses;
                                                  isi ekspor sesuai
                                                  filter aktif.
  -----------------------------------------------------------------------

**Struktur data ekspor minimum:** - Response ID - Submitted At - Survey
ID / Survey Title - Satu kolom untuk setiap pertanyaan - Nilai jawaban -
Referensi file untuk jawaban unggahan (bukan kredensial atau URL
penyimpanan privat)

Untuk pertanyaan checkbox, nilai dapat diekspor sebagai gabungan pilihan
dalam satu sel atau format terpisah yang terdokumentasi. Format harus
konsisten untuk satu survei.

### 6.8 Analytics Dashboard

  -----------------------------------------------------------------------
  ID                      Kebutuhan fungsional    Kriteria penerimaan
  ----------------------- ----------------------- -----------------------
  ANA-01                  Dashboard menampilkan   Angka sesuai jumlah
                          jumlah respons          respons valid yang
                          keseluruhan.            tersimpan.

  ANA-02                  Dashboard menampilkan   Grafik mengelompokkan
                          tren respons            respons berdasarkan
                          berdasarkan waktu.      interval tanggal yang
                                                  sesuai.

  ANA-03                  Dashboard menampilkan   Multiple Choice,
                          distribusi jawaban      Checkbox, dan Dropdown
                          pilihan.                ditampilkan sebagai
                                                  jumlah/frekuensi tiap
                                                  opsi.

  ANA-04                  Dashboard menampilkan   Sistem menampilkan
                          ringkasan rating dan    distribusi nilai dan
                          linear scale.           statistik ringkas yang
                                                  relevan.

  ANA-05                  Dashboard menampilkan   Jawaban Short Answer
                          jawaban teks.           dan Paragraph dapat
                                                  ditinjau dalam daftar
                                                  respons.

  ANA-06                  Pengguna dapat          Semua kartu, grafik,
                          memfilter analitik      dan tabel menggunakan
                          berdasarkan waktu.      rentang waktu yang
                                                  sama.

  ANA-07                  Dashboard menampilkan   Sistem menampilkan
                          kondisi tanpa data.     empty state yang
                                                  informatif ketika belum
                                                  ada respons.
  -----------------------------------------------------------------------

**Metrik analitik minimum:** - Total respons. - Respons per
hari/minggu/bulan sesuai rentang waktu. - Jumlah dan persentase pilihan
untuk pertanyaan kategorikal. - Rata-rata, median, dan distribusi nilai
untuk pertanyaan rating/skala jika perhitungan tersebut relevan. -
Jumlah jawaban kosong untuk pertanyaan opsional. - Waktu respons pertama
dan terakhir dalam rentang filter.

Persentase distribusi harus menyebutkan basis perhitungannya, misalnya
jumlah responden yang menjawab pertanyaan tersebut, bukan selalu total
seluruh respons.

### 6.9 Team Collaboration dan Access Control

  -----------------------------------------------------------------------
  ID                      Kebutuhan fungsional    Kriteria penerimaan
  ----------------------- ----------------------- -----------------------
  TEAM-01                 Owner dapat mengundang  Undangan dibuat dan
                          anggota melalui email.  memiliki status Pending
                                                  sampai diterima atau
                                                  kedaluwarsa.

  TEAM-02                 Owner dapat menetapkan  Hak akses mengikuti
                          peran anggota.          peran yang dipilih.

  TEAM-03                 Owner dapat mengubah    Perubahan hak akses
                          peran anggota.          berlaku setelah
                                                  disimpan.

  TEAM-04                 Owner dapat mencabut    Anggota tidak lagi
                          akses anggota.          dapat membuka resource
                                                  workspace setelah
                                                  pencabutan berlaku.

  TEAM-05                 Sistem membatasi akses  Permintaan tanpa izin
                          ke survei dan respons   ditolak pada sisi
                          berdasarkan izin.       backend, bukan hanya
                                                  disembunyikan di UI.

  TEAM-06                 Sistem mencatat         Aktivitas seperti
                          aktivitas penting       undangan, perubahan
                          kolaborasi.             peran, dan penghapusan
                                                  akses dapat ditelusuri.
  -----------------------------------------------------------------------

**Matriks izin default:**

  Aksi                             Owner     Editor      Analyst / Viewer
  ------------------------------- ------- ------------- ------------------
  Melihat dashboard                 Ya         Ya               Ya
  Membuat survei                    Ya         Ya             Tidak
  Mengubah survei                   Ya        Ya\*            Tidak
  Memublikasikan/menutup survei     Ya     Sesuai izin        Tidak
  Melihat respons                   Ya     Sesuai izin          Ya
  Mengekspor respons                Ya     Sesuai izin     Sesuai izin
  Mengundang/menghapus anggota      Ya        Tidak           Tidak
  Menghapus workspace               Ya        Tidak           Tidak

\*Editor hanya dapat mengubah survei yang diberikan kepadanya jika
pembatasan akses per survei diterapkan.

### 6.10 Platform Administration

  -----------------------------------------------------------------------
  ID                      Kebutuhan fungsional    Kriteria penerimaan
  ----------------------- ----------------------- -----------------------
  ADMIN-01                Administrator dapat     Informasi yang
                          mencari dan melihat     ditampilkan terbatas
                          akun pengguna.          pada kebutuhan
                                                  operasional.

  ADMIN-02                Administrator dapat     Akun tidak dapat login
                          menonaktifkan akun yang atau menggunakan fitur
                          melanggar kebijakan.    terlindungi setelah
                                                  dinonaktifkan.

  ADMIN-03                Administrator dapat     Sistem menampilkan
                          melihat ringkasan       metrik agregat seperti
                          penggunaan platform.    jumlah pengguna,
                                                  survei, dan respons.

  ADMIN-04                Administrator dapat     Aktivitas administratif
                          meninjau log            tercatat dan dapat
                          operasional penting.    ditelusuri.
  -----------------------------------------------------------------------

## 7. Alur Pengguna Utama

### 7.1 Membuat dan Memublikasikan Survei

1.  Pengguna mendaftar atau login.
2.  Pengguna masuk ke workspace.
3.  Pengguna memilih **Create Survey**.
4.  Pengguna mengisi judul dan deskripsi.
5.  Pengguna menambahkan pertanyaan dan menentukan tipe.
6.  Pengguna mengatur opsi, validasi, dan status wajib/opsional.
7.  Pengguna menyusun urutan pertanyaan.
8.  Pengguna memeriksa preview.
9.  Pengguna mengatur periode aktif dan batas respons.
10. Pengguna memublikasikan survei.
11. Sistem membuat tautan publik dan menyediakan kode embed.
12. Pengguna membagikan survei kepada responden.

### 7.2 Mengisi Survei

1.  Responden membuka tautan publik.
2.  Sistem memeriksa status, periode, dan batas respons.
3.  Jika survei tersedia, sistem menampilkan formulir.
4.  Responden mengisi pertanyaan dan mengunggah file jika diminta.
5.  Responden menekan tombol kirim.
6.  Sistem memvalidasi jawaban.
7.  Sistem menyimpan respons dan metadata.
8.  Sistem menampilkan halaman konfirmasi.

### 7.3 Menganalisis dan Mengekspor Respons

1.  Pemilik atau anggota berizin membuka survei.
2.  Pengguna membuka tab Responses atau Analytics.
3.  Pengguna menentukan rentang waktu.
4.  Sistem memperbarui tabel, statistik, dan grafik berdasarkan filter.
5.  Pengguna dapat membuka detail respons.
6.  Pengguna memilih ekspor CSV atau XLSX.
7.  Sistem menghasilkan file berdasarkan survei dan filter yang sedang
    dipilih.

### 7.4 Kolaborasi Tim

1.  Owner membuka pengaturan Team.
2.  Owner memasukkan email anggota.
3.  Owner memilih peran dan mengirim undangan.
4.  Anggota menerima undangan dan masuk/menyelesaikan registrasi.
5.  Sistem menghubungkan anggota ke workspace.
6.  Anggota mengakses fitur sesuai izin.
7.  Owner dapat mengubah peran atau mencabut akses.

## 8. Aturan Bisnis

1.  Survei harus memiliki judul dan minimal satu pertanyaan valid
    sebelum dipublikasikan.
2.  Pertanyaan wajib harus dijawab sebelum respons dapat dikirim.
3.  Pertanyaan pilihan harus memiliki opsi yang valid.
4.  Respons hanya diterima ketika survei berada dalam kondisi dapat
    menerima respons.
5.  Batas respons dihitung berdasarkan respons valid yang berhasil
    tersimpan.
6.  Periode aktif menggunakan zona waktu yang ditetapkan pada workspace
    atau konfigurasi survei; zona waktu harus ditampilkan secara jelas.
7.  Respons yang sudah dikirim tidak berubah ketika pembuat mengedit
    pertanyaan. Sistem harus menyimpan snapshot/version pertanyaan yang
    digunakan pada saat pengisian.
8.  Penghapusan survei tidak boleh meninggalkan file unggahan tanpa
    kebijakan retensi. Penghapusan dapat menggunakan soft delete
    terlebih dahulu.
9.  Ekspor data harus mengikuti izin pengguna dan filter yang aktif.
10. File unggahan tidak boleh dapat diakses publik hanya dengan menebak
    URL.
11. Tautan publik hanya memberikan akses untuk mengisi survei, bukan
    untuk melihat respons atau pengaturan internal.
12. Setiap workspace dan resource harus memiliki pemeriksaan
    kepemilikan/otorisasi di backend.

## 9. Model Data Konseptual

Entitas utama yang disarankan:

  -----------------------------------------------------------------------
  Entitas                 Atribut penting         Relasi
  ----------------------- ----------------------- -----------------------
  User                    id, name, email,        Anggota satu atau lebih
                          password_hash, status,  workspace
                          created_at              

  Workspace               id, name, owner_id,     Memiliki anggota dan
                          timezone, created_at    survei

  WorkspaceMember         id, workspace_id,       Menghubungkan User dan
                          user_id, role, status   Workspace

  Survey                  id, workspace_id,       Memiliki versi,
                          title, description,     pertanyaan, dan respons
                          status, public_token,   
                          start_at, end_at,       
                          response_limit          

  SurveyVersion           id, survey_id,          Menyimpan struktur
                          version_number,         survei pada versi
                          schema_snapshot,        tertentu
                          published_at            

  Question                id, survey_version_id,  Memiliki opsi jika tipe
                          type, title, required,  pertanyaan
                          position, config        memerlukannya

  QuestionOption          id, question_id, label, Terhubung ke Question
                          value, position         

  Response                id, survey_id,          Memiliki jawaban
                          survey_version_id,      
                          submitted_at, status,   
                          idempotency_key         

  Answer                  id, response_id,        Terhubung ke Response
                          question_id,            dan Question
                          answer_value            

  UploadedFile            id, response_id,        Terhubung ke jawaban
                          question_id,            unggahan
                          storage_key, filename,  
                          mime_type, size         

  Invitation              id, workspace_id,       Mengundang anggota
                          email, role,            workspace
                          token_hash, expires_at, 
                          status                  

  ActivityLog             id, workspace_id,       Mencatat aktivitas
                          actor_id, action,       penting
                          target_type, target_id, 
                          created_at              
  -----------------------------------------------------------------------

**Catatan desain data:** - Gunakan UUID atau identifier unik yang tidak
mudah ditebak untuk resource publik. - `Question.config` dapat menyimpan
konfigurasi spesifik tipe pertanyaan dalam JSONB, sedangkan relasi opsi
pilihan dapat disimpan pada tabel tersendiri. - `Answer.answer_value`
dapat menggunakan JSONB untuk mendukung teks, angka, tanggal, pilihan
tunggal, pilihan jamak, dan referensi file. -
`SurveyVersion.schema_snapshot` menjaga interpretasi respons historis
ketika survei berubah. - Indeks perlu disiapkan untuk `workspace_id`,
`survey_id`, `submitted_at`, dan kolom pencarian yang sering digunakan.

## 10. Persyaratan Nonfungsional

### 10.1 Performance

-   Halaman dashboard dan builder harus memiliki waktu muat yang wajar
    pada koneksi internet umum.
-   Daftar respons menggunakan pagination atau infinite loading yang
    terkontrol.
-   Ekspor berukuran besar diproses secara asynchronous jika beban
    pemrosesan tidak sesuai untuk request sinkron.
-   Grafik analitik menggunakan agregasi yang efisien dan dapat
    memanfaatkan cache.

### 10.2 Security dan Privacy

-   Kata sandi disimpan menggunakan algoritma hashing yang sesuai, bukan
    plaintext.
-   Seluruh komunikasi menggunakan HTTPS pada deployment produksi.
-   Backend menerapkan autentikasi dan otorisasi untuk setiap resource.
-   Validasi input dilakukan di frontend dan backend.
-   Proteksi terhadap SQL injection, XSS, CSRF, dan penyalahgunaan
    endpoint diterapkan sesuai pola aplikasi.
-   Upload file memeriksa ukuran, MIME type, ekstensi, dan potensi
    konten berbahaya.
-   File privat disimpan di storage privat dan diakses melalui mekanisme
    otorisasi atau signed URL berumur pendek.
-   Data respons hanya dapat diakses oleh pemilik dan anggota yang
    memiliki izin.
-   Terapkan rate limiting pada login, endpoint publik, dan pengiriman
    respons.
-   Sediakan kebijakan retensi, penghapusan, dan ekspor data yang
    transparan.

### 10.3 Reliability dan Data Integrity

-   Respons harus disimpan dalam transaksi database yang konsisten.
-   Pengiriman ulang akibat gangguan jaringan tidak boleh membuat
    duplikasi yang tidak disengaja.
-   Backup database dan prosedur pemulihan perlu disiapkan.
-   Kegagalan proses ekspor atau upload harus dapat ditangani dan
    dilaporkan dengan jelas.

### 10.4 Usability dan Accessibility

-   Antarmuka responsif dan dapat digunakan dengan keyboard.
-   Label pertanyaan dan kontrol input harus jelas.
-   Pesan validasi harus menjelaskan kesalahan dan cara memperbaikinya.
-   Status penyimpanan, publikasi, dan penutupan survei harus terlihat.
-   Formulir publik harus ringan dan mudah digunakan pada perangkat
    mobile.

## 11. Rekomendasi Arsitektur Teknologi

  -----------------------------------------------------------------------
  Lapisan                 Teknologi               Tanggung jawab
  ----------------------- ----------------------- -----------------------
  Frontend                Vue.js, Nuxt.js,        Antarmuka dashboard,
                          TypeScript              builder, formulir
                                                  publik, dan analitik

  Backend                 Go                      REST API, autentikasi,
                                                  validasi, logika
                                                  survei, respons,
                                                  analitik, ekspor

  Database                PostgreSQL              Data pengguna,
                                                  workspace, survei,
                                                  pertanyaan, respons,
                                                  dan aktivitas

  Backend Services        Supabase                Dapat dimanfaatkan
                                                  untuk layanan pendukung
                                                  seperti Auth atau
                                                  Storage jika dipilih
                                                  sebagai bagian
                                                  arsitektur

  Infrastructure          Docker, Docker Compose  Menjalankan frontend,
                                                  backend, database, dan
                                                  layanan pendukung pada
                                                  lingkungan
                                                  development/staging
  -----------------------------------------------------------------------

**Keputusan arsitektur yang perlu ditetapkan sebelum implementasi:** 1.
Tentukan apakah autentikasi dikelola sepenuhnya oleh Go atau menggunakan
Supabase Auth. Hindari dua sistem autentikasi yang berjalan tanpa
pembagian tanggung jawab yang jelas. 2. Tentukan apakah file unggahan
disimpan di Supabase Storage atau object storage lain. PostgreSQL
menyimpan metadata dan referensi, bukan isi file berukuran besar. 3.
Tetapkan kontrak API antara Nuxt dan Go, termasuk format error,
pagination, autentikasi, dan versioning. 4. Gunakan migration tool untuk
perubahan skema PostgreSQL. 5. Pisahkan konfigurasi environment
development, staging, dan production.

## 12. Rancangan Kelompok API

Endpoint berikut merupakan rancangan awal berbasis REST; detail payload
dan autentikasi ditetapkan pada technical design.

  -------------------------------------------------------------------------------------------------------
  Method                  Endpoint                                                Fungsi
  ----------------------- ------------------------------------------------------- -----------------------
  POST                    `/api/v1/auth/register`                                 Registrasi

  POST                    `/api/v1/auth/login`                                    Login

  POST                    `/api/v1/auth/logout`                                   Logout

  POST                    `/api/v1/auth/forgot-password`                          Meminta reset kata
                                                                                  sandi

  GET/PATCH               `/api/v1/me`                                            Melihat dan memperbarui
                                                                                  profil

  GET/POST                `/api/v1/workspaces`                                    Daftar dan membuat
                                                                                  workspace

  GET/PATCH               `/api/v1/workspaces/{workspaceId}`                      Detail dan perubahan
                                                                                  workspace

  GET/POST                `/api/v1/workspaces/{workspaceId}/surveys`              Daftar dan membuat
                                                                                  survei

  GET/PATCH/DELETE        `/api/v1/surveys/{surveyId}`                            Detail, ubah, dan hapus
                                                                                  survei

  POST                    `/api/v1/surveys/{surveyId}/duplicate`                  Duplikasi survei

  PUT                     `/api/v1/surveys/{surveyId}/builder`                    Menyimpan struktur
                                                                                  builder

  POST                    `/api/v1/surveys/{surveyId}/publish`                    Publikasi survei

  POST                    `/api/v1/surveys/{surveyId}/close`                      Menutup survei

  GET                     `/api/v1/public/surveys/{token}`                        Mengambil struktur
                                                                                  survei publik

  POST                    `/api/v1/public/surveys/{token}/responses`              Mengirim respons publik

  GET                     `/api/v1/surveys/{surveyId}/responses`                  Daftar respons dan
                                                                                  filter

  GET                     `/api/v1/responses/{responseId}`                        Detail respons

  GET                     `/api/v1/surveys/{surveyId}/analytics`                  Data analitik

  POST                    `/api/v1/surveys/{surveyId}/exports`                    Membuat pekerjaan
                                                                                  ekspor

  GET                     `/api/v1/exports/{exportId}`                            Status dan hasil ekspor

  GET/POST                `/api/v1/workspaces/{workspaceId}/members`              Daftar dan undang
                                                                                  anggota

  PATCH/DELETE            `/api/v1/workspaces/{workspaceId}/members/{memberId}`   Ubah peran atau cabut
                                                                                  akses
  -------------------------------------------------------------------------------------------------------

## 13. Prioritas Pengembangan

### P0 --- Fondasi Produk

-   Authentication dan account.
-   Workspace dan dashboard dasar.
-   CRUD survei.
-   Survey builder dan seluruh tipe pertanyaan versi awal.
-   Preview dan validasi survei.
-   Publikasi, tautan publik, dan pengisian respons.
-   Penyimpanan respons dengan integritas data.
-   Pengaturan periode aktif dan batas respons.

### P1 --- Analisis dan Kolaborasi

-   Daftar dan detail respons.
-   Filter waktu.
-   Dashboard analitik dasar.
-   Ekspor CSV dan XLSX.
-   Undangan anggota dan role-based access control.
-   Embed survei.

### P2 --- Penguatan Produk

-   Activity log yang lebih lengkap.
-   Optimasi analitik untuk volume data besar.
-   Ekspor asynchronous dan notifikasi status.
-   Pengaturan akses survei yang lebih granular.
-   Fitur lanjutan seperti branching, tema, dan integrasi eksternal.

## 14. Kriteria Penyelesaian MVP

MVP dapat dinyatakan siap diuji apabila:

-   [ ] Pengguna dapat mendaftar, login, dan mengelola profil.
-   [ ] Pengguna dapat membuat, mengubah, menduplikasi, mengarsipkan,
    dan menghapus survei.
-   [ ] Builder mendukung sembilan tipe pertanyaan yang ditentukan.
-   [ ] Pertanyaan dapat diatur wajib/opsional dan disusun ulang.
-   [ ] Preview sesuai dengan formulir publik.
-   [ ] Survei dapat dipublikasikan melalui tautan unik.
-   [ ] Periode aktif dan batas respons berfungsi.
-   [ ] Responden dapat mengirim jawaban tanpa akun.
-   [ ] Validasi dan penyimpanan respons berjalan konsisten.
-   [ ] File upload menerapkan pembatasan dan penyimpanan aman.
-   [ ] Pemilik dapat melihat daftar serta detail respons.
-   [ ] Analitik dasar menampilkan metrik dan distribusi jawaban yang
    benar.
-   [ ] Filter waktu diterapkan konsisten pada respons dan analitik.
-   [ ] Ekspor CSV dan XLSX menghasilkan data yang dapat digunakan.
-   [ ] Kolaborasi tim menerapkan izin di backend.
-   [ ] Pengujian responsif, keamanan dasar, dan alur end-to-end telah
    dilakukan.

## 15. Risiko dan Hal yang Perlu Diputuskan

  -----------------------------------------------------------------------
  Risiko / keputusan      Dampak                  Rekomendasi
  ----------------------- ----------------------- -----------------------
  Perubahan pertanyaan    Data lama dapat salah   Gunakan
  setelah respons         ditafsirkan             versioning/snapshot
  terkumpul                                       survei

  Respon ganda akibat     Jumlah respons tidak    Terapkan idempotency
  retry jaringan          akurat                  key

  Lonjakan pengiriman     Beban backend dan       Rate limiting,
  pada survei publik      database meningkat      observability, dan
                                                  optimasi query

  File berbahaya atau     Risiko keamanan dan     Validasi upload dan
  terlalu besar           biaya storage           batas ukuran

  Konflik Go dengan       Kompleksitas            Tetapkan tanggung jawab
  layanan Supabase        autentikasi dan data    tiap layanan sejak awal

  Ekspor dataset besar    Request timeout dan     Gunakan background job
                          konsumsi memori         dan unduhan sementara

  Hak akses kolaborator   Kebocoran data survei   Terapkan RBAC dan
  terlalu luas                                    pemeriksaan otorisasi
                                                  backend
  -----------------------------------------------------------------------

**Keputusan produk yang masih terbuka:** 1. Apakah satu akun dapat
memiliki beberapa workspace pada MVP? 2. Apakah Editor dapat
memublikasikan survei atau hanya Owner? 3. Apakah responden boleh
mengedit respons setelah dikirim? 4. Apakah survei dapat membatasi satu
respons per browser/perangkat? 5. Apakah responden harus mengisi CAPTCHA
atau verifikasi tambahan pada survei publik? 6. Berapa batas ukuran file
dan jenis file yang diizinkan? 7. Apakah respons dapat dihapus satu per
satu oleh Owner? 8. Apakah perubahan survei yang sudah dipublikasikan
langsung berlaku atau harus menerbitkan versi baru?

------------------------------------------------------------------------

**Dokumen ini menjadi acuan kebutuhan produk dan fungsional MVP
SurveyHub.** Detail desain UI, skema database final, kontrak payload
API, serta strategi deployment perlu diturunkan ke dokumen teknis
setelah keputusan produk yang masih terbuka disepakati.
