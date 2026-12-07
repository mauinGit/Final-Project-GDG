# PRD — Sistem Informasi Kasir dan Manajemen Pesanan Kedai Mang Robin Indralaya

> Dokumen ini adalah acuan pembangunan sistem untuk Claude Code.
> Sumber: laporan MPSI Kelompok 4 "Analisis Peran Sistem Informasi Kasir dan Manajemen Pesanan pada Kedai Mang Robin Indralaya" (Bab I–IV).
> Jika ada yang bertentangan antara kode yang sudah ada dan dokumen ini, **dokumen ini yang menjadi acuan**, kecuali pada pilihan teknologi (lihat bagian 9).

---

## 0. Instruksi untuk Claude Code (baca dulu)

Repository ini **mungkin sudah berisi sebagian sistem**. Jangan membangun ulang dari nol tanpa memeriksa dulu.

1. **Audit dulu.** Baca seluruh struktur project: stack, routing, model/tabel, migrasi, halaman, dan fitur yang sudah jalan.
2. **Buat laporan gap** di file `docs/GAP_REPORT.md` berisi tabel: ID kebutuhan (FR-xx / NFR-xx di dokumen ini) → status (`Sudah`, `Sebagian`, `Belum`) → lokasi file → catatan. Tunjukkan laporan ini ke user sebelum mengubah banyak hal.
3. **Ikuti stack yang sudah ada.** Jika project belum punya stack, pakai rekomendasi di bagian 9.
4. **Kerjakan per sprint** sesuai urutan di bagian 8. Selesaikan satu sprint sampai memenuhi Definition of Done (bagian 11) sebelum lanjut.
5. **Jangan menambah fitur di luar lingkup** (bagian 3.2), misalnya QRIS, integrasi API Grab, atau stok bahan baku.
6. Seluruh teks antarmuka memakai **Bahasa Indonesia** yang sederhana.
7. Setelah tiap sprint, perbarui `docs/GAP_REPORT.md` dan `docs/CHANGELOG.md`.

---

## 1. Ringkasan Produk

Sistem kasir (Point of Sale) berbasis web untuk Kedai Mang Robin Indralaya. Sistem menggantikan pencatatan pesanan di kertas, meneruskan pesanan dari kasir ke dapur secara real-time, mencatat pesanan Grab secara terpisah, serta merekap pemasukan, pengeluaran, dan laba/rugi secara otomatis.

Pengguna utama adalah pemilik kedai yang **belum pernah memakai sistem terkomputerisasi**, sehingga kesederhanaan tampilan adalah prioritas utama.

## 2. Latar Belakang Masalah

| No | Masalah saat ini | Dampak |
|---|---|---|
| P1 | Pesanan dicatat di kertas (nama, menu, jumlah, level pedas, permintaan khusus) | Salah tulis, salah baca, pesanan terlewat |
| P2 | Kasir mengantar kertas pesanan ke dapur, bolak-balik | Lambat, kasir meninggalkan meja |
| P3 | Tidak ada antrean pesanan terstruktur | Urutan penyajian salah |
| P4 | Pesanan Grab dicatat bercampur dengan pesanan di tempat | Sulit dibedakan dan dicocokkan saat rekap |
| P5 | Pemasukan dan pengeluaran direkap manual | Kondisi keuangan harian tidak diketahui cepat dan akurat |
| P6 | Pemilik belum terbiasa dengan komputer | Sistem harus sangat mudah dipelajari |

## 3. Tujuan dan Lingkup

### 3.1 Tujuan
- **T1.** Antarmuka sederhana yang bisa dipakai pemilik tanpa pelatihan panjang.
- **T2.** Pesanan dan status pesanan diteruskan kasir ↔ dapur secara real-time untuk mengurangi kesalahan pesanan dan urutan penyajian.
- **T3.** Pesanan Grab tercatat terpisah dan bisa ditelusuri dengan Kode Pesanan Grab.
- **T4.** Laporan pemasukan, pengeluaran, dan laba/rugi harian dan bulanan dibuat otomatis.

### 3.2 Di luar lingkup (JANGAN dibangun)
- Integrasi langsung dengan aplikasi atau API Grab. Pesanan Grab diinput manual oleh kasir.
- Pembayaran digital (QRIS, payment gateway).
- Manajemen stok bahan baku.
- Aplikasi mobile native. Sistem cukup berbasis web dan diakses lewat browser.
- Akun untuk pelanggan atau pemesanan mandiri oleh pelanggan.

