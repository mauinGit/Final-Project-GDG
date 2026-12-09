# Changelog

Catatan perubahan per sprint, sesuai PRD bagian 0.7.

## Pencarian & Sudah Diambil

Tanggal: 9 Desember 2026.

- **Pencarian** di Laporan dan Riwayat kini memahami `Meja 7` / `meja7` (bukan hanya `7`) dan nama menu di dalam pesanan, selain no pesanan, nama pelanggan, dan kode Grab. Ketikan cepat tidak lagi tertimpa hasil pencarian lama, dan hasil kosong menjelaskan apa saja yang bisa dicari.
- **Sudah diambil**: kasir menekan tombol ini setelah makanan diserahkan ke pelanggan (di dialog *Siap diambil* dan kolom *Siap diambil* di antrean). Pesanan hilang dari daftar, status tetap Selesai sehingga laporan tidak berubah. Salah tekan bisa diurungkan dari notifikasi atau dialog.
- Migrasi `014_order_picked_up.sql`: kolom `orders.picked_up_at`. Endpoint `POST`/`DELETE /orders/{id}/pickup`, filter `GET /orders?ready=1`. Koki membatalkan langkah Selesai ikut menghapus tanda diambil.
- Riwayat menampilkan jam diambil.
- Perbaikan: dialog *Siap diambil* di halaman kasir tampil kosong karena `orders.js` belum dimuat di halaman itu.

## Revisi Tampilan & Alur Kasir

Tanggal: 9 Desember 2026. Revisi pemilik setelah uji coba: identitas mengikuti logo, kasir fokus memesan, laporan lebih sederhana, dan cetak struk Bluetooth.

### Berubah

- **Identitas:** logo Nasi Goreng Mang Robin dipakai di sidebar, login, layar pembuka, dan struk. Warna mengikuti logo (merah marun, kuning, jingga, krem), datar tanpa gradien. Huruf Plus Jakarta Sans untuk teks dan Bitter untuk judul, disimpan sendiri di `frontend/assets/fonts/` (WOFF2 variable, subset Latin, lisensi SIL OFL 1.1) karena CSP tidak mengizinkan Google Fonts.
- **Gambar warna-warni dan emoji dihapus.** Semua ikon kini ikon garis satu warna; menu tanpa foto memakai ikon kategori yang tenang.
- **Login** dibagi 70/30: panel kiri berisi logo, salam sesuai jam WIB (Selamat pagi/siang/sore/malam), jam, dan info singkat; panel kanan formulir masuk.
- **Layar pembuka** berlogo saat halaman memuat.
- **Kasir** langsung terbuka setelah masuk dan hanya berisi menu + keranjang. Ringkasan hari ini pindah ke **Dashboard** (di bawah Kasir pada navigasi).
- **Jenis pesanan:** *Makan di tempat* wajib nomor meja; *Bawa pulang* wajib nama pelanggan, dengan centang **Pesanan Grab** untuk mengisi Kode Grab dan total dari aplikasi.
- **Pembayaran:** Tunai (dengan tombol uang cepat dan kembalian) atau **QRIS** (dicatat dibayar pas).
- **Antrean Dapur** menjadi papan tiga kolom Menunggu · Dimasak · Selesai hari ini. "Selesai hari ini" pindah dari kasir ke sini.
- **Riwayat dan Laporan digabung** menjadi satu halaman Laporan dengan rentang tanggal, total per Tunai/QRIS/Grab, tabel transaksi (cari, saring status, halaman), dan unduh CSV. `/kasir/riwayat` diarahkan ke `/kasir/laporan`.
- **Pengeluaran** dan **Kelola Menu** disederhanakan: daftar per rentang tanggal dengan chip kategori; kartu menu dengan satu dialog untuk data menu, foto, dan varian.
- **Sidebar** laptop/tablet berisi jam WIB dan status printer, dan bisa diciutkan menjadi logo + ikon dengan mengetuk logo. Ringkasan antrean dapur (Menunggu, Dimasak, Siap diambil) pindah ke atas keranjang kasir; **Siap diambil** membuka daftar pesanan yang bisa diserahkan. Bunyi pendek saat pesanan baru masuk dan saat pesanan selesai dimasak (bisa dimatikan).
- **Dapur koki** hanya dua kolom (Menunggu, Sedang dimasak); pesanan yang baru ditandai selesai tetap tampil 60 detik untuk dibatalkan. Kolom **Siap diambil** hanya untuk kasir.
- **Login:** jam juga tampil di HP, pesan salah sandi di tengah, teks promosi dan petunjuk centang dihapus. Scrollbar vertikal di halaman kasir disembunyikan (halaman tetap bisa digulir).

