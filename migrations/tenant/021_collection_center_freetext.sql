-- ─── Phase 4: Free-form collection_center on products ───────────────────────
-- Drop the strict CHECK constraint so individual pump names (e.g. "Pump 1")
-- can be stored alongside the fixed centres (lubricant, lpg, shop).

ALTER TABLE products
    DROP CONSTRAINT IF EXISTS products_collection_center_check;