## 4. Pengguna dan Peran (RBAC)

Sistem hanya memiliki **dua peran**.

| Peran | Siapa | Perangkat | Hak akses |
|---|---|---|---|
| **Kasir** | Pemilik kedai (sekaligus kasir). Akun ini juga berfungsi sebagai akun admin yang diserahterimakan. | Laptop/PC kasir atau tablet, printer thermal 58 mm | Input pesanan, input pesanan Grab, cetak struk, lihat status pesanan, kelola menu, input pengeluaran, lihat laporan keuangan |
| **Koki** | Juru masak di dapur | Tablet Android 11 inci di dudukan dapur | Lihat antrean pesanan, ubah status pesanan |

Aturan akses:
- Koki **tidak boleh** membuka halaman kasir, menu, pengeluaran, atau laporan.
- Kasir boleh melihat antrean dapur (read-only) untuk memantau status, tetapi status hanya diubah oleh Koki.
- Halaman yang tidak sesuai peran dikembalikan ke halaman utama peran tersebut, bukan menampilkan error teknis.

Sasaran tidak langsung: **pelanggan** mendapat layanan lebih cepat dan minim salah pesanan. Pelanggan tidak memakai sistem.

## 5. Kebutuhan Fungsional

Prioritas: **M** = Must (wajib untuk serah terima), **S** = Should, **C** = Could.

### Modul 1 — Autentikasi dan Hak Akses

| ID | Kebutuhan | Prioritas |
|---|---|---|
| FR-01 | Halaman login dengan username dan kata sandi untuk setiap pengguna | M |
| FR-02 | Setelah login, pengguna diarahkan ke halaman sesuai peran: Kasir → halaman Pesanan Baru, Koki → halaman Antrean Dapur | M |
| FR-03 | RBAC: setiap rute dibatasi sesuai peran (lihat bagian 4) | M |
| FR-04 | Tombol keluar (logout) yang jelas | M |
| FR-05 | Sesi Koki di tablet dapur tetap login dalam waktu lama (remember me) agar tidak perlu login berulang selama jam operasional | S |
| FR-06 | Kasir dapat mengganti kata sandinya sendiri dan mengatur ulang kata sandi akun Koki | S |

### Modul 2 — Manajemen Pesanan dan Integrasi Dapur

| ID | Kebutuhan | Prioritas |
|---|---|---|
| FR-10 | Kasir membuat pesanan baru: memilih menu dari tampilan kartu/tombol besar per kategori, mengatur jumlah, dan menambah catatan permintaan khusus per item (misalnya "tanpa sayur", "bagian paha") | M |
| FR-11 | Setiap pesanan memiliki nama pelanggan atau nomor meja (teks bebas, opsional) dan nomor pesanan otomatis yang di-reset setiap hari (misalnya `#001`, `#002`) | M |
| FR-12 | Menu mendukung **kategori** dan **varian**. Contoh: Ayam Spicy Level 1/2/3, Kwetiau Nyemek, Kwetiau Goreng. Varian bisa memiliki harga sendiri. | M |
| FR-13 | Ringkasan pesanan menampilkan daftar item, subtotal, dan total secara otomatis | M |
| FR-14 | Pembayaran tunai: kasir mengisi uang diterima, sistem menghitung kembalian. Tersedia tombol nominal cepat (uang pas, 20.000, 50.000, 100.000). | M |
| FR-15 | Saat kasir menekan **Konfirmasi**, pesanan tersimpan dengan status **Menunggu** dan otomatis muncul di antrean dapur sesuai urutan masuk | M |
| FR-16 | Antrean dapur menampilkan pesanan urut dari yang paling lama (FIFO), lengkap dengan nomor pesanan, sumber (Di Tempat / Grab), jam masuk, item, varian, jumlah, dan catatan khusus yang ditonjolkan | M |
| FR-17 | Koki mengubah status: **Menunggu → Sedang Dimasak → Selesai**, masing-masing dengan satu tombol besar. Status tidak bisa dilompati atau dimundurkan, kecuali tombol "Batalkan langkah" sesaat setelah salah tekan. | M |
| FR-18 | Perubahan status langsung terlihat di layar Kasir (lihat NFR-02) | M |
| FR-19 | Pesanan baru di dapur memberi tanda yang mudah disadari: bunyi notifikasi dan sorotan kartu baru | S |
| FR-20 | Kasir dapat **mengubah** pesanan (tambah/kurangi item, ubah catatan) selama status masih Menunggu. Perubahan langsung terlihat di dapur dan ditandai "Diubah". | S |
| FR-21 | Kasir dapat **membatalkan** pesanan dengan alasan singkat. Pesanan batal hilang dari antrean dapur dan tidak dihitung sebagai pemasukan. | S |
| FR-22 | Riwayat pesanan hari ini dan pencarian berdasarkan tanggal, nomor pesanan, atau Kode Pesanan Grab | S |
| FR-23 | **Cetak struk** ke printer thermal 58 mm: nama kedai, nomor pesanan, tanggal-jam, sumber, item × jumlah × harga, total, uang diterima, kembalian. Tersedia juga cetak ulang struk. | M |

