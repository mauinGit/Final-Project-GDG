-- Ikon kategori (gambar cadangan bila menu tidak punya foto) dan foto menu opsional.
-- Foto disimpan di database karena Vercel tidak punya penyimpanan file permanen.
-- Ukurannya dijaga kecil: browser memperkecil foto (± 480 px) sebelum diunggah.

ALTER TABLE categories
    ADD COLUMN IF NOT EXISTS icon VARCHAR(20) NOT NULL DEFAULT 'makanan';

ALTER TABLE categories DROP CONSTRAINT IF EXISTS chk_categories_icon;
ALTER TABLE categories
    ADD CONSTRAINT chk_categories_icon CHECK (icon IN ('makanan', 'minuman', 'snack'));

UPDATE categories SET icon = 'minuman'
WHERE LOWER(name) ~ '(minum|drink|jus|juice|kopi|coffee|teh|tea|es |susu|soda)';

UPDATE categories SET icon = 'snack'
WHERE LOWER(name) ~ '(snack|camilan|cemilan|gorengan|kentang|jajan|cemil|dessert|pencuci)';

CREATE TABLE IF NOT EXISTS menu_images (
    menu_item_id BIGINT PRIMARY KEY REFERENCES menu_items(id) ON DELETE CASCADE,
    content_type VARCHAR(30) NOT NULL,
    data         BYTEA NOT NULL,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