### Ditambahkan

- **Menu asli kedai** (migrasi `013_menu_kedai.sql`): Nasi Goreng, Mie Tek-Tek (16), Kwetiau (16), Ayam, Jajanan, Minuman — 57 menu. Menu lama diarsipkan (soft delete), riwayat pesanan tetap utuh; migrasi tidak berjalan dua kali.
- **Pilihan tanpa nasi** (migrasi `012_menu_rice_option.sql`): di Kelola Menu centang "Bisa tanpa nasi" dan isi potongan harga. Di kasir, centang "Pakai nasi" (bawaan tercentang) ada di dialog varian dan di setiap baris keranjang; ketuk nama item di keranjang untuk mengganti varian/nasi. Dapur dan struk menampilkan "Tanpa nasi". Ayam Goreng, Ayam Geprek, dan Ayam Spicy: tanpa nasi −Rp3.000.
- **Riwayat untuk koki** (`/dapur/riwayat`): pesanan per tanggal tanpa nominal uang, waktu mulai/selesai masak, jumlah porsi, rata-rata lama masak.
- **Cetak struk Bluetooth** (Web Bluetooth + ESC/POS 58 mm) dan **pratinjau struk** untuk setiap pesanan apa pun statusnya.
- Migrasi `011_order_type_qris.sql`: kolom `orders.table_number`, sumber `takeaway`, metode bayar `qris`.
- API: `GET /api/reports/range`, `GET /api/reports/range/export`, filter `from`/`to` di `GET /api/orders` dan `GET /api/expenses`, pencarian pesanan berdasarkan nomor meja dan nama pelanggan. Rekap harian kini memuat `income_cash` dan `income_qris`.
- Feature test jenis pesanan, QRIS, dan laporan rentang.
- **Mode perbaikan** lewat env `MAINTENANCE_MESSAGE`.

## Redesain Tampilan

Tanggal: 8 Desember 2026. Permintaan pemilik setelah uji coba: tampilan lebih ramah dan tidak didominasi tombol kotak.

### Berubah

- **Tata letak:** sidebar di laptop/tablet mendatar, bottom bar di HP/tablet tegak (≤ 900 px) dengan menu "Lainnya" berbentuk lembar dari bawah. Akun koki hanya melihat Antrean Dapur.
- **Tema biru** menggantikan hijau. Kartu lembut berbayang, tombol tonal/pill, segmented control untuk Di Tempat/Grab dan Harian/Bulanan, tombol ikon untuk aksi kecil (ubah, hapus, naik/turun).
- **Logo & ikon SVG** buatan sendiri (`frontend/assets/icons.js`), tanpa emoji dan tanpa pustaka luar.
- **Halaman kasir:** kotak cari menu, chip kategori bergambar, kartu menu bergambar dengan tombol tambah, keranjang dengan gambar kecil dan stepper jumlah, tombol "Lihat pesanan" melayang di HP.
- Pesanan aktif dari hari sebelumnya diberi label tanggal (mis. "Pesanan 7 Des") agar tidak tertukar dengan nomor hari ini.

### Ditambahkan

- **Foto menu opsional:** ketuk gambar menu di Kelola Menu untuk memilih foto. Foto diperkecil di browser (sisi terpanjang 640 px, WebP/JPEG) lalu disimpan di database (`menu_images`), karena Vercel tidak punya penyimpanan file permanen. Maks. 1 MB, hanya JPG/PNG/WebP (dicek dari isi berkas). API: `GET/PUT/DELETE /api/menu/:id/image`.
- **Gambar bawaan per kategori** bila menu tidak punya foto: Makanan → ayam goreng, Minuman → botol, Snack → kentang goreng. Kolom `categories.icon`; kategori baru ditebak dari namanya dan bisa diubah di Kelola Menu.
- Migrasi `010_menu_images.sql`. Feature test foto (unggah, tolak bukan gambar / > 1 MB / koki, hapus) dan ikon kategori.

