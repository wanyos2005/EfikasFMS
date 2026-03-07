-- ─── Phase 4: Allow free-text unit on products ────────────────────────────────
-- Drop the hard-coded CHECK constraint so users can store units like
-- 250ML, 500ML, 1L, 5L, 3KG, 17KG, 1LOT, etc.

ALTER TABLE products
    DROP CONSTRAINT IF EXISTS products_unit_check;
