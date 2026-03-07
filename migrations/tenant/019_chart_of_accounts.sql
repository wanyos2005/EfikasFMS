-- ─── Phase 4: Chart of Accounts + Product Enhancements ────────────────────────
-- Per-tenant chart of accounts with pre-seeded common accounts.
-- Products gain: tax_rate, revenue_account, cogs_account, collection_center.

CREATE TABLE IF NOT EXISTS chart_of_accounts (
    id          UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    code        TEXT    NOT NULL,                         -- e.g. "4000"
    name        TEXT    NOT NULL,
    type        TEXT    NOT NULL
                        CHECK (type IN ('asset','liability','revenue','expense','equity')),
    is_system   BOOLEAN NOT NULL DEFAULT false,           -- seeded accounts; users can't delete
    is_active   BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_coa_code ON chart_of_accounts(lower(code)) WHERE is_active;

-- ─── Asset accounts ────────────────────────────────────────────────────────────
INSERT INTO chart_of_accounts (code, name, type, is_system) VALUES
  ('1000', 'Cash in Hand',            'asset', true),
  ('1001', 'Equity Bank A/C',         'asset', true),
  ('1002', 'KCB Bank Account',        'asset', true),
  ('1003', 'ABSA Bank A/C',           'asset', true),
  ('1010', 'Accounts Receivable',     'asset', true),
  ('1011', 'Lipa na MPESA',           'asset', true),
  ('1012', 'Shell Card',              'asset', true),
  ('1013', 'Equity VISA Card A/C',    'asset', true),
  ('1014', 'KCB VISA Card',           'asset', true),
  ('1015', 'ABSA VISA Card A/C',      'asset', true),
  ('1020', 'Inventory',               'asset', true),
  ('1021', 'Staff Excess/Shortages',  'asset', true),
  ('1022', 'Company Excess/Shortage', 'asset', true),
  ('1030', 'VAT Input',               'asset', true),
  ('1031', 'Stock Adjustment A/C',    'asset', true),
  ('1040', 'Vivo Reimbursement A/C',  'asset', true),
  ('1041', 'Fuel Incentives A/C',     'asset', true)
ON CONFLICT DO NOTHING;

-- ─── Liability accounts ────────────────────────────────────────────────────────
INSERT INTO chart_of_accounts (code, name, type, is_system) VALUES
  ('2000', 'Accounts Payable', 'liability', true),
  ('2001', 'VAT Output',       'liability', true),
  ('2002', 'PAYE Payable',     'liability', true),
  ('2003', 'NSSF Payable',     'liability', true),
  ('2004', 'NHIF Payable',     'liability', true)
ON CONFLICT DO NOTHING;

-- ─── Equity accounts ───────────────────────────────────────────────────────────
INSERT INTO chart_of_accounts (code, name, type, is_system) VALUES
  ('3000', 'Owner''s Equity',   'equity', true),
  ('3001', 'Retained Earnings', 'equity', true)
ON CONFLICT DO NOTHING;

-- ─── Revenue accounts ──────────────────────────────────────────────────────────
INSERT INTO chart_of_accounts (code, name, type, is_system) VALUES
  ('4000', 'Fuel Sales',        'revenue', true),
  ('4001', 'Shop Sales',        'revenue', true),
  ('4002', 'Lubricant Sales',   'revenue', true),
  ('4003', 'LPG Sales',         'revenue', true),
  ('4004', 'Service Bay Revenue','revenue', true),
  ('4005', 'Car Wash Revenue',  'revenue', true),
  ('4006', 'Accessories Sales', 'revenue', true)
ON CONFLICT DO NOTHING;

-- ─── Expense accounts ──────────────────────────────────────────────────────────
INSERT INTO chart_of_accounts (code, name, type, is_system) VALUES
  ('5000', 'Cost of Sales',           'expense', true),
  ('5001', 'Cost of Sales - Shop',    'expense', true),
  ('5002', 'Cost of Sales - Lubricants','expense', true),
  ('5003', 'Cost of Sales - LPG',     'expense', true),
  ('5010', 'Salaries',                'expense', true),
  ('5011', 'PAYE',                    'expense', true),
  ('5012', 'NSSF',                    'expense', true),
  ('5013', 'NHIF',                    'expense', true),
  ('5014', 'Security Services',       'expense', true),
  ('5020', 'Electricity Bills',       'expense', true),
  ('5021', 'Water Bills',             'expense', true),
  ('5022', 'Internet & Bundles',      'expense', true),
  ('5023', 'Generator Fuel',          'expense', true),
  ('5030', 'Repairs & Maintenance',   'expense', true),
  ('5031', 'Professional Services',   'expense', true),
  ('5032', 'Travel Expenses',         'expense', true),
  ('5033', 'Mileage',                 'expense', true),
  ('5040', 'Office Expenses',         'expense', true),
  ('5041', 'Printing & Photocopying', 'expense', true),
  ('5042', 'Stationeries',            'expense', true),
  ('5043', 'Computer & Software',     'expense', true),
  ('5050', 'Fuel Discount',           'expense', true),
  ('5051', 'Oil Discount',            'expense', true),
  ('5052', 'Fuel Transport Fees',     'expense', true),
  ('5053', 'Throughput Fee',          'expense', true),
  ('5060', 'Uniforms',                'expense', true),
  ('5061', 'Cleaning Equipment',      'expense', true),
  ('5062', 'Meals & Beverages',       'expense', true),
  ('5063', 'Christmas Gift',          'expense', true),
  ('5070', 'Garbage Collection',      'expense', true),
  ('5071', 'Filter Purchases',        'expense', true),
  ('5080', 'Staff Loan',              'expense', true),
  ('5081', 'Directors Account',       'expense', true),
  ('5090', 'Transaction Fees',        'expense', true),
  ('5091', 'Withholding Tax',         'expense', true),
  ('5092', 'Licenses',                'expense', true),
  ('5093', 'Car Wash Expenses',       'expense', true),
  ('5094', 'Service Bay Expenses',    'expense', true),
  ('5095', 'Supermarket Expenses',    'expense', true),
  ('5096', 'Gasoline Finder',         'expense', true),
  ('5100', 'Stock Adjustment',        'expense', true),
  ('5101', 'Bleeding',                'expense', true),
  ('5102', 'Construction Project',    'expense', true)
ON CONFLICT DO NOTHING;

-- ─── Enhance products table ────────────────────────────────────────────────────
ALTER TABLE products
    ADD COLUMN IF NOT EXISTS tax_rate          NUMERIC(5,2) NOT NULL DEFAULT 0
                                               CHECK (tax_rate >= 0 AND tax_rate <= 100),
    ADD COLUMN IF NOT EXISTS revenue_account_id UUID REFERENCES chart_of_accounts(id),
    ADD COLUMN IF NOT EXISTS cogs_account_id    UUID REFERENCES chart_of_accounts(id),
    ADD COLUMN IF NOT EXISTS collection_center  TEXT NOT NULL DEFAULT 'shop'
                                               CHECK (collection_center IN ('pump','lubricant','lpg','shop'));
