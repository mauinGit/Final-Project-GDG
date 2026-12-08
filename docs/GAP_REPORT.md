# Gap Report — PRD vs Kode yang Ada

> Tanggal audit: 7 Desember 2026
> Acuan: `PRD.md` (Sistem Kasir dan Manajemen Pesanan Kedai Mang Robin Indralaya)
> Basis kode: commit `8118998` (branch `master`)
> Cakupan awal: audit saja. Bagian 1–8 adalah **potret saat audit** dan sengaja tidak diubah.
> **Status terbaru ada di bagian 0** (diperbarui setelah Sprint 1, 7 Desember 2026).

---

## 0. Status Setelah Sprint 1

Rincian perubahan ada di `docs/CHANGELOG.md`.

### 0.1 Keputusan yang diambil

| No | Keputusan |
|---|---|
| D1 | **Vercel** untuk tahap uji coba. Go berjalan sebagai serverless function (`api/index.go`), PostgreSQL eksternal lewat `DATABASE_URL`. WebSocket diganti **polling** (dapur 2 detik, kasir 3 detik). Docker tidak diurus. |
| D2 | Vanilla JS + HTML per halaman, disematkan ke binary (`go:embed`). Tanpa framework dan build step. |
| D3 | Login dengan username. |
| D4 | Diskon disembunyikan dari UI (API tetap ada). |
| D5 | Cookie `HttpOnly` (`SameSite=Lax`, `Secure` di production) + CSRF double-submit. |
| D6 | Q1–Q5 PRD **masih terbuka**. Belum menghambat Sprint 1. |

### 0.2 Status FR Sprint 1

| ID | Status | Catatan |
|---|---|---|
| FR-01 | Sudah | Username, pesan "Username atau kata sandi salah". |
| FR-02 | Sudah | `/kasir`, `/kasir/menu`, `/kasir/akun`, `/dapur`. |
| FR-03 | Sudah | Redirect halaman per peran di server, API 401/403. Sisa celah: koki masih bisa membaca nominal uang lewat `GET /api/orders` (lihat 0.5). |
| FR-04 | Sudah | |
| FR-05 | Sudah | Refresh token di cookie, 30 hari bila "Tetap masuk di perangkat ini". |
| FR-06 | Sudah | Ganti kata sandi sendiri + reset kata sandi koki. |
| FR-30 | Sudah | |
| FR-31 | Sudah | Termasuk varian dengan harga opsional. |
| FR-32 | Sudah | Menu dan varian. |
| FR-33 | Sudah | Soft delete, snapshot nama varian. |
| FR-34 | Sudah | Tombol Naik/Turun. |
| Seed | Sudah | Akun + contoh menu. Harga contoh, wajib dicek pemilik. |

### 0.3 FR Sprint berikutnya yang ikut bergeser

| ID | Status baru | Catatan |
|---|---|---|
| FR-10 | Sebagian → hampir sudah | Menu per kategori (tab), varian, catatan per baris. |
| FR-14 | Sebagian | Tombol uang cepat ada. Metode `tunai/grab` belum (Sprint 3). |
| FR-15 | Sebagian | Tombol "Konfirmasi Pesanan". `confirmed_at` belum. |
| FR-16 | Sebagian | FIFO + jam masuk + varian. Label sumber Di Tempat/Grab belum. |
| FR-17 | Sebagian | Bug koki bisa membatalkan sudah ditutup, label sesuai AC. "Batalkan langkah" belum. |
| FR-18 | Sebagian | Pembaruan otomatis lewat polling. "Selesai hari ini" belum. |
| NFR-04 | Sebagian | WebSocket tanpa autentikasi sudah hilang, CSRF ditambahkan. |
| NFR-06 | Sebagian → hampir sudah | Zona waktu WIB di app + DB, format `Rp25.000`. |

### 0.4 Verifikasi

