# Changelog

Catatan perubahan per sprint, sesuai PRD bagian 0.7.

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
- Deploy ke Vercel belum diuji langsung (lihat GAP_REPORT bagian 0.4).
