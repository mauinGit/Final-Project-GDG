-- Jenis pesanan: makan di tempat (wajib nomor meja) atau bawa pulang
-- (nama pelanggan; lewat Grab bila ada kode Grab). Pembayaran: tunai, QRIS, atau Grab.

ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS table_number VARCHAR(10);

ALTER TABLE orders DROP CONSTRAINT IF EXISTS chk_orders_source;
ALTER TABLE orders ADD CONSTRAINT chk_orders_source CHECK (
    (source = 'dine_in' AND grab_order_id IS NULL)
    OR (source = 'takeaway' AND grab_order_id IS NULL AND table_number IS NULL)
    OR (source = 'grab' AND grab_order_id IS NOT NULL AND table_number IS NULL)
);

ALTER TABLE orders DROP CONSTRAINT IF EXISTS chk_orders_payment_method;
ALTER TABLE orders ADD CONSTRAINT chk_orders_payment_method
    CHECK (payment_method IN ('cash', 'qris', 'non_cash', 'grab'));