### Modul 3 — Manajemen Menu

| ID | Kebutuhan | Prioritas |
|---|---|---|
| FR-30 | Kasir dapat menambah, mengubah, dan menghapus **kategori** menu | M |
| FR-31 | Kasir dapat menambah, mengubah, dan menghapus **item menu** (nama, kategori, harga, varian) | M |
| FR-32 | Kasir dapat **menonaktifkan sementara** item atau varian (misalnya stok habis) dengan satu sakelar. Item nonaktif tidak bisa dipilih di halaman pesanan, tetapi tetap tersimpan. | M |
| FR-33 | Menghapus menu yang sudah pernah dipesan tidak boleh merusak riwayat transaksi. Gunakan soft delete, dan simpan nama serta harga item pada saat transaksi di baris pesanan. | M |
| FR-34 | Mengatur urutan tampil menu/kategori di halaman pesanan | C |

### Modul 4 — Transaksi Khusus Grab

| ID | Kebutuhan | Prioritas |
|---|---|---|
| FR-40 | Formulir pesanan Grab yang terpisah dari pesanan di tempat, dibuka dengan tombol "Pesanan Grab" | M |
| FR-41 | Field **Kode Pesanan Grab** (Grab Order ID) wajib diisi dan unik. Sistem menolak kode yang sudah pernah dipakai. | M |
| FR-42 | Pesanan Grab masuk ke antrean dapur dengan label **GRAB** yang mencolok dan mengikuti alur status yang sama | M |
| FR-43 | Pesanan Grab tidak memakai input uang tunai. Metode pembayaran dicatat sebagai "Grab". | M |
| FR-44 | Total pesanan Grab dihitung dari harga menu. Kasir bisa mengubah total jika nilai di aplikasi Grab berbeda (lihat pertanyaan terbuka Q2). | S |
| FR-45 | Laporan dan riwayat bisa difilter berdasarkan sumber (Di Tempat / Grab), dan pesanan bisa dicari dengan Kode Pesanan Grab | M |

### Modul 5 — Laporan Keuangan

| ID | Kebutuhan | Prioritas |
|---|---|---|
| FR-50 | Setiap pesanan yang dikonfirmasi dan tidak dibatalkan otomatis tercatat sebagai **pemasukan** | M |
| FR-51 | Kasir mencatat **pengeluaran**: tanggal, kategori (Bahan Baku, Operasional, Lainnya), keterangan, dan nominal. Data pengeluaran bisa diubah dan dihapus. | M |
| FR-52 | **Rekap harian**: total pemasukan (dipisah Di Tempat dan Grab), total pengeluaran, laba/rugi bersih, dan jumlah transaksi | M |
| FR-53 | **Rekap bulanan**: ringkasan per hari dalam satu bulan beserta totalnya | M |
| FR-54 | Ringkasan di halaman utama Kasir: pemasukan hari ini, pengeluaran hari ini, laba/rugi hari ini, jumlah pesanan | S |
| FR-55 | Menu terlaris pada periode yang dipilih | C |
| FR-56 | Ekspor laporan ke PDF atau Excel/CSV | C |

## 6. Kebutuhan Non-Fungsional

