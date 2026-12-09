-- Menu asli Kedai Mang Robin (Mie Tek-Tek & Kwetiau sesuai daftar menu kedai; sisanya harga awal
-- yang bisa diubah di Kelola Menu). Menu lama (menu contoh dan menu uji coba) diarsipkan dengan
-- soft delete: hilang dari kasir, tetapi riwayat pesanan tetap utuh.
-- Database baru (belum ada menu) dilewati karena seed yang mengisi menu contoh,
-- dan migrasi tidak berjalan dua kali bila menu kedai sudah ada.

DO $$
DECLARE
    cat_id  BIGINT;
    menu_id BIGINT;
BEGIN
    IF NOT EXISTS (SELECT 1 FROM menu_items WHERE deleted_at IS NULL) THEN
        RETURN;
    END IF;
    IF EXISTS (SELECT 1 FROM categories WHERE deleted_at IS NULL AND LOWER(name) = 'mie tek-tek') THEN
        RETURN;
    END IF;

    UPDATE menu_variants SET deleted_at = now(), updated_at = now() WHERE deleted_at IS NULL;
    UPDATE menu_items    SET deleted_at = now(), updated_at = now() WHERE deleted_at IS NULL;
    UPDATE categories    SET deleted_at = now(), updated_at = now() WHERE deleted_at IS NULL;

    -- Nasi Goreng
    INSERT INTO categories (name, icon, sort_order) VALUES ('Nasi Goreng', 'makanan', 1) RETURNING id INTO cat_id;
    INSERT INTO menu_items (category_id, name, price, sort_order) VALUES
        (cat_id, 'Nasi Goreng Biasa', 12000, 1),
        (cat_id, 'Nasi Goreng Telur', 14000, 2),
        (cat_id, 'Nasi Goreng Sosis', 15000, 3),
        (cat_id, 'Nasi Goreng Ayam Suwir', 16000, 4),
        (cat_id, 'Nasi Goreng Spesial', 18000, 5),
        (cat_id, 'Nasi Goreng Seafood', 25000, 6);

    -- Mie Tek-Tek
    INSERT INTO categories (name, icon, sort_order) VALUES ('Mie Tek-Tek', 'makanan', 2) RETURNING id INTO cat_id;
    INSERT INTO menu_items (category_id, name, price, sort_order) VALUES
        (cat_id, 'Mie Tek-Tek Biasa', 12000, 1),
        (cat_id, 'Mie Tek-Tek Sosis', 13000, 2),
        (cat_id, 'Mie Tek-Tek Bakso', 13000, 3),
        (cat_id, 'Mie Tek-Tek Nugget', 13000, 4),
        (cat_id, 'Mie Tek-Tek Cabe Hijau', 13000, 5),
        (cat_id, 'Mie Tek-Tek Ayam Suwir', 15000, 6),
        (cat_id, 'Mie Tek-Tek Extra Pedas', 15000, 7),
        (cat_id, 'Mie Tek-Tek Chicken', 15000, 8),
        (cat_id, 'Mie Tek-Tek Teri', 15000, 9),
        (cat_id, 'Mie Tek-Tek Spesial', 17000, 10),
        (cat_id, 'Mie Tek-Tek Cumi', 20000, 11),
        (cat_id, 'Mie Tek-Tek Udang', 20000, 12),
        (cat_id, 'Mie Tek-Tek Pete', 20000, 13),
        (cat_id, 'Mie Tek-Tek Tetelan Sapi', 20000, 14),
        (cat_id, 'Mie Tek-Tek Seafood', 25000, 15),
        (cat_id, 'Mie Tek-Tek Daging Sapi', 25000, 16);

    -- Kwetiau
    INSERT INTO categories (name, icon, sort_order) VALUES ('Kwetiau', 'makanan', 3) RETURNING id INTO cat_id;
    INSERT INTO menu_items (category_id, name, price, sort_order) VALUES
        (cat_id, 'Kwetiau Biasa', 12000, 1),
        (cat_id, 'Kwetiau Sosis', 13000, 2),
        (cat_id, 'Kwetiau Bakso', 13000, 3),
        (cat_id, 'Kwetiau Nugget', 13000, 4),
        (cat_id, 'Kwetiau Cabe Hijau', 13000, 5),
        (cat_id, 'Kwetiau Ayam Suwir', 15000, 6),
        (cat_id, 'Kwetiau Extra Pedas', 15000, 7),
        (cat_id, 'Kwetiau Chicken', 15000, 8),
        (cat_id, 'Kwetiau Teri', 15000, 9),
        (cat_id, 'Kwetiau Spesial', 17000, 10),
        (cat_id, 'Kwetiau Cumi', 20000, 11),
        (cat_id, 'Kwetiau Udang', 20000, 12),
        (cat_id, 'Kwetiau Pete', 20000, 13),
        (cat_id, 'Kwetiau Tetelan Sapi', 25000, 14),
        (cat_id, 'Kwetiau Seafood', 25000, 15),
        (cat_id, 'Kwetiau Daging Sapi', 25000, 16);

    -- Ayam
    INSERT INTO categories (name, icon, sort_order) VALUES ('Ayam', 'makanan', 4) RETURNING id INTO cat_id;
    INSERT INTO menu_items (category_id, name, price, sort_order, rice_optional, no_rice_discount)
        VALUES (cat_id, 'Ayam Goreng', 15000, 1, true, 3000) RETURNING id INTO menu_id;
    INSERT INTO menu_items (category_id, name, price, sort_order, rice_optional, no_rice_discount)
        VALUES (cat_id, 'Ayam Geprek', 15000, 2, true, 3000) RETURNING id INTO menu_id;
    INSERT INTO menu_variants (menu_item_id, name, sort_order) VALUES (menu_id, 'Level 1', 1), (menu_id, 'Level 2', 2), (menu_id, 'Level 3', 3);
    INSERT INTO menu_items (category_id, name, price, sort_order, rice_optional, no_rice_discount)
        VALUES (cat_id, 'Ayam Spicy', 15000, 3, true, 3000) RETURNING id INTO menu_id;
    INSERT INTO menu_variants (menu_item_id, name, sort_order) VALUES (menu_id, 'Level 1', 1), (menu_id, 'Level 2', 2), (menu_id, 'Level 3', 3);

    -- Jajanan
    INSERT INTO categories (name, icon, sort_order) VALUES ('Jajanan', 'snack', 5) RETURNING id INTO cat_id;
    INSERT INTO menu_items (category_id, name, price, sort_order) VALUES
        (cat_id, 'Lumpia Basah Telur', 10000, 1),
        (cat_id, 'Lumpia Basah Sosis Bakso', 13000, 2),
        (cat_id, 'Lumpia Basah Komplit', 15000, 3),
        (cat_id, 'Ceker Balado', 8000, 4),
        (cat_id, 'Ceker Balado + Nasi', 10000, 5),
        (cat_id, 'Cilok Kuah', 10000, 6),
        (cat_id, 'Seblak Prasmanan', 10000, 7);

    -- Minuman
    INSERT INTO categories (name, icon, sort_order) VALUES ('Minuman', 'minuman', 6) RETURNING id INTO cat_id;
    INSERT INTO menu_items (category_id, name, price, sort_order) VALUES
        (cat_id, 'Air Es', 3000, 1),
        (cat_id, 'Teh Hangat', 3000, 2),
        (cat_id, 'Es Teh Manis', 4000, 3),
        (cat_id, 'Es Stroberi Ceria', 4000, 4),
        (cat_id, 'Es Jeruk', 6000, 5),
        (cat_id, 'Es Susu Stroberi Ceria', 7000, 6),
        (cat_id, 'Susu Soda Melon', 10000, 7),
        (cat_id, 'Susu Soda Stroberi', 10000, 8),
        (cat_id, 'Susu Soda Orange', 10000, 9);
END $$;
