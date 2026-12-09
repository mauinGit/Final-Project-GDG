-- Opsi "tanpa nasi" per menu (mis. Ayam Geprek). Kasir mencentang/menghapus centang "Pakai nasi";
-- bila tanpa nasi, harga dipotong no_rice_discount. Pilihan disalin ke order_items.without_rice.

ALTER TABLE menu_items
    ADD COLUMN IF NOT EXISTS rice_optional    BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS no_rice_discount INT NOT NULL DEFAULT 0;

ALTER TABLE menu_items DROP CONSTRAINT IF EXISTS chk_menu_items_no_rice_discount;
ALTER TABLE menu_items
    ADD CONSTRAINT chk_menu_items_no_rice_discount CHECK (no_rice_discount >= 0);

ALTER TABLE order_items
    ADD COLUMN IF NOT EXISTS without_rice BOOLEAN NOT NULL DEFAULT false;
