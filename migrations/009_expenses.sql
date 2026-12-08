-- Pengeluaran kedai (FR-51). Pemasukan tidak disimpan terpisah: dihitung dari orders.

CREATE TABLE IF NOT EXISTS expenses (
    id           BIGSERIAL PRIMARY KEY,
    expense_date DATE NOT NULL,
    category     VARCHAR(20) NOT NULL,
    description  VARCHAR(200) NOT NULL,
    amount       INT NOT NULL,
    user_id      BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_expenses_category CHECK (category IN ('bahan_baku', 'operasional', 'lainnya')),
    CONSTRAINT chk_expenses_amount CHECK (amount > 0)
);

CREATE INDEX IF NOT EXISTS idx_expenses_date ON expenses (expense_date);