| ID | Parameter | Spesifikasi |
|---|---|---|
| NFR-01 | Usability | Tombol besar (minimal 48 px tinggi area sentuh), kontras warna tinggi, ukuran huruf mudah dibaca. Alur transaksi selesai dalam **maksimal 2–3 klik** setelah item dipilih. Hindari istilah teknis. |
| NFR-02 | Performance | Pesanan dan pembaruan status sampai dari kasir ke dapur (dan sebaliknya) dengan **jeda < 2 detik** |
| NFR-03 | Reliability | Berjalan di hosting berbayar. Basis data dicadangkan secara berkala (minimal harian). Jika koneksi terputus, tampilkan pesan yang jelas, dan pesanan yang gagal terkirim tidak boleh hilang diam-diam. Kedai bisa beralih ke hotspot ponsel. |
| NFR-04 | Security | Semua halaman wajib login. Kata sandi di-hash (bcrypt/argon2). Akses dibatasi sesuai peran di sisi server, bukan hanya disembunyikan di tampilan. Proteksi CSRF dan validasi input di server. |
| NFR-05 | Compatibility | Responsif. Diuji di tablet Android 11 inci (Chrome), laptop/PC (Chrome/Edge), dan layar ponsel untuk pengecekan. |
| NFR-06 | Lokalisasi | Bahasa Indonesia, format Rupiah `Rp25.000`, zona waktu **Asia/Jakarta (WIB)** |
| NFR-07 | Volume | Puluhan hingga ratusan transaksi per hari. Data terus bertambah, jadi pasang indeks pada kolom tanggal, status, dan kode Grab. |

## 7. User Story dan Acceptance Criteria

### Kasir
- **US-01** Sebagai kasir, saya ingin login dengan akun saya agar hanya saya yang bisa membuka menu kasir.
  - AC: login benar → masuk halaman Pesanan Baru. Login salah → pesan "Username atau kata sandi salah". Akun Koki tidak bisa membuka `/kasir/*`.
- **US-02** Sebagai kasir, saya ingin memilih menu, varian, dan jumlah dengan sentuhan cepat agar pesanan tercatat tanpa menulis di kertas.
  - AC: menu tampil per kategori sebagai kartu besar. Memilih item yang punya varian memunculkan pilihan varian. Total terhitung otomatis. Item nonaktif tidak bisa dipilih.
- **US-03** Sebagai kasir, saya ingin menambahkan catatan khusus per item agar koki tahu permintaan pelanggan.
  - AC: catatan tersimpan dan tampil di antrean dapur dengan penanda yang jelas.
- **US-04** Sebagai kasir, saya ingin pesanan langsung sampai ke dapur setelah dikonfirmasi agar saya tidak perlu ke dapur.
  - AC: setelah Konfirmasi, pesanan muncul di tablet dapur dalam < 2 detik dengan status Menunggu, di urutan paling bawah antrean.
- **US-05** Sebagai kasir, saya ingin melihat status setiap pesanan agar tahu pesanan mana yang siap diantar.
  - AC: daftar pesanan aktif menampilkan status terkini dengan warna berbeda (Menunggu / Sedang Dimasak / Selesai) dan berubah otomatis tanpa reload.
- **US-06** Sebagai kasir, saya ingin mencetak struk agar pelanggan mendapat bukti pembayaran.
  - AC: struk tercetak rapi pada kertas 58 mm sesuai FR-23. Cetak ulang tersedia dari riwayat.
- **US-07** Sebagai kasir, saya ingin mencatat pesanan Grab dengan kode pesanannya agar mudah dicocokkan saat rekap.
  - AC: kode wajib dan unik. Pesanan berlabel GRAB di dapur. Pesanan bisa dicari dengan kode di riwayat dan laporan.
- **US-08** Sebagai kasir, saya ingin mengelola menu dan menandai menu habis agar daftar menu selalu sesuai.
  - AC: tambah, ubah, hapus, dan nonaktifkan berjalan sesuai FR-30 s.d. FR-33. Riwayat transaksi lama tidak berubah.
- **US-09** Sebagai kasir, saya ingin mencatat pengeluaran harian agar laba/rugi bisa dihitung.
  - AC: pengeluaran tersimpan dan langsung memengaruhi rekap hari itu.
- **US-10** Sebagai kasir, saya ingin melihat rekap harian dan bulanan agar tahu kondisi keuangan kedai.
  - AC: angka rekap sama dengan penjumlahan manual dari transaksi dan pengeluaran pada periode itu. Pesanan batal tidak ikut dihitung.

### Koki
- **US-11** Sebagai koki, saya ingin melihat antrean pesanan sesuai urutan masuk agar penyajian tidak tertukar.
  - AC: antrean urut FIFO, menampilkan detail lengkap, dan pesanan baru muncul otomatis disertai bunyi.