- `go build ./...`, `go vet -tags=integration ./...` bersih.
- Unit test lulus. Integration + feature test HTTP: **53 test lulus** (`go test -tags=integration -p 1 ./repository/ ./app/`) pada PostgreSQL lokal.
- Upgrade dari skema lama (migrasi 001–005 berisi data) ke 007 berhasil tanpa duplikasi akun/menu.
- Uji manual di browser (localhost): login salah/benar, kelola menu (tambah, tandai habis), pesan Ayam Spicy Level 2 + catatan, uang pas, konfirmasi → muncul di dapur → Mulai Masak → Selesai, koki dialihkan dari `/kasir` ke `/dapur`.
- **Belum diuji:** deploy sungguhan ke Vercel (runtime Go dan `go:embed` di Vercel), tablet Android 11" dan ponsel (NFR-05).

### 0.5 Gap yang tercatat untuk sprint berikutnya

- Koki masih menerima field uang (total, bayar, kembalian) dari `GET /api/orders` (NFR-04).
- `customer_name` masih wajib, PRD minta opsional (FR-11, Sprint 2).
- Nomor antrean masih `COUNT(*)+1` tanpa kunci; belum ada `order_date` + unik `(order_date, queue_number)` (FR-11, NFR-07).
- Temuan T1 (nama `Dockerfile`) sengaja dibiarkan karena Docker tidak dipakai.

---

## 1. Ringkasan

Repository ini sudah berisi backend **OrderFlow**, sistem kasir + antrean dapur generik yang dibuat untuk Final Project GDGoC. Fondasinya kuat: login dua peran, RBAC di server, pesanan dengan snapshot harga, alur status yang dijaga server, WebSocket real-time, laporan harian, migrasi berversi, unit test dan integration test.

Yang belum ada sebagian besar adalah fitur khusus Kedai Mang Robin: **varian menu, kategori sebagai tabel, nonaktifkan menu, pesanan Grab, edit pesanan, cetak struk, pengeluaran, laba/rugi, dan rekap bulanan**. Frontend saat ini hanya satu halaman demo (`frontend/index.html`) dan belum memenuhi standar usability PRD.

| Status | Jumlah FR (38) | Jumlah NFR (7) |
|---|---|---|
| Sudah | 3 | 0 |
| Sebagian | 17 | 6 |
| Belum | 18 | 1 |

**Risiko terbesar:** stack yang ada (Go + PostgreSQL + WebSocket + Docker) **tidak bisa berjalan di Hostinger Premium Web Hosting** (shared hosting PHP + MySQL) yang dianggarkan di PRD bagian 9. Sesuai instruksi, stack tidak diganti. Akibatnya target hosting perlu diputuskan ulang (lihat bagian 7, keputusan D1).

---

## 2. Stack yang ditemukan

| Lapisan | Yang dipakai | Lokasi |
|---|---|---|
| Bahasa / runtime | Go 1.25 | `go.mod` |
| HTTP framework | Gin | `routes/routes.go`, `controllers/` |
| Basis data | PostgreSQL 16 via `pgx/v5` (SQL mentah, tanpa ORM) | `database/`, `repository/` |
| Migrasi | Runner sendiri, file `.sql` berurutan, tercatat di `schema_migrations` | `database/migrate.go`, `migrations/` |
| Auth | JWT access token 15 menit + refresh token 7 hari (rotasi + reuse detection), bcrypt | `service/auth_service.go`, `utils/` |
| Real-time | WebSocket (gorilla/websocket), hub broadcast ke semua klien | `ws/` |
| Frontend | Satu file HTML + vanilla JS, disajikan statis oleh Gin | `frontend/index.html` |
| Dokumentasi API | Swagger (swaggo) di `/swagger/*` | `docs/` |
| Observability | slog (JSON di production), request ID, rate limiter per IP, `/healthz` `/readyz` | `logger/`, `middleware/` |
| Test | Unit test service (mock), integration test repository (testcontainers + Postgres) | `service/*_test.go`, `repository/*_test.go` |
| Deploy | Docker multi-stage, docker-compose, GitHub Actions build & push ke GHCR | `dockerfile`, `docker-compose*.yml`, `.github/workflows/deploy.yml` |