## Sprint 4 — Pemasukan, Pengeluaran, Laporan Keuangan

Tanggal: 7 Desember 2026. Cakupan PRD bagian 8: FR-50–FR-56.

### Ditambahkan

- **FR-50** Pemasukan dihitung dari pesanan yang tidak dibatalkan (tidak ada tabel terpisah).
- **FR-51** Tabel `expenses` (migrasi `009_expenses.sql`) dan halaman `/kasir/pengeluaran`: tambah, ubah, hapus. Kategori tetap: Bahan Baku, Operasional, Lainnya (asumsi Q5). Tanggal tidak boleh di masa depan.
- **FR-52** Laporan Harian di `/kasir/laporan`: pemasukan Di Tempat vs Grab, pengeluaran per kategori, laba/rugi bersih, jumlah transaksi, jumlah pesanan batal.
- **FR-53** Laporan Bulanan: tabel per tanggal (hari kosong tetap tampil) dan totalnya. Bulan berjalan dihitung sampai hari ini.
- **FR-54** Panel ringkasan di halaman kasir: pemasukan, pengeluaran, laba/rugi, dan jumlah pesanan hari ini.
- **FR-55** Menu terlaris per periode, dipisah per varian.
- **FR-56** Unduh CSV harian dan bulanan (pemisah `;` + BOM UTF-8 agar langsung rapi di Excel).
- API: `GET/POST /api/expenses`, `PATCH/DELETE /api/expenses/:id`, `GET /api/reports/monthly`, `GET /api/reports/daily/export`, `GET /api/reports/monthly/export`.

### Berubah (tidak kompatibel)

- Struktur JSON `GET /api/reports/daily` diganti: `income`, `income_dine_in`, `income_grab`, `expenses`, `profit`, `total_orders`, `orders_dine_in`, `orders_grab`, `cancelled_orders`, `expenses_by_category`, `top_items`.

## Sprint 3 — Antrean Dapur, Status, Transaksi Grab

Tanggal: 7 Desember 2026. Cakupan PRD bagian 8: FR-15–FR-19, FR-40–FR-45.

### Ditambahkan

- **FR-17** Tombol "↶ Batalkan langkah" di dapur selama 60 detik setelah status diubah (`POST /api/orders/:id/undo`, khusus koki).
- **FR-18** Bagian "Selesai Hari Ini" di dapur dan kasir.
- **FR-19** Bunyi notifikasi pesanan baru (tombol "Nyalakan bunyi" karena browser mewajibkan satu ketukan) dan sorotan kartu "BARU" selama 20 detik.
- **FR-40 / FR-43** Tombol "Pesanan Grab" di halaman kasir: formulir tanpa input uang, metode bayar `grab`.
- **FR-41** Kode Pesanan Grab wajib dan unik (indeks unik di database, tidak membedakan huruf besar/kecil, disimpan huruf besar). Kode ganda ditolak dengan pesan "Kode Pesanan Grab ini sudah pernah dicatat". Kode dari pesanan yang dibatalkan boleh dipakai lagi.
- **FR-42** Label GRAB mencolok di antrean dapur, daftar kasir, riwayat, dan struk.
- **FR-44** Field opsional "Total di aplikasi Grab" bila berbeda dari harga menu (asumsi Q2).
- **FR-45** Filter sumber dan pencarian Kode Grab di riwayat.
- Timestamp `confirmed_at`, `cooking_at`, `done_at`, `cancelled_at`.

### Diperbaiki

- Koki tidak lagi menerima nominal uang (total, bayar, kembalian, harga) dari API pesanan (NFR-04).
- Halaman dapur dan kasir hanya merender ulang bila data berubah, sehingga ketukan tombol tidak hilang di tengah polling.
- Aset statis dikirim dengan `Cache-Control: no-cache` agar tablet selalu memakai versi terbaru setelah deploy.

