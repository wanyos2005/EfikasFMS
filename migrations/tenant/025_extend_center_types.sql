-- ─── Phase 5b: Extend collection-center role types ────────────────────────────
-- Final predefined lineup: pump | shop | lubricant | lpg | spares | other
-- Note: LPG center handles both LPG cylinders and car accessories.

-- Drop current CHECK constraint
ALTER TABLE shift_pump_assignments
    DROP CONSTRAINT IF EXISTS shift_pump_assignments_role_type_check;

-- Re-add with spares included
ALTER TABLE shift_pump_assignments
    ADD CONSTRAINT shift_pump_assignments_role_type_check
    CHECK (role_type IN ('pump','shop','lubricant','lpg','spares','other'));

-- One spares operator per shift
CREATE UNIQUE INDEX IF NOT EXISTS idx_spa_spares
    ON shift_pump_assignments(shift_id) WHERE role_type = 'spares';

-- Align product_categories to the same vocabulary (idempotent)
INSERT INTO product_categories (name, description) VALUES
    ('Shop',        'General shop items: food, beverages, convenience goods'),
    ('Lubricants',  'Engine oils, gear oils, greases'),
    ('LPG',         'LPG cylinders and car accessories'),
    ('Spares',      'Vehicle spare parts')
ON CONFLICT (name) DO NOTHING;

-- Merge old 'Accessories' category into LPG (re-parent products) if it exists
UPDATE products
    SET category_id = (SELECT id FROM product_categories WHERE name = 'LPG')
    WHERE category_id IN (SELECT id FROM product_categories WHERE lower(name) = 'accessories')
      AND EXISTS (SELECT 1 FROM product_categories WHERE name = 'LPG');

DELETE FROM product_categories WHERE lower(name) = 'accessories'
    AND NOT EXISTS (SELECT 1 FROM products WHERE category_id = product_categories.id);

-- Also align collection_center values: 'accessories' → 'lpg'
UPDATE products SET collection_center = 'lpg' WHERE collection_center = 'accessories';

-- 'Other' category becomes 'Shop' for general items
UPDATE products
    SET category_id = (SELECT id FROM product_categories WHERE name = 'Shop')
    WHERE category_id IN (SELECT id FROM product_categories WHERE lower(name) = 'other')
      AND EXISTS (SELECT 1 FROM product_categories WHERE name = 'Shop');