- **US-12** Sebagai koki, saya ingin mengubah status pesanan dengan satu sentuhan agar kasir tahu progres masakan.
  - AC: tombol "Mulai Masak" lalu "Selesai". Perubahan terlihat di kasir dalam < 2 detik. Pesanan Selesai pindah dari antrean utama ke bagian "Selesai hari ini".

## 8. Rencana Rilis (mengikuti Sprint di laporan)

Setiap sprint berdurasi 1 minggu (5 hari kerja). Lakukan sesuai urutan berikut.

| Sprint | Sprint goal | Kebutuhan |
|---|---|---|
| **Sprint 1** (15–21 Okt 2026) | Login, hak akses, dan manajemen data menu | FR-01–FR-06, FR-30–FR-34, seed akun dan contoh menu |
| **Sprint 2** (22–28 Okt 2026) | Input pesanan, kategori/varian menu, dan cetak struk | FR-10–FR-14, FR-15 (simpan pesanan), FR-20–FR-23 |
| **Sprint 3** (29 Okt–4 Nov 2026) | Antrean dapur real-time, status pesanan, dan transaksi Grab | FR-15–FR-19 (real-time), FR-40–FR-45 |
| **Sprint 4** (5–11 Nov 2026) | Pemasukan, pengeluaran, dan rekap laporan keuangan | FR-50–FR-56 |
| **Pengujian** (12–20 Nov 2026) | Uji blackbox menyeluruh dan perbaikan bug | Seluruh AC di bagian 7 dan NFR |
| **Deploy dan UAT** (23–30 Nov 2026) | Deployment ke Hostinger, uji di perangkat kedai, UAT bersama pemilik | NFR-03, NFR-05 |

## 9. Rekomendasi Teknis

> Gunakan stack yang sudah ada di repository. Bagian ini hanya dipakai jika belum ada stack, atau untuk keputusan yang belum diambil.

**Kendala hosting.** Laporan menganggarkan **Hostinger Premium Web Hosting (48 bulan)**. Paket ini adalah shared hosting berbasis PHP + MySQL, dan biasanya tidak bisa menjalankan proses Node.js atau server WebSocket yang terus hidup. Pilih teknologi yang berjalan di lingkungan itu. Cek ulang fitur paket sebelum deploy.

| Lapisan | Rekomendasi | Alasan |
|---|---|---|
| Backend | Laravel 11/12 (PHP 8.2+) | Berjalan di shared hosting; auth, middleware peran, dan migrasi sudah tersedia |
| Frontend | Blade + Livewire 3 (atau Alpine.js) + Tailwind CSS | Interaktif tanpa build SPA yang rumit; mudah membuat tombol besar dan responsif |
| Basis data | MySQL/MariaDB | Tersedia di hosting |
| Real-time | **Polling ringan setiap 1–2 detik** (`wire:poll.1500ms` atau `fetch` ke endpoint JSON yang hanya mengembalikan pesanan yang berubah sejak timestamp terakhir) | Memenuhi NFR-02 (< 2 detik) tanpa server WebSocket. Jika hosting mendukung, boleh diganti dengan Pusher/Laravel Reverb. |
| Cetak struk | Halaman struk khusus dengan CSS `@page { size: 58mm auto; margin: 0 }` lalu `window.print()` | Tanpa driver khusus. Jika mencetak dari Android ke printer Bluetooth, gunakan aplikasi seperti RawBT. |
| Backup | Backup otomatis harian dari panel hosting dan/atau cron `mysqldump` | NFR-03 |

**Desain antarmuka.**
- Halaman kasir terdiri atas dua kolom: daftar menu (kiri) dan keranjang/ringkasan (kanan). Pada layar kecil, keranjang ditaruh di bawah.
- Halaman dapur berupa kartu pesanan besar dalam bentuk grid, dengan warna status: Menunggu = kuning, Sedang Dimasak = biru, Selesai = hijau. Label GRAB berwarna hijau tua yang mencolok.
- Gunakan font besar dan ikon dengan label teks. Jangan hanya mengandalkan ikon.

## 10. Model Data (acuan awal)

