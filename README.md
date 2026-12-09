<div align="center">

# 🍜 Kasir Kedai Mang Robin

**Sistem kasir & antrean dapur untuk Kedai Mang Robin Indralaya**

[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev)
[![Gin](https://img.shields.io/badge/Gin-Framework-008ECF?style=for-the-badge&logo=gin&logoColor=white)](https://gin-gonic.com)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?style=for-the-badge&logo=postgresql&logoColor=white)](https://postgresql.org)
[![Vercel](https://img.shields.io/badge/Vercel-Uji_coba-000000?style=for-the-badge&logo=vercel&logoColor=white)](https://vercel.com)
[![Swagger](https://img.shields.io/badge/Swagger-OpenAPI-85EA2D?style=for-the-badge&logo=swagger&logoColor=black)](https://swagger.io)

[![CI](https://img.shields.io/github/actions/workflow/status/mauinGit/Final-Project-GDG/deploy.yml?style=flat-square&label=CI)](https://github.com/mauinGit/Final-Project-GDG/actions)
![License](https://img.shields.io/badge/license-MIT-blue?style=flat-square)

*Final Project — GDGoC UNSRI, Divisi Backend*

</div>

---

## Masalah yang diselesaikan

Di warung makan yang ramai, pesanan berpindah dari kasir ke dapur lewat tiket kertas. Saat antrean panjang, tiket tertukar, terselip, atau terbaca salah. Kasir tidak tahu pesanan mana yang sudah matang, koki tidak tahu mana yang harus didahulukan, dan pelanggan menunggu tanpa kepastian.

Aplikasi ini menghilangkan kertas dari alur itu. Satu sumber kebenaran di database dan aturan status yang dijaga di sisi server, sehingga kasir dan dapur selalu melihat hal yang sama.

Kebutuhan lengkap ada di `PRD.md`. Status pengerjaan per kebutuhan ada di [`docs/GAP_REPORT.md`](docs/GAP_REPORT.md), riwayat perubahan di [`docs/CHANGELOG.md`](docs/CHANGELOG.md).

---

## Cara sistem ini bekerja

Ada dua peran: **kasir** dan **koki**. Masing-masing login dengan username dan langsung dibawa ke halamannya.

| Halaman | Peran | Isi |
|---|---|---|
| `/kasir` | Kasir | Halaman pertama setelah masuk, khusus memesan: cari menu, varian, catatan per item. **Makan di tempat** (wajib nomor meja) atau **Bawa pulang** (wajib nama; centang Grab untuk mengisi Kode Grab). Bayar **Tunai** (uang diterima + kembalian) atau **QRIS** |
| `/kasir/dashboard` | Kasir | Ringkasan hari ini (pemasukan, pengeluaran, laba, jumlah pesanan) dibanding kemarin, pemasukan per Tunai/QRIS/Grab, grafik 14 hari, menu terlaris |
| `/kasir/laporan` | Kasir | Laporan + riwayat dalam satu halaman: pilih rentang tanggal (maks. 366 hari), total per Tunai/QRIS/Grab, tabel transaksi dengan cari (nomor, meja, nama, Kode Grab) dan saring status, lihat/cetak struk, unduh CSV |
| `/kasir/pengeluaran` | Kasir | Catat, ubah, hapus pengeluaran (Bahan Baku, Operasional, Lainnya) per rentang tanggal |
| `/kasir/menu` | Kasir | Kartu menu dengan foto, tandai habis, edit menu + varian dalam satu dialog, kelola dan urutkan kategori |
| `/kasir/akun` | Kasir | Ganti kata sandi sendiri, reset kata sandi koki |
| `/dapur` | Koki (kasir hanya melihat dan bisa ubah/batalkan/cetak) | Koki: dua kolom **Menunggu · Sedang dimasak**, tombol **Mulai Masak** / **Selesai**, **Batalkan langkah** (60 detik). Kasir: tambahan kolom **Siap diambil** untuk pesanan yang bisa diserahkan ke pelanggan |
| `/dapur/riwayat` | Koki, Kasir | Riwayat pesanan per tanggal tanpa nominal uang: selesai/dibatalkan, waktu masak, jumlah porsi, rata-rata lama masak |
| `/struk/:id` | Kasir | Struk 58 mm siap cetak (alamat lama `/kasir/riwayat` diarahkan ke Laporan) |

Di laptop dan tablet navigasi ada di sidebar kiri berisi jam (WIB) dan status printer Bluetooth. Ketuk logo untuk menciutkan sidebar menjadi logo + ikon, ketuk lagi untuk membukanya (pilihan diingat per perangkat). Di HP navigasi pindah ke bottom bar dengan jam dan jumlah antrean di bagian atas. Di halaman kasir, ringkasan antrean dapur (Menunggu, Dimasak, Siap diambil) ada di atas keranjang; ketuk **Siap diambil** untuk melihat pesanan yang sudah bisa diserahkan. Bunyi pendek diputar saat ada pesanan baru dan saat pesanan selesai dimasak; bisa dimatikan dari sidebar atau halaman dapur.

Halaman dapur memeriksa pesanan baru setiap 2 detik dan halaman kasir setiap 3 detik, tanpa perlu reload. Polling dipakai karena Vercel tidak mendukung WebSocket.

Status pesanan mengikuti alur yang dijaga server:

```
pending ──▶ cooking ──▶ done
   │
   └──▶ cancelled     (hanya kasir, wajib alasan, hanya saat masih pending)
```

Perubahan di luar alur itu ditolak. Satu-satunya langkah mundur adalah **Batalkan langkah** oleh koki, maksimal 60 detik setelah salah tekan. Pesanan hanya bisa diubah selama masih Menunggu.

Pemasukan dihitung langsung dari pesanan yang tidak dibatalkan; pengeluaran dicatat manual. Laba/rugi = pemasukan − pengeluaran. Koki tidak pernah menerima data uang dari API.

---

## Keputusan teknis & alasannya

**Harga dibekukan di baris pesanan.** `order_items` menyimpan `price_at_order`, `menu_name`, dan `variant_name` sebagai salinan. Mengubah harga atau nama menu hari ini tidak mengubah riwayat transaksi.

**Harga disimpan sebagai `INT`.** Rupiah tidak punya sen, dan floating point pada uang adalah sumber bug klasik.

**Klien tidak dipercaya soal uang.** Kasir hanya mengirim `menu_item_id`, `variant_id`, dan `quantity`. Harga, subtotal, dan kembalian dihitung di server. Menu yang ditandai habis atau sudah dihapus ditolak.

**Hapus menu = soft delete.** Menu yang pernah dipesan tetap bisa dihapus dari daftar (`deleted_at`), riwayat tetap utuh, dan namanya boleh dipakai lagi.

**Sesi di cookie `HttpOnly`.** Token tidak bisa dibaca JavaScript, jadi tidak bocor lewat XSS. Karena cookie dikirim otomatis, setiap request yang mengubah data wajib membawa header `X-CSRF-Token` (double-submit).

**Refresh token bukan JWT.** Nilai acak yang disimpan sebagai hash SHA-256, sehingga bisa dicabut. Setiap token hanya boleh ditukar sekali; token yang dipakai ulang setelah jeda 30 detik dianggap bocor dan seluruh sesi akun itu dicabut. Jeda 30 detik mencegah dua tab yang refresh bersamaan dianggap pencurian.

**Zona waktu WIB di semua lapisan.** Aplikasi dan sesi database memakai `Asia/Jakarta`, sehingga nomor antrean dan laporan harian berganti tepat tengah malam WIB.

**Migrasi + seed aman untuk serverless.** Dijalankan saat start dalam satu transaksi dengan advisory lock PostgreSQL, sehingga beberapa instance yang start bersamaan tidak bentrok.

**Nomor antrean aman dari tabrakan.** Nomor dibagikan di bawah advisory lock per transaksi dan dijaga indeks unik `(order_date, queue_number)`. Kode Pesanan Grab dijaga indeks unik di database (tidak membedakan huruf besar/kecil), bukan hanya dicek di aplikasi.

**Foto menu disimpan di database.** Vercel tidak punya penyimpanan file permanen, jadi foto diperkecil dulu di browser (± 640 px) lalu disimpan sebagai `BYTEA`. URL foto memuat versi (`?v=`), sehingga browser boleh menyimpannya lama tanpa salah tampil. Menu tanpa foto memakai gambar bawaan kategori (ayam goreng, botol, atau kentang goreng).

**Semua aset ikut di dalam binary** (`go:embed`): halaman, CSS/JS, dan file migrasi. Satu binary sudah cukup untuk dijalankan, baik lokal maupun di Vercel.

---

## Menjalankan secara lokal

Butuh Go 1.25 dan PostgreSQL.

```bash
cp .env.example .env    # isi DB_* atau DATABASE_URL, JWT_SECRET, SEED_*
go run .
```

Buka `http://localhost:8080`. Migrasi, akun awal, dan contoh menu dibuat otomatis saat pertama kali start.

---

## Deploy ke Vercel (uji coba)

1. Siapkan database PostgreSQL terkelola (mis. Neon atau Supabase) dan salin connection string-nya.
2. Import repo ini di Vercel. Tidak perlu build command; Vercel menjalankan `main.go` sebagai server dan mengisi `PORT` sendiri; jangan tambahkan `rewrites` di `vercel.json`.
3. Isi Environment Variables:

   | Variabel | Nilai |
   |---|---|
   | `DATABASE_URL` | Connection string dari Neon/Supabase (dengan `sslmode=require`) |
   | `JWT_SECRET` | Minimal 32 karakter acak |
   | `APP_ENV` | `production` (cookie jadi `Secure`) |
   | `CORS_ORIGINS` | Domain Vercel aplikasi, mis. `https://nama-app.vercel.app` |
   | `SEED_KASIR_USERNAME` / `SEED_KASIR_PASSWORD` | Akun kasir awal |
   | `SEED_KOKI_USERNAME` / `SEED_KOKI_PASSWORD` | Akun koki awal |

4. Deploy. Request pertama sedikit lebih lambat karena menjalankan migrasi.
5. **Ganti kata sandi kedua akun** lewat halaman Akun sebelum dipakai di kedai.
6. **Aktifkan backup database** di penyedia (Neon dan Supabase punya backup harian / point-in-time restore). Data pesanan dan keuangan hanya ada di sana.

> Docker (`dockerfile`, `docker-compose*.yml`) masih ada di repo tetapi tidak dipakai untuk tahap uji coba dan tidak dirawat.

---

## Mencetak struk

Setiap pesanan (menunggu, dimasak, selesai, dibatalkan) punya tombol **Struk** yang membuka pratinjau: logo, nomor pesanan, jenis, meja/nama/Kode Grab, item, total, dan metode bayar. Dari pratinjau ada dua cara cetak:

- **Cetak Bluetooth** (Chrome/Edge di Android, Windows, ChromeOS): hubungkan printer thermal 58 mm sekali lewat kartu printer di sidebar atau menu "Lainnya". Struk dikirim langsung sebagai perintah ESC/POS (32 karakter per baris) lewat Web Bluetooth, tanpa aplikasi tambahan. Browser mengingat printer yang sudah diizinkan. Web Bluetooth tidak tersedia di iPhone/iPad dan Firefox.
- **Printer biasa**: membuka `/struk/:id` dan dialog cetak browser. Pilih ukuran kertas 58 mm, margin **Tidak ada**, dan matikan **Header dan footer**. Cara ini juga bisa dipakai dengan aplikasi seperti **RawBT** di Android.

---

## Konfigurasi

Aplikasi menolak start bila variabel wajib kosong atau tidak valid, dengan pesan yang menyebutkan variabelnya.

| Variabel | Keterangan |
|---|---|
| `DATABASE_URL` | Connection string PostgreSQL. Bila diisi, `DB_*` diabaikan |
| `DB_USER` / `DB_PASSWORD` / `DB_NAME` / `DB_HOST` / `DB_PORT` | Alternatif `DATABASE_URL` |
| `MAINTENANCE_MESSAGE` | Opsional. Jika diisi, semua halaman menampilkan "Sedang dalam perbaikan" dengan pesan ini (mis. `Kembali jam 01.00`). Kosongkan lalu redeploy untuk membuka lagi |
| `APP_PORT` | Port lokal — default `8080`. Jika `PORT` ada (diisi otomatis oleh Vercel), `PORT` yang dipakai |
| `APP_ENV` | `development` atau `production` — default `development` |
| `JWT_SECRET` | **Minimal 32 karakter.** Generate: `openssl rand -base64 48` |
| `CORS_ORIGINS` | Origin yang diizinkan, dipisah koma — default `http://localhost:8080` |
| `SEED_KASIR_USERNAME` / `SEED_KASIR_PASSWORD` | Akun kasir awal (username default `kasir`) |
| `SEED_KOKI_USERNAME` / `SEED_KOKI_PASSWORD` | Akun koki awal (username default `koki`) |

Akun awal hanya dibuat bila belum ada akun dengan peran tersebut, jadi mengganti nilai `SEED_*` setelahnya tidak mengubah akun yang sudah ada.

---

## Struktur proyek

```
├── main.go          # Server lokal + graceful shutdown
├── app/             # Merangkai config, database, migrasi, dan router
├── config/          # Membaca & memvalidasi environment variable
├── database/        # Koneksi, runner migrasi, seed
├── migrations/      # File SQL berurutan (001, 002, …), disematkan ke binary
├── models/          # Struct data & konstanta domain
├── repository/      # Satu-satunya tempat yang menulis SQL
├── service/         # Aturan bisnis: validasi, uang, status, sesi
├── controllers/     # HTTP: bind request, panggil service, terjemahkan error
├── routes/          # Rute halaman & API, urutan middleware
├── middleware/      # Auth, peran, CSRF, PageGuard, rate limit, security headers
├── session/         # Cookie sesi & CSRF
├── frontend/        # Halaman HTML + CSS/JS (vanilla), disematkan ke binary
├── internal/testdb/ # Helper database untuk integration test
├── docs/            # GAP_REPORT, CHANGELOG, dan Swagger hasil `swag init`
└── vercel.json
```

---

## Pengujian

**Unit test** menguji aturan bisnis dengan mock, tanpa database:

```bash
go test ./...
```

**Integration & feature test** memakai PostgreSQL sungguhan: SQL, constraint, migrasi, serta alur HTTP lengkap (login per peran, redirect halaman, RBAC API, CSRF, sesi, kelola menu, pesanan Di Tempat & Grab, ubah/batal, batalkan langkah, laporan, pengeluaran, skenario UAT). Tanpa `TEST_DATABASE_URL`, testcontainers menyalakan PostgreSQL di Docker.

```bash
# Dengan database yang sudah ada (skema public akan DIHAPUS dan dibuat ulang)
TEST_DATABASE_URL=postgres://user@localhost:5432/kedai_test?sslmode=disable \
  go test -tags=integration -p 1 ./repository/... ./app/...
```

`-p 1` wajib karena semua paket memakai database yang sama.

---

## Dokumentasi API

Swagger UI: **`/swagger/index.html`**. Dibuat ulang dengan:

```bash
swag init -g main.go -o docs
```

Ringkasan endpoint (semua di bawah `/api`):

| Method | Endpoint | Akses |
|---|---|---|
| `POST` | `/auth/login`, `/auth/refresh`, `/auth/logout` | Publik |
| `GET` | `/auth/me` | Kasir, Koki |
| `POST` | `/auth/password` | Kasir |
| `GET` | `/users` · `PUT /users/{id}/password` | Kasir (reset koki) |
| `GET` | `/orders` (`?q=&date=&from=&to=&source=&status=&ready=1`; `q` cocok dengan no pesanan, meja — `7` atau `Meja 7` —, nama, kode Grab, nama menu), `/orders/{id}` | Kasir, Koki (koki tanpa data uang) |
| `POST` | `/orders` (item boleh `without_rice: true` untuk menu `rice_optional`; `source`: `dine_in` + `table_number`, `takeaway` + `customer_name`, atau `grab` + `grab_order_id`; `payment_method`: `cash` atau `qris`) | Kasir |
| `PUT` | `/orders/{id}` (ubah, hanya Menunggu) | Kasir |
| `POST` | `/orders/{id}/cancel` (wajib alasan) | Kasir |
| `POST` · `DELETE` | `/orders/{id}/pickup` (tandai / urungkan Sudah diambil, hanya Selesai) | Kasir |
| `PATCH` | `/orders/{id}/status` | Koki |
| `POST` | `/orders/{id}/undo` (≤ 60 detik) | Koki |
| `GET` · `POST` | `/menu` | Kasir |
| `GET` · `PATCH` · `DELETE` | `/menu/{id}` | Kasir |
| `PATCH` | `/menu/{id}/active` | Kasir |
| `PUT` | `/menu/order` | Kasir |
| `POST` | `/menu/{id}/variants` | Kasir |
| `GET` · `PUT` · `DELETE` | `/menu/{id}/image` (foto opsional, multipart `image`, maks. 1 MB) | Kasir |
| `PATCH` · `DELETE` | `/variants/{id}` · `PATCH /variants/{id}/active` | Kasir |
| `POST` · `PATCH` · `DELETE` | `/categories` · `/categories/{id}` · `PUT /categories/order` | Kasir |
| `GET` | `/reports/daily`, `/reports/monthly` | Kasir |
| `GET` | `/reports/daily/export`, `/reports/monthly/export` (CSV) | Kasir |
| `GET` | `/reports/range?from=&to=` · `/reports/range/export` (CSV, maks. 366 hari) | Kasir |
| `GET` · `POST` | `/expenses` (`?date=` atau `?from=&to=`) | Kasir |
| `PATCH` · `DELETE` | `/expenses/{id}` | Kasir |

Request yang mengubah data dari browser wajib membawa header `X-CSRF-Token` berisi nilai cookie `of_csrf`. Login hanya mengirim token lewat cookie, tidak di body response.

---

<div align="center">

Dibangun oleh **Maulana & Claude** — [GitHub](https://github.com/mauinGit)

</div>