Kondisi build saat audit: `go vet ./...` bersih, `go test ./...` lulus (paket `service`). Integration test (`-tags=integration`) tidak dijalankan karena butuh Docker.

### Rute API yang ada

| Method | Path | Peran |
|---|---|---|
| POST | `/api/auth/login`, `/api/auth/refresh` | publik (rate limit ketat) |
| GET | `/api/auth/me` | login |
| POST | `/api/auth/logout` | login |
| GET | `/api/orders`, `/api/orders/:id` | kasir & koki |
| POST | `/api/orders` | kasir |
| DELETE | `/api/orders/:id` (batal) | kasir |
| PATCH | `/api/orders/:id/status` | koki |
| GET | `/api/menu`, `/api/menu/:id` | kasir & koki |
| POST / PATCH / DELETE | `/api/menu`, `/api/menu/:id` | kasir |
| GET | `/api/reports/daily` | kasir |
| GET | `/ws/orders` | **tanpa autentikasi** |

---

## 3. Kebutuhan Fungsional

### Modul 1 — Autentikasi dan Hak Akses

| ID | Status | Lokasi | Catatan |
|---|---|---|---|
| FR-01 | Sebagian | `controllers/auth_controller.go`, `migrations/001_init_schema.sql`, `frontend/index.html:222` | Login memakai **email**, PRD minta **username**. Tabel `users` belum punya kolom `username` dan `name`. Pesan gagal "Email atau kata sandi tidak cocok", AC minta "Username atau kata sandi salah". |
| FR-02 | Sebagian | `frontend/index.html:437` (`mulai()`) | Kasir langsung melihat area pesanan dan koki melihat antrean, tetapi semuanya satu halaman tanpa rute (`/kasir/*`, `/dapur`). |
| FR-03 | Sebagian | `routes/routes.go`, `middleware/auth_middleware.go` | Mutasi dan laporan sudah dibatasi peran di server. Celah: (1) `/ws/orders` tanpa token dan `CheckOrigin` selalu `true`, siapa pun bisa menerima seluruh data pesanan termasuk nominal; (2) koki bisa `GET /api/orders` lengkap dengan total dan pembayaran; (3) belum ada halaman per peran, jadi aturan "dialihkan ke halaman utama peran" belum bisa diterapkan. |
| FR-04 | Sudah | `frontend/index.html:249`, `:426` | Tombol "Keluar" mencabut refresh token lalu memuat ulang halaman. |
| FR-05 | Belum | `frontend/index.html:343` | Token hanya disimpan di variabel JS. Reload tablet = harus login ulang. Refresh token 7 hari di server sudah ada, tinggal disimpan di klien (sebaiknya cookie `HttpOnly`). |
| FR-06 | Belum | — | Tidak ada endpoint ganti kata sandi atau reset kata sandi koki. Kata sandi seed tidak bisa diganti tanpa akses database. |

### Modul 2 — Manajemen Pesanan dan Integrasi Dapur