## Sprint 2 — Input Pesanan, Ubah/Batal, Riwayat, Struk

Tanggal: 7 Desember 2026. Cakupan PRD bagian 8: FR-10–FR-15, FR-20–FR-23.

### Ditambahkan

- **FR-11** Nama pelanggan / nomor meja **opsional** (asumsi Q3). Kolom `order_date` (tanggal WIB) dengan nomor antrean unik per hari, dibagikan di bawah advisory lock sehingga dua kasir bersamaan tidak mendapat nomor sama (migrasi `008_orders_v2.sql`).
- **FR-20** Ubah pesanan selama masih Menunggu (`PUT /api/orders/:id`). Pesanan ditandai "Diubah" di dapur.
- **FR-21** Batal pesanan dengan alasan wajib (`POST /api/orders/:id/cancel`), dialog dengan pilihan alasan cepat. Hanya saat Menunggu (asumsi Q4).
- **FR-22** Halaman `/kasir/riwayat`: cari nomor pesanan (`12` atau `#012`) atau Kode Grab, filter tanggal, sumber, dan status, paginasi.
- **FR-23** Halaman struk `/struk/:id` ukuran 58 mm. Tombol "Cetak Struk" muncul setelah konfirmasi; cetak ulang dari daftar kasir dan riwayat (asumsi Q1).
- Navigasi kasir bersama: Pesanan Baru, Antrean Dapur, Riwayat, Pengeluaran, Laporan, Kelola Menu, Akun.

### Berubah (tidak kompatibel)

- `DELETE /api/orders/:id` diganti `POST /api/orders/:id/cancel` dengan body `{"reason": "..."}`.
- Input pesanan: `payment_method` dan `discount` dihapus. Sumber ditentukan oleh `source` (`dine_in` / `grab`); pesanan Grab wajib `grab_order_id` dan boleh `grab_total`.
- Metode pembayaran di database: `cash`, `non_cash` (data lama), `grab`.

### Pengujian

- Unit test service ditulis ulang untuk aturan baru (68 test).
- Integration + feature test (48 test): nomor antrean bersamaan, reset harian, Kode Grab ganda, ubah/batal hanya saat Menunggu, batalkan langkah, FIFO, pencarian, laporan harian/bulanan, CSV, CRUD pengeluaran, akses per peran untuk semua endpoint baru, skenario UAT 1–7.

## Sprint 1 — Fondasi, Autentikasi, Manajemen Menu

Tanggal: 7 Desember 2026. Cakupan PRD bagian 8: FR-01–FR-06, FR-30–FR-34, seed data.

### Keputusan

- **Hosting (D1): Vercel** untuk tahap uji coba. Aplikasi Go dijalankan sebagai serverless function (`api/index.go`), database PostgreSQL eksternal lewat `DATABASE_URL` (Neon/Supabase).
- **WebSocket dihapus** karena Vercel tidak mendukung koneksi panjang. Penggantinya polling ringan: dapur tiap 2 detik, kasir tiap 3 detik, berhenti saat tab tidak terlihat. Masih memenuhi target NFR-02 (≤ 2 detik untuk dapur).
- **Docker tidak diurus.** File Docker dan job `build-and-push` di CI dibiarkan apa adanya (termasuk masalah nama `dockerfile` vs `Dockerfile`, temuan T1).
- **Frontend (D2):** vanilla JS + HTML tanpa build step, dipecah per halaman, disematkan ke binary dengan `go:embed`.
- **Login (D3):** pakai username. Email tidak dipakai lagi.
- **Diskon (D4):** disembunyikan dari UI kasir. Kolom dan API tetap ada, selalu bernilai 0 dari UI.
- **Sesi (D5):** cookie `HttpOnly` + proteksi CSRF (double-submit, header `X-CSRF-Token`).

### Ditambahkan

