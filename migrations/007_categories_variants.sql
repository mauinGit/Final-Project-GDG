-- Kategori sebagai tabel sendiri (FR-30), varian menu (FR-12),
-- nonaktif sementara (FR-32), soft delete (FR-33), dan urutan tampil (FR-34).

CREATE TABLE IF NOT EXISTS categories (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(50) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_categories_name_lower
    ON categories (LOWER(name)) WHERE deleted_at IS NULL;

-- Pindahkan kategori teks lama menjadi baris kategori.
INSERT INTO categories (name, sort_order)
SELECT MIN(category), ROW_NUMBER() OVER (ORDER BY MIN(id))
FROM menu_items
GROUP BY LOWER(category);

ALTER TABLE menu_items
    ADD COLUMN IF NOT EXISTS category_id BIGINT REFERENCES categories(id),
    ADD COLUMN IF NOT EXISTS is_active   BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS sort_order  INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS deleted_at  TIMESTAMPTZ;

UPDATE menu_items m SET category_id = c.id
FROM categories c
WHERE LOWER(c.name) = LOWER(m.category);

UPDATE menu_items m SET sort_order = s.rn
FROM (
    SELECT id, ROW_NUMBER() OVER (PARTITION BY category_id ORDER BY name) AS rn
    FROM menu_items
) s
WHERE s.id = m.id;

ALTER TABLE menu_items ALTER COLUMN category_id SET NOT NULL;

DROP INDEX IF EXISTS idx_menu_items_category;
ALTER TABLE menu_items DROP COLUMN IF EXISTS category;

-- Nama menu unik hanya di antara menu yang belum dihapus.
DROP INDEX IF EXISTS idx_menu_items_name_lower;
CREATE UNIQUE INDEX IF NOT EXISTS idx_menu_items_name_lower_active
    ON menu_items (LOWER(name)) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_menu_items_category_id ON menu_items (category_id);

CREATE TABLE IF NOT EXISTS menu_variants (
    id           BIGSERIAL PRIMARY KEY,
    menu_item_id BIGINT NOT NULL REFERENCES menu_items(id),
    name         VARCHAR(50) NOT NULL,
    price        INT,  -- NULL berarti mengikuti harga menu
    is_active    BOOLEAN NOT NULL DEFAULT true,
    sort_order   INT NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at   TIMESTAMPTZ,
    CONSTRAINT chk_menu_variants_price CHECK (price IS NULL OR price >= 0)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_menu_variants_name_lower_active
    ON menu_variants (menu_item_id, LOWER(name)) WHERE deleted_at IS NULL;

-- Varian yang dipesan disimpan beserta salinan namanya.
ALTER TABLE order_items
    ADD COLUMN IF NOT EXISTS variant_id   BIGINT REFERENCES menu_variants(id),
    ADD COLUMN IF NOT EXISTS variant_name VARCHAR(50);