| ID | Status | Lokasi | Catatan |
|---|---|---|---|
| FR-10 | Sebagian | `frontend/index.html:458` (`muatMenu`), `:513` (`gambarStruk`) | Menu tampil sebagai tombol dan bisa diberi catatan per item. Belum dikelompokkan per kategori (hanya diurutkan), tidak ada pilihan varian, input catatan kecil (12 px). Item yang sama ditambah dua kali digabung jadi satu baris, sehingga tidak bisa punya catatan berbeda (mis. 1 "tanpa sayur", 1 normal). |
| FR-11 | Sebagian | `service/order_service.go:120`, `repository/order_repository.go:228` | Nomor antrean reset harian sudah ada. Masalah: (1) `customer_name` **wajib**, PRD minta opsional; (2) nomor dihitung `COUNT(*)+1` tanpa kunci atau constraint unik, dua kasir bersamaan bisa dapat nomor sama; (3) batas hari memakai `CURRENT_DATE` database (zona UTC di container), bukan WIB; (4) format belum `#001`. |
| FR-12 | Belum | `migrations/002_menu_items.sql` | Kategori masih teks bebas di `menu_items.category`. Tidak ada tabel `categories` dan `menu_variants`. |
| FR-13 | Sudah | `service/order_service.go:88`, `frontend/index.html:558` | Subtotal dan total dihitung otomatis di server dan ditampilkan di klien. Catatan: ada field **diskon** yang tidak diminta PRD (lihat keputusan D4). |
| FR-14 | Sebagian | `service/order_service.go:111`, `frontend/index.html:297` | Uang diterima dan kembalian sudah dihitung di server, uang kurang ditolak. Belum ada tombol nominal cepat (uang pas, 20.000, 50.000, 100.000). Metode masih `cash`/`non_cash`, belum `tunai`/`grab`. |
| FR-15 | Sebagian | `controllers/order_controller.go:55`, `:83` | Pesanan tersimpan berstatus pending dan di-broadcast lewat WebSocket. Belum ada kolom `confirmed_at`. Label tombol "Simpan pesanan", bukan "Konfirmasi". |
| FR-16 | Sebagian | `frontend/index.html:619`, `repository/order_repository.go:101` | Kartu menampilkan nomor, nama, item, jumlah, catatan (warna berbeda). Kurang: **urutan FIFO** (query `ORDER BY created_at DESC`), jam masuk, sumber Di Tempat/Grab, varian. Koki mengambil 40 pesanan terbaru dari **semua tanggal** lalu memfilter status di klien, sehingga pesanan menunggu yang lebih lama bisa tidak tampil. |
| FR-17 | Sebagian | `service/order_service.go:225`, `frontend/index.html:696` | Transisi pending → cooking → done dijaga server. Kurang: tombol "Batalkan langkah". **Bug:** `isAllowedTransition` mengizinkan pending → cancelled lewat `PATCH /status`, padahal rute itu khusus koki, jadi koki bisa membatalkan pesanan. Label tombol "Mulai masak"/"Tandai selesai", AC minta "Mulai Masak"/"Selesai". |
| FR-18 | Sebagian | `ws/hub.go`, `frontend/index.html:785` | Perubahan status di-broadcast dan layar kasir memuat ulang daftar tanpa reload halaman. Kurang: kasir hanya melihat 12 pesanan terbaru dari semua tanggal (bukan daftar pesanan aktif), dan belum ada bagian "Selesai hari ini" di dapur. Lihat juga risiko hosting WebSocket di D1. |
| FR-19 | Belum | — | Tidak ada bunyi notifikasi dan sorotan kartu baru. |
| FR-20 | Belum | — | Tidak ada endpoint ubah pesanan dan kolom `is_edited`. `ErrNotEditable` sudah ada tetapi hanya dipakai untuk pembatalan. |
| FR-21 | Sebagian | `service/order_service.go:205`, `repository/report_repository.go:26` | Batal hanya oleh kasir, hanya saat pending, tidak dihitung pemasukan, hilang dari antrean koki. Kurang: alasan batal (`cancel_reason`), `cancelled_at`, dialog konfirmasi di UI. |
| FR-22 | Sebagian | `repository/order_repository.go:72` | API sudah bisa filter status + tanggal dengan paginasi. Kurang: pencarian nomor pesanan dan kode Grab, filter sumber, dan halaman riwayat di UI. |
| FR-23 | Belum | — | Tidak ada halaman struk 58 mm, cetak, maupun cetak ulang. |

### Modul 3 — Manajemen Menu

| ID | Status | Lokasi | Catatan |
|---|---|---|---|
| FR-30 | Belum | — | Kategori bukan entitas. Tidak ada CRUD kategori. |
| FR-31 | Sebagian | `controllers/menu_controller.go`, `service/menu_service.go` | CRUD menu ada di API (nama unik case-insensitive, harga ≥ 0). Kurang: varian, relasi ke kategori, dan **UI kelola menu** (halaman kasir hanya menulis "Tambahkan lewat `POST /api/menu`"). |
| FR-32 | Belum | — | Tidak ada kolom `is_active` di menu maupun varian. |
| FR-33 | Sebagian | `migrations/002_menu_items.sql:15`, `service/order_service.go:96` | Snapshot nama dan harga di `order_items` sudah ada, jadi riwayat aman. Tetapi menu yang sudah dipesan **tidak bisa dihapus sama sekali** (FK `RESTRICT` → 409). PRD minta soft delete (`deleted_at`). Snapshot nama varian belum ada. |
| FR-34 | Belum | `repository/menu_repository.go:43` | Urutan tetap `ORDER BY category, name`. Tidak ada `sort_order`. |