- **FR-01** Login dengan username, pesan gagal "Username atau kata sandi salah".
- **FR-02 / FR-03** Halaman per peran: `/kasir`, `/kasir/menu`, `/kasir/akun` (kasir), `/dapur` (kasir & koki). Peran yang salah dialihkan ke halaman utamanya di sisi server. API tetap dijaga RBAC (401/403).
- **FR-04** Tombol Keluar mencabut sesi dan menghapus cookie.
- **FR-05** Sesi tetap login setelah tablet di-reload. Pilihan "Tetap masuk di perangkat ini" (default dicentang): 30 hari; tanpa itu, sesi berakhir saat browser ditutup (maks. 16 jam). Rotasi refresh token dengan jeda 30 detik agar dua tab tidak dianggap pencurian token.
- **FR-06** Halaman Akun: kasir mengganti kata sandi sendiri dan mereset kata sandi akun koki. Semua sesi akun tersebut dicabut setelah kata sandi berubah.
- **FR-30** Tabel `categories` + kelola kategori (tambah, ubah, hapus jika kosong, urutan).
- **FR-31** Kelola menu dan varian dari UI. Varian boleh tanpa harga sendiri (memakai harga menu).
- **FR-32** Sakelar "Tersedia/Habis" untuk menu dan varian. Menu habis tidak tampil di halaman pesanan, tetap tampil di Kelola Menu.
- **FR-33** Hapus menu memakai soft delete (`deleted_at`). Riwayat pesanan tetap utuh. Nama menu yang dihapus bisa dipakai lagi.
- **FR-34** Tombol Naik/Turun untuk urutan kategori dan menu.
- **Seed** contoh menu: Ayam Spicy (Level 1/2/3), Kwetiau Nyemek, Kwetiau Goreng, Es Teh Manis, Es Jeruk, Air Mineral. Hanya dibuat bila tabel kategori dan menu masih kosong. **Harga hanya contoh, wajib dicek pemilik.**
- Migrasi `006_users_username.sql` dan `007_categories_variants.sql`, termasuk pemindahan data dari skema lama.
- Feature test HTTP (`app/app_integration_test.go`): login per peran, redirect halaman, RBAC API, CSRF, refresh/logout, ganti/reset kata sandi, alur kelola menu.

### Ditarik maju dari Sprint 2/3

Agar halaman kasir dan dapur bisa dipakai uji coba:

- Pilihan varian saat memesan, snapshot `variant_name` di `order_items`.
- Kategori sebagai tab di halaman pesanan, catatan per baris.
- Tombol uang cepat (Uang pas, 20.000, 50.000, 100.000).
- Antrean dapur FIFO (pesanan terlama di atas), hanya pesanan aktif, label tombol "Mulai Masak" / "Selesai".
- Format Rupiah `Rp25.000`, nomor pesanan `#001`.

### Diperbaiki

- Koki bisa membatalkan pesanan lewat `PATCH /orders/:id/status` (pending → cancelled). Sekarang hanya pending → cooking → done.
- Zona waktu WIB: `time.Local` dan sesi database diset `Asia/Jakarta`, data zona waktu ikut di-compile (`time/tzdata`).
- Migrasi + seed dijalankan dalam satu transaksi dengan advisory lock, aman bila beberapa instance serverless start bersamaan.
- Pesanan dengan menu nonaktif/terhapus atau tanpa varian wajib ditolak server dengan pesan bahasa Indonesia.
- Pesan error validasi tidak lagi menampilkan teks mentah Gin.

### Dihapus

- Paket `ws/` (WebSocket) dan endpoint `/ws/orders` yang tanpa autentikasi.
- Halaman demo `frontend/index.html`.
- Dependensi `gorilla/websocket`.

### Catatan serah terima

- **Kata sandi seed wajib diganti** lewat halaman Akun sebelum dipakai di kedai.
- Database lama yang di-upgrade: username diambil dari bagian depan email. Akun koki lama (`pemasak@...`) akan bernama **`pemasak`**, bukan `koki`.
- Variabel `SEED_PEMASAK_*` lama masih dibaca sebagai cadangan, tetapi sebaiknya diganti ke `SEED_KOKI_*`.
- Deploy ke Vercel belum diuji langsung (lihat GAP_REPORT bagian 0.6).