```
users            id, name, username (unik), password (hash), role [kasir|koki], timestamps
categories       id, name, sort_order, timestamps, deleted_at
menus            id, category_id, name, price, is_active, sort_order, timestamps, deleted_at
menu_variants    id, menu_id, name, price (nullable → pakai harga menu), is_active, timestamps, deleted_at
orders           id, order_number (reset harian), order_date, source [dine_in|grab],
                 grab_order_id (unik, nullable), customer_label (nama/meja, nullable),
                 status [menunggu|dimasak|selesai|batal], cancel_reason (nullable),
                 subtotal, total, payment_method [tunai|grab], amount_paid (nullable), change_amount (nullable),
                 is_edited (bool), cashier_id → users,
                 confirmed_at, cooking_at, done_at, cancelled_at, timestamps
order_items      id, order_id, menu_id (nullable), variant_id (nullable),
                 menu_name_snapshot, variant_name_snapshot, unit_price_snapshot, qty, note, line_total
expenses         id, expense_date, category [bahan_baku|operasional|lainnya], description, amount, user_id, timestamps
```

Catatan:
- Pemasukan **tidak disimpan di tabel terpisah**. Pemasukan dihitung dari `orders` yang statusnya bukan `batal`, agar tidak ada data ganda.
- Indeks: `orders(order_date, status)`, `orders(grab_order_id)`, `expenses(expense_date)`.
- Data seed: 1 akun Kasir, 1 akun Koki, dan contoh kategori/menu (Ayam Spicy Level 1–3, Kwetiau Nyemek, Kwetiau Goreng, minuman). Kata sandi seed wajib diganti saat serah terima.

## 11. Definition of Done

Sebuah fitur dianggap selesai jika:
1. Semua acceptance criteria pada user story terkait terpenuhi.
2. Lolos uji di tablet (Chrome Android) dan laptop/PC.
3. Pembatasan peran diuji: peran yang salah tidak bisa mengakses rute tersebut.
4. Ada feature test otomatis untuk alur utama (login per peran, buat pesanan, ubah status, pesanan Grab dengan kode duplikat ditolak, perhitungan rekap).
5. Tidak ada error di console browser maupun log server pada alur normal.
6. Teks antarmuka berbahasa Indonesia dan format Rupiah benar.
7. Sudah di-merge ke branch utama dan tercatat di `docs/CHANGELOG.md`.

## 12. Skenario Uji Kunci (untuk UAT)

1. Kasir membuat pesanan 3 item (salah satunya Ayam Spicy Level 2 dengan catatan "tanpa sayur"), bayar Rp50.000 → kembalian benar → struk tercetak → pesanan muncul di dapur < 2 detik.
2. Koki menekan Mulai Masak lalu Selesai → status di kasir ikut berubah tanpa reload.
3. Kasir input pesanan Grab dengan kode `GF-123` → berlabel GRAB di dapur. Input ulang `GF-123` → ditolak.
4. Kasir menonaktifkan "Kwetiau Goreng" → menu tidak bisa dipilih → aktifkan kembali → bisa dipilih lagi.
5. Kasir mencatat pengeluaran bahan baku Rp200.000 → rekap harian menunjukkan laba/rugi = pemasukan − 200.000.
6. Kasir membatalkan satu pesanan → pesanan hilang dari dapur dan tidak dihitung di rekap.
7. Koki mencoba membuka URL laporan → dialihkan ke antrean dapur.
8. Koneksi internet diputus lalu disambung kembali → aplikasi menampilkan pesan, lalu pulih tanpa kehilangan pesanan yang sudah dikonfirmasi.

## 13. Pertanyaan Terbuka (konfirmasi ke pemilik / tim)

- **Q1.** Kasir memakai perangkat apa: laptop, PC, atau tablet kedua? Printer thermal tersambung lewat USB atau Bluetooth? Jawabannya menentukan cara cetak struk.
- **Q2.** Apakah harga menu di Grab sama dengan harga di kedai? Jika berbeda, apakah yang dicatat sebagai pemasukan adalah harga Grab atau nilai yang diterima kedai setelah potongan?
- **Q3.** Apakah perlu nomor meja, atau cukup nama pelanggan?
- **Q4.** Apakah pesanan yang sudah Sedang Dimasak masih boleh diubah atau dibatalkan?
- **Q5.** Apakah kategori pengeluaran perlu ditambah, misalnya gas, listrik, atau gaji?

## 14. Ukuran Keberhasilan

- Pemilik bisa menyelesaikan satu transaksi tanpa bantuan setelah satu sesi pelatihan.
- Tidak ada lagi pesanan yang dicatat di kertas selama jam operasional.
- Pesanan sampai ke dapur dalam < 2 detik pada koneksi kedai.
- Rekap harian tersedia setiap saat tanpa menghitung manual, dan angkanya cocok dengan uang di laci.