### Modul 4 — Transaksi Khusus Grab

| ID | Status | Lokasi | Catatan |
|---|---|---|---|
| FR-40 | Belum | — | Tidak ada formulir atau tombol "Pesanan Grab". |
| FR-41 | Belum | — | Tidak ada kolom `grab_order_id` dan constraint unik. |
| FR-42 | Belum | — | Tidak ada kolom `source` dan label GRAB di antrean. |
| FR-43 | Belum | `migrations/004_order_payment.sql:13` | Constraint metode bayar hanya `cash`/`non_cash`. Belum ada `grab`. |
| FR-44 | Belum | — | Total selalu dari harga menu. Belum ada override total (tunggu jawaban Q2). |
| FR-45 | Belum | — | Laporan dan daftar pesanan belum bisa difilter sumber atau dicari kode Grab. |

### Modul 5 — Laporan Keuangan

| ID | Status | Lokasi | Catatan |
|---|---|---|---|
| FR-50 | Sudah | `repository/report_repository.go:22` | Pemasukan dihitung dari `orders` yang statusnya bukan `cancelled`, tanpa tabel terpisah, sesuai catatan PRD bagian 10. (Lihat masalah zona waktu di NFR-06.) |
| FR-51 | Belum | — | Tidak ada tabel, API, maupun UI pengeluaran. |
| FR-52 | Sebagian | `repository/report_repository.go`, `models/report.go` | Rekap harian sudah ada: jumlah pesanan, batal, omzet kotor/bersih, tunai vs non-tunai. Kurang: pisah Di Tempat vs Grab, total pengeluaran, laba/rugi. |
| FR-53 | Belum | — | Tidak ada rekap bulanan. |
| FR-54 | Sebagian | `frontend/index.html:312` | Panel "Penjualan hari ini" menampilkan jumlah pesanan dan omzet. Kurang: pengeluaran dan laba/rugi hari ini. |
| FR-55 | Sebagian | `repository/report_repository.go:56` | Menu terlaris sudah ada, tetapi hanya per satu tanggal, bukan periode pilihan. |
| FR-56 | Belum | — | Tidak ada ekspor PDF/CSV. |

---

## 4. Kebutuhan Non-Fungsional

