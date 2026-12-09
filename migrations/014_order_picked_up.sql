-- Kasir menandai pesanan selesai yang sudah diserahkan ke pelanggan ("Sudah diambil").
-- Pesanan itu lalu hilang dari daftar "Siap diambil". Status tetap 'done' agar laporan tidak berubah.

ALTER TABLE orders ADD COLUMN IF NOT EXISTS picked_up_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_orders_ready
    ON orders (order_date) WHERE status = 'done' AND picked_up_at IS NULL;
