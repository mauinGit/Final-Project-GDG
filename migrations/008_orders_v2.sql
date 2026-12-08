-- Pesanan versi 2 (Sprint 2 & 3):
-- tanggal pesanan WIB + nomor unik per hari (FR-11), nama opsional (FR-11),
-- sumber Di Tempat / Grab + kode Grab unik (FR-40–FR-45), alasan batal (FR-21),
-- tanda "Diubah" (FR-20), kasir pembuat, dan waktu setiap perubahan status.

ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS order_date    DATE,
    ADD COLUMN IF NOT EXISTS source        VARCHAR(10) NOT NULL DEFAULT 'dine_in',
    ADD COLUMN IF NOT EXISTS grab_order_id VARCHAR(50),
    ADD COLUMN IF NOT EXISTS cancel_reason VARCHAR(200),
    ADD COLUMN IF NOT EXISTS is_edited     BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS cashier_id    BIGINT REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS confirmed_at  TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS cooking_at    TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS done_at       TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS cancelled_at  TIMESTAMPTZ;

-- Isi data lama: tanggal mengikuti jam WIB, waktu konfirmasi = waktu dibuat.
UPDATE orders SET order_date = (created_at AT TIME ZONE 'Asia/Jakarta')::date WHERE order_date IS NULL;
UPDATE orders SET confirmed_at = created_at WHERE confirmed_at IS NULL;
UPDATE orders SET cancelled_at = updated_at WHERE status = 'cancelled' AND cancelled_at IS NULL;
UPDATE orders SET done_at = updated_at WHERE status = 'done' AND done_at IS NULL;

ALTER TABLE orders
    ALTER COLUMN order_date SET DEFAULT ((now() AT TIME ZONE 'Asia/Jakarta')::date),
    ALTER COLUMN order_date SET NOT NULL,
    ALTER COLUMN confirmed_at SET DEFAULT now(),
    ALTER COLUMN customer_name DROP NOT NULL;

UPDATE orders SET customer_name = NULL WHERE customer_name = '';

-- Nomor lama dihitung COUNT(*)+1 tanpa kunci, jadi bisa kembar.
-- Nomori ulang hanya tanggal yang punya nomor kembar, sesuai urutan masuk.
UPDATE orders o SET queue_number = r.rn
FROM (
    SELECT id, ROW_NUMBER() OVER (PARTITION BY order_date ORDER BY created_at, id) AS rn
    FROM orders
    WHERE order_date IN (
        SELECT order_date FROM orders GROUP BY order_date, queue_number HAVING COUNT(*) > 1
    )
) r
WHERE o.id = r.id;

CREATE UNIQUE INDEX IF NOT EXISTS idx_orders_date_queue ON orders (order_date, queue_number);
CREATE INDEX IF NOT EXISTS idx_orders_date_status ON orders (order_date, status);

-- Kode Grab unik (tanpa peduli huruf besar-kecil) di antara pesanan yang tidak batal.
-- Pesanan Grab yang dibatalkan karena salah input boleh dicatat ulang dengan kode yang sama.
CREATE UNIQUE INDEX IF NOT EXISTS idx_orders_grab_order_id
    ON orders (UPPER(grab_order_id))
    WHERE grab_order_id IS NOT NULL AND status <> 'cancelled';

ALTER TABLE orders DROP CONSTRAINT IF EXISTS chk_orders_source;
ALTER TABLE orders ADD CONSTRAINT chk_orders_source CHECK (
    (source = 'dine_in' AND grab_order_id IS NULL)
    OR (source = 'grab' AND grab_order_id IS NOT NULL)
);

ALTER TABLE orders DROP CONSTRAINT IF EXISTS chk_orders_payment_method;
ALTER TABLE orders ADD CONSTRAINT chk_orders_payment_method
    CHECK (payment_method IN ('cash', 'non_cash', 'grab'));

-- Total pesanan Grab boleh disesuaikan kasir dengan nilai di aplikasi Grab (FR-44).
ALTER TABLE orders DROP CONSTRAINT IF EXISTS chk_orders_money;
ALTER TABLE orders ADD CONSTRAINT chk_orders_money CHECK (
    subtotal >= 0
    AND discount >= 0
    AND discount <= subtotal
    AND total >= 0
    AND (source = 'grab' OR total = subtotal - discount)
);