| ID | Status | Lokasi | Catatan |
|---|---|---|---|
| NFR-01 Usability | Sebagian | `frontend/index.html` (CSS baris 1–217) | Tombol aksi (`.act`) tingginya sekitar 33 px, di bawah minimum 48 px. Banyak teks 12–14 px. Field diskon menambah langkah. Pesan error validasi Gin mentah bisa tampil ke pengguna (mis. `input tidak valid: Key: 'createOrderRequest.CustomerName'...`). Menu tidak per kategori. |
| NFR-02 Performance | Sebagian | `ws/`, `frontend/index.html:785` | Push WebSocket secara teori < 2 detik, tetapi belum diukur. Setiap event memicu `GET /api/orders` penuh. Sangat bergantung pada hosting yang mendukung WebSocket (D1). |
| NFR-03 Reliability | Sebagian | `frontend/index.html:797`, `docker-compose.yml` | WebSocket menyambung ulang otomatis dan menampilkan status. Gagal simpan pesanan menampilkan error dan keranjang tidak dikosongkan (tidak hilang diam-diam). Kurang: setelah tersambung ulang daftar **tidak dimuat ulang**, jadi event yang terlewat tidak terlihat sampai event berikutnya; tidak ada backup database terjadwal; tidak ada banner offline yang jelas. |
| NFR-04 Security | Sebagian | `utils/password.go`, `middleware/` | Sudah: bcrypt, RBAC di server untuk mutasi, rate limit login, security headers, query terparameter, `.env` di-ignore. Kurang: WebSocket tanpa autentikasi dan origin terbuka; koki bisa membaca data keuangan pesanan; kata sandi seed belum bisa diganti (FR-06). CSRF: autentikasi saat ini lewat header `Authorization`, jadi belum rentan CSRF. Jika FR-05 diwujudkan dengan cookie, proteksi CSRF wajib ditambahkan. |
| NFR-05 Compatibility | Belum | `frontend/index.html:107` | Hanya ada satu media query (`max-width: 860px`). Belum diuji di tablet Android 11", laptop, atau ponsel. |
| NFR-06 Lokalisasi | Sebagian | `repository/*.go`, `service/report_service.go:56`, `dockerfile` | Bahasa UI sudah Indonesia. Format Rupiah `Rp 25.000` (pakai spasi), PRD minta `Rp25.000`. **Zona waktu belum diatur:** image Alpine tanpa `tzdata`, Postgres default UTC, query memakai `created_at::date` dan `CURRENT_DATE` dalam UTC. Pesanan 00:00–06:59 WIB tercatat di tanggal sebelumnya, nomor antrean reset pukul 07:00 WIB. `parseReportDate` juga mencampur zona lokal dan UTC. |
| NFR-07 Volume | Sebagian | `migrations/001_init_schema.sql:20` | Ada indeks terpisah di `orders(status)` dan `orders(created_at)`. Kurang: kolom `order_date` + indeks `(order_date, status)`, indeks `grab_order_id`, `expenses(expense_date)`. Filter `created_at::date = ...` tidak bisa memakai indeks `created_at`. |

---

## 5. Model Data: PRD vs Skema Sekarang

| Tabel PRD | Skema sekarang | Gap |
|---|---|---|
| `users` | `users(id, email, password_hash, role, created_at)` | Tambah `username` (unik) dan `name`, `updated_at`. Role sudah `kasir`/`koki`. |
| `categories` | — (teks di `menu_items.category`) | Tabel baru + `sort_order` + `deleted_at`, migrasi data dari kolom teks. |
| `menus` | `menu_items(id, name, price, category, image_url, ...)` | Tambah `category_id`, `is_active`, `sort_order`, `deleted_at`. Nama tabel boleh tetap `menu_items` (tidak perlu rename). |
| `menu_variants` | — | Tabel baru. |
| `orders` | `queue_number, customer_name, status, subtotal, discount, total, payment_method, amount_paid, change_amount` | Tambah `order_date`, `source`, `grab_order_id` (unik), `cancel_reason`, `is_edited`, `cashier_id`, `confirmed_at`, `cooking_at`, `done_at`, `cancelled_at`. `customer_name` jadi nullable. Metode bayar `cash/non_cash` → `tunai/grab`. Nilai status boleh tetap Inggris di DB (`pending/cooking/done/cancelled`) asalkan label UI Indonesia. Tambah unik `(order_date, queue_number)`. |
| `order_items` | `menu_item_id, menu_name, quantity, note, price_at_order` | Tambah `variant_id`, `variant_name_snapshot`, `line_total`. FK `menu_item_id` diubah dari `RESTRICT` agar cocok dengan soft delete. |
| `expenses` | — | Tabel baru. |
| — | `refresh_tokens` | Tidak ada di PRD, tetap dipakai (mendukung FR-05). |

---

## 6. Temuan Lain (di luar pemetaan FR)

