-- ─── Phase 6: Expense employee linkage + COA tagging + extended variance types ─

-- 1. Add employee_id to expenses (nullable FK to users — for salary/advance/deduction records)
ALTER TABLE expenses
    ADD COLUMN IF NOT EXISTS employee_id UUID REFERENCES users(id);

CREATE INDEX IF NOT EXISTS idx_expenses_employee
    ON expenses(employee_id) WHERE employee_id IS NOT NULL;

-- 2. Add COA account linkage to expenses
ALTER TABLE expenses
    ADD COLUMN IF NOT EXISTS coa_account_id UUID REFERENCES chart_of_accounts(id);

CREATE INDEX IF NOT EXISTS idx_expenses_coa
    ON expenses(coa_account_id) WHERE coa_account_id IS NOT NULL;

-- 3. Add variance_source to shift_variance_resolutions
--    Distinguishes cash-centre | meter | tank variances
ALTER TABLE shift_variance_resolutions
    ADD COLUMN IF NOT EXISTS variance_source VARCHAR(20)
    CHECK (variance_source IN ('cash','meter','tank'));

-- 4. Extend resolution_type CHECK to allow fuel_shrinkage + calibration_error
ALTER TABLE shift_variance_resolutions
    DROP CONSTRAINT IF EXISTS shift_variance_resolutions_resolution_type_check;

ALTER TABLE shift_variance_resolutions
    ADD CONSTRAINT shift_variance_resolutions_resolution_type_check
    CHECK (resolution_type IN
        ('employee_debit','company_writeoff','adjusted','iou','fuel_shrinkage','calibration_error'));

-- 5. Seed new expense categories with suggested COA accounts (idempotent)
INSERT INTO expense_categories (name)
SELECT v.name FROM (VALUES
    ('Staff Salary'),
    ('Staff Advance'),
    ('Staff Deduction'),
    ('Fuel Loss / Shrinkage')
) AS v(name)
WHERE NOT EXISTS (
    SELECT 1 FROM expense_categories ec WHERE ec.name = v.name
);

-- 6. Add coa_account_id column to expense_categories for default account suggestion
ALTER TABLE expense_categories
    ADD COLUMN IF NOT EXISTS coa_account_id UUID REFERENCES chart_of_accounts(id);

-- Tag the new categories with appropriate COA accounts
UPDATE expense_categories ec
SET coa_account_id = coa.id
FROM chart_of_accounts coa
WHERE coa.code = '5010' AND ec.name = 'Staff Salary' AND ec.coa_account_id IS NULL;

UPDATE expense_categories ec
SET coa_account_id = coa.id
FROM chart_of_accounts coa
WHERE coa.code = '5080' AND ec.name = 'Staff Advance' AND ec.coa_account_id IS NULL;

UPDATE expense_categories ec
SET coa_account_id = coa.id
FROM chart_of_accounts coa
WHERE coa.code = '1021' AND ec.name = 'Staff Deduction' AND ec.coa_account_id IS NULL;

UPDATE expense_categories ec
SET coa_account_id = coa.id
FROM chart_of_accounts coa
WHERE coa.code = '5100' AND ec.name = 'Fuel Loss / Shrinkage' AND ec.coa_account_id IS NULL;