| No | Temuan | Lokasi | Dampak |
|---|---|---|---|
| T1 | CI dan compose merujuk `Dockerfile`, tetapi file bernama `dockerfile` (huruf kecil). Di Windows tidak masalah, di runner Linux build image gagal. | `.github/workflows/deploy.yml:74`, `docker-compose.yml:25` | Job `build-and-push` gagal. |
| T2 | `Hub.Broadcast` mengirim ke channel tanpa buffer, sehingga handler HTTP ikut menunggu loop hub. Aman untuk beban kedai, tetapi perlu diingat saat broadcast bertambah. | `ws/hub.go:61` | Rendah. |
| T3 | `var _ = fmt.Sprintf // hapus baris ini...` tertinggal. | `service/menu_service.go:111` | Kosmetik. |
| T4 | Belum ada test untuk controller/route (RBAC per rute), WebSocket, dan report service. DoD bagian 11 minta feature test alur utama termasuk RBAC. | — | Perlu test HTTP (`httptest` + Gin). |
| T5 | Belum ada `docs/CHANGELOG.md` yang diminta PRD bagian 0.7. | — | Dibuat di akhir Sprint 1. |
| T6 | `PRD.md` belum di-commit. | — | — |
| T7 | Seed hanya membuat akun, belum ada contoh kategori/menu (Ayam Spicy Level 1–3, Kwetiau, minuman). | `database/seed.go` | Bagian dari Sprint 1. |

---

## 7. Keputusan yang Dibutuhkan Sebelum Mulai

| No | Keputusan | Pilihan / rekomendasi |
|---|---|---|
| **D1** | **Hosting.** Go + PostgreSQL + WebSocket tidak jalan di Hostinger Premium Web Hosting (shared). | Rekomendasi: pakai **VPS** (mis. Hostinger KVM 1 atau sejenis) dengan Docker compose yang sudah ada. Alternatif lain butuh ganti stack, dan itu di luar instruksi. Perlu konfirmasi anggaran ke tim. |
| D2 | **Frontend.** File tunggal `index.html` sudah 805 baris dan akan bertambah banyak (kelola menu, Grab, struk, riwayat, laporan, pengeluaran). | Rekomendasi: tetap vanilla JS + HTML yang disajikan Gin (tanpa build step), dipecah jadi beberapa halaman per peran (`/kasir`, `/kasir/menu`, `/kasir/laporan`, `/dapur`, `/struk/:id`) dan file JS/CSS bersama. Tidak menambah framework baru. |
| D3 | **Login dengan username.** | Tambah kolom `username`, login pakai username sesuai PRD. Email bisa dibuang atau dibiarkan opsional. |
| D4 | **Diskon.** Fitur diskon ada di kode tetapi tidak ada di PRD. | Rekomendasi: sembunyikan dari UI kasir (kolom DB dibiarkan bernilai 0) agar alur tetap 2–3 klik. |
| D5 | **Penyimpanan sesi (FR-05).** | Rekomendasi: refresh token di cookie `HttpOnly; Secure; SameSite=Strict`, ditambah proteksi CSRF untuk endpoint yang memakai cookie. |
| D6 | Pertanyaan terbuka PRD **Q1–Q5** (perangkat & printer, harga Grab, nomor meja, ubah/batal saat dimasak, kategori pengeluaran). | Q2 menentukan FR-44, Q4 menentukan FR-20/21, Q1 menentukan FR-23. |

---

## 8. Usulan Urutan Kerja Sprint 1

Sesuai PRD bagian 8 (FR-01–FR-06, FR-30–FR-34, seed):

1. Perbaiki fondasi: zona waktu WIB (app + DB), nama `Dockerfile`, RBAC WebSocket (wajib token, cek origin), tutup transisi pending → cancelled dari koki.
2. Migrasi `users`: `username`, `name`. Login pakai username, pesan error sesuai AC.
3. FR-05 sesi panjang + FR-06 ganti kata sandi / reset kata sandi koki.
4. Migrasi `categories`, `menu_variants`, kolom `is_active`, `sort_order`, `deleted_at`. Soft delete menu.
5. API + UI kelola kategori, menu, varian, sakelar aktif/nonaktif, urutan tampil.
6. Pisah halaman per peran + redirect peran yang salah (FR-02, FR-03).
7. Seed contoh menu Kedai Mang Robin.
8. Feature test HTTP untuk login per peran dan RBAC rute. Buat `docs/CHANGELOG.md`, perbarui laporan ini.
