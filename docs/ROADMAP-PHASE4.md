# Fuel ERP — Phase 4 Roadmap: Accounting Integrity & Credit Management
> Architectural decisions and implementation plan based on gap analysis conducted 2026-03-09.
> Updated 2026-03-11 — Phase 0 complete; schema unified.

---

## Context & Motivation

This phase addresses structural gaps identified during a full codebase audit, incorporating
schema changes already begun by the team. The system currently uses a **computed accounting**
approach — P&L, stock levels, and customer balances are derived on-the-fly from raw source
tables. This works operationally but has four ceilings:

1. **No customer account ledger** — credit balance history is unauditable; voids don't reverse balances
2. **No stock batch tracking** — no FIFO costing; `products.stock_qty` is a mutable counter
3. **No historical product pricing** — `selling_price` is overwritten on update
4. **No stored period-end journals** — financial period locking exists but nothing is written to lock

---

## Architectural Decisions (Finalised)

### A. Unified Sales Ledger — `customer_transactions` for ALL Sales

**Decision:** `customer_transactions` is the single source of truth for every sale —
cash, mpesa, card, and credit. `shop_sales` is removed.

- `customer_id` is NULL for anonymous/walk-in cash sales
- `running_balance` / `available_limit` default to 0 for non-credit transactions;
  are live snapshots for credit accounts
- `payment_method` distinguishes cash/mpesa/card/credit/invoice on every row
- Line item detail for multi-product checkouts lives in `sale_items` (FK to `customer_transactions.id`)

**Flow for any sale:**
```
customer_transactions (1 row — receipt header)
        ↓
sale_items (N rows — one per product in the checkout)
        ↓
stock_movements (N rows — inventory impact per product)
```

### B. Credit Account Ledger — Append-Only, No Invoices

**Decision:** `fleet_accounts` → `customers`. `fleet_ledger` → `customer_transactions`.
Invoice-based billing (`fleet_invoices`) removed entirely.
The `customer_transactions` ledger IS the billing history. Any date-range slice = a statement.
Payments are recorded against the account, not against a specific invoice.

**Rationale:** Invoices add complexity without adding value when a complete, filterable ledger
exists. `running_balance` in `customer_transactions` is always the source of truth.

### C. Unified Products — Fuel as a Category

**Decision:** Fuel (PMS, AGO, DPK) is a product category in the `products` table.
The "Fuel" category is already seeded in `016_shop_products.sql`. This unifies the product
catalog while keeping fuel's operational infrastructure separate and intact.

**What stays separate for fuel:**
- Tank dips, deliveries, pump/nozzle assignments, meter readings
- Fuel pricing via `fuel_prices` (pump-level, approval workflow already working)
- Fuel COGS via delivery cost — WAC is correct for blended tank stock

**What unifies:**
- Product catalog: all items in `products` with a category
- `customer_transactions` covers fuel and non-fuel credit sales

### D. FIFO Batch Costing — Non-Fuel Products Only

**Decision:** FIFO (First In, First Out) batch tracking for all non-fuel products.
Every delivery creates a row in `purchases_lines`. Every sale consumes from the oldest
batch first. COGS is the exact cost of the batch(es) consumed — not an average.

**`purchases_lines` IS the FIFO batch table** (already in `016_shop_products.sql`).
Each row = one product received in one delivery. `remaining_qty` decrements as stock is sold.
`is_exhausted = true` once `remaining_qty = 0`.

**Why FIFO over WAC:**
- WAC hides cost truth — blends all stock into one number per update
- FIFO gives exact COGS matched to the stock actually consumed
- IFRS-compliant; industry standard for retail goods
- Enables per-delivery profitability analysis

**Why NOT FIFO for fuel:**
- Fuel physically blends in the tank — batch 1 and batch 2 diesel are indistinguishable
- WAC (delivery-cost based) is correct for homogeneous blended stock
- Tank dip system already tracks fuel stock independently

**How FIFO works:**
```
purchases_lines row 1: received Jan 1  — 20L Castrol @ KES 800   (remaining: 20)
purchases_lines row 2: received Feb 1  — 30L Castrol @ KES 950   (remaining: 30)

Sale Feb 15: sell 25L
  → consume all 20L row 1:  20 × 800 = 16,000
  → consume 5L from row 2:   5 × 950 =  4,750
  → COGS = 20,750  |  unit cost avg = 830/L
  → row 1 is_exhausted=true. row 2 remaining = 25L

Sale Feb 20: sell 10L
  → consume 10L from row 2:  10 × 950 = 9,500
  → COGS = 9,500  |  unit cost = 950/L
```

### E. Unified Procurement — `purchases_header` + `purchases_lines`

**Decision:** Both fuel and non-fuel deliveries use `purchases_header` as the delivery document
and `purchases_lines` for per-product FIFO batches. `supplier_transporter` is the unified
entity for all suppliers/transporters (already in `013_suppliers_and_purchase_orders.sql`).

### F. Accounting Model — Hybrid Computed + Period-End Postings

**Decision:** Keep computed queries as the operational read path (P&L, stock levels).
At period-end, a manager triggers a "post period" action that writes summarised journal
entries to `gl_postings`. Real-time double-entry on every transaction is rejected
— too complex, high desync risk.

```
Day-to-day:   queries read from source tables (fast, always consistent)
Period-end:   gl_postings written once, period locked, auditable forever
```

---

## Phase 0 — Migration Cleanup ✅ COMPLETE

All migration fixes have been applied to:
- `009_fleet.sql` — corrected `customers`, `customer_vehicles`, `customer_transactions`, `customer_payments`
- `013_suppliers_and_purchase_orders.sql` — corrected `supplier_transporter`, `purchase_orders`, `supplier_invoices`
- `016_shop_products.sql` — corrected `products`, `purchases_header`, `purchases_lines`, `stock_movements`, `sale_items`

---

## Current Schema Reference

### `customer_transactions` (009_fleet.sql)

```
id, customer_id (nullable — NULL for cash), vehicle_id, shift_id, cashier_id
entry_type: opening_balance | sale | charge | payment | reversal | adjustment | writeoff
transaction_type: Debit | Credit
payment_method: cash | mpesa | card | credit | invoice
fuel_product, quantity, unit_selling_price, total_selling_price
unit_cost_price, total_cost_price, discount_amount
running_balance NOT NULL DEFAULT 0   ← 0 for cash sales; live snapshot for credit
available_limit NOT NULL DEFAULT 0   ← 0 for cash sales; live snapshot for credit
status: completed | void
receipt_number, lpo_number, pump_id, centre_id
reference_id, reference_type, void_reason, notes
recorded_by NOT NULL, created_at
```

### `sale_items` (016_shop_products.sql)

```
id, transaction_id → customer_transactions(id) ON DELETE CASCADE
product_id → products(id)
quantity, unit_price, unit_cost (FIFO cost at time of sale), total_amount
created_at
```

### `purchases_lines` (016_shop_products.sql) — FIFO batch table

```
id, purchase_header_id → purchases_header(id), product_id, shift_id, station_id, store_id
received_qty, remaining_qty, expected_qty, variance
unit_cost, discount, vat_rate, vat_amount, gross_amount
dippings_before, dippings_after  (fuel deliveries only)
received_at, reference_id, reference_type
is_exhausted DEFAULT false
created_by, created_at
```

---

## Track 1 — Customer Accounts & Transaction Ledger

**Priority: Critical** — void reversal bug active; ledger writes not yet in Go code.

### 1.1 — Build `internal/modules/customers/` module

Key structs:
- `Customer`, `CustomerVehicle`, `CustomerTransaction`, `CustomerPayment`
- `AdjustmentReq`, `StatementResponse`

Key repository functions:
- `ChargeAccount` — appends `entry_type='sale'` row, updates balance snapshot
- `RecordPayment` — appends `entry_type='payment'` row, decrements balance
- `ReverseCharge` — appends `entry_type='reversal'` row, decrements balance
- `RecordAdjustment` — appends `entry_type='adjustment'` row
- `GetStatement` — date-range query with opening/closing balance

### 1.2 — Fix: Void sale does not reverse credit balance

**File:** `internal/modules/pos/repository.go` — `VoidSale`

#### Append-only ledger — reversal is a new row, not an edit

```
Date       Type       Amount    running_balance
───────────────────────────────────────────────
Jan 5      sale       5,000     5,000    ← correct at Jan 5
Jan 8      sale       3,000     8,000    ← correct at Jan 8; NOT modified later
Jan 12     reversal   5,000     3,000    ← new entry; Jan 5 charge undone
```

#### Fuel credit sale void — financial only, stock self-corrects

Theoretical fuel stock = `opening_dip + deliveries - SUM(sales WHERE status='completed')`.
Voiding sets `status='void'` → sale drops from SUM automatically. No stock entry needed.

#### Non-fuel sale void — financial + FIFO batch restore

```
VoidSale — non-fuel (one DB transaction):
  1. UPDATE customer_transactions SET status='void', void_reason=...
  2. FOR each sale_items row (reverse created_at order):
       → Fetch stock_movements WHERE reference_id=txID AND movement_type='sale'
       → UPDATE purchases_lines SET remaining_qty += qty, is_exhausted=false
         WHERE id = movement.batch_id
       → INSERT stock_movements(movement_type='void_reversal', quantity=+qty, ...)
  3. IF customer_id IS NOT NULL:
       → INSERT customer_transactions(entry_type='reversal', transaction_type='Credit')
         running_balance = previous_balance - voided_amount
```

#### Voiding a sale after a statement was issued

No invoices exist — a statement is just a date-range query of `customer_transactions`.
The reversal appears on the next statement automatically.

| Scenario | Action |
|----------|--------|
| Customer still owes (balance positive) | Reversal reduces balance; settled on next statement |
| Customer already paid in full | Reversal creates credit balance; applied to future charges |

### 1.3 — Ledger writes on all balance-changing operations

Every operation touching `customers` credit state inserts a `customer_transactions` row
in the same DB transaction:

| Operation | entry_type | transaction_type |
|-----------|------------|-----------------|
| Cash/card/mpesa sale | `sale` | Debit |
| Credit sale | `sale` | Debit |
| Customer payment | `payment` | Credit |
| Void any sale | `reversal` | Credit |
| Manual correction | `adjustment` | Debit or Credit |
| Bad debt write-off | `writeoff` | Credit |

### 1.4 — Manual adjustment endpoint

**Route:** `POST /customers/{customerID}/adjustments`
**Roles:** `station_manager`, `branch_manager`, `org_admin`, `super_admin`

```json
{
  "amount": 5000.00,
  "direction": "credit",
  "reason": "Overcharge correction — ref RCP-000423",
  "reference_id": "uuid (optional)"
}
```

### 1.5 — Customer statement endpoint

**Route:** `GET /customers/{customerID}/statement?from=&to=`

Sources from `customer_transactions`. Returns:
- `opening_balance` — balance before `from` date
- `closing_balance` — balance at `to` date
- Per-entry: `date, type, product, qty, unit_price, debit, credit, running_balance, lpo_number`
- `totals.total_debits`, `totals.total_credits`

### 1.6 — Vehicle daily limit enforcement

In `ChargeCustomerAccount`, enforce `customer_vehicles.daily_limit_litres`:

```sql
SELECT COALESCE(SUM(quantity), 0)
FROM customer_transactions
WHERE vehicle_id = $1
  AND date_trunc('day', created_at) = date_trunc('day', NOW())
  AND entry_type = 'sale'
```

New sentinel error `ErrVehicleDailyLimit` → HTTP 422.

---

## Track 2 — FIFO Batch Costing

**Priority: High** — must be live before COGS and margin reports are meaningful.
`purchases_lines` table is already in `016_shop_products.sql` — no new migration needed.

### 2.1 — Add `batch_id` to `stock_movements`

**File:** `migrations/tenant/027_stock_batch_link.sql`

```sql
ALTER TABLE stock_movements
    ADD COLUMN IF NOT EXISTS batch_id UUID REFERENCES purchases_lines(id);

CREATE INDEX IF NOT EXISTS idx_stock_movements_batch ON stock_movements(batch_id)
    WHERE batch_id IS NOT NULL;
```

### 2.2 — FIFO consumption on every non-fuel sale

In `CreateSale` (unified sale handler), for each `sale_items` line:

```
1. SELECT id, remaining_qty, unit_cost FROM purchases_lines
   WHERE product_id=X AND station_id=S AND NOT is_exhausted
   ORDER BY received_at ASC
   FOR UPDATE                          ← row-level lock; prevents race conditions

2. Walk batches until sale qty satisfied:
   take  = MIN(batch.remaining_qty, qty_left)
   cogs += take × batch.unit_cost
   qty_left -= take

3. UPDATE purchases_lines SET
   remaining_qty = remaining_qty - take,
   is_exhausted  = (remaining_qty - take = 0)

4. INSERT stock_movements (
   movement_type='sale', quantity=-take,
   cost_per_unit=batch.unit_cost, batch_id=batch.id,
   running_qty=updated total
)

5. Record FIFO cost in:
   - sale_items.unit_cost
   - customer_transactions.unit_cost_price (if credit sale)
```

If batches exhausted before qty satisfied → `ErrInsufficientStock` → full rollback.

### 2.3 — FIFO batch restore on void

```
FOR each stock_movement WHERE reference_id=txID AND movement_type='sale'
ORDER BY created_at DESC:            ← reverse FIFO order

    UPDATE purchases_lines SET
        remaining_qty += ABS(movement.quantity),
        is_exhausted   = false
    WHERE id = movement.batch_id

    INSERT stock_movements(
        movement_type='void_reversal',
        quantity=+ABS(movement.quantity),
        cost_per_unit=movement.cost_per_unit,
        batch_id=movement.batch_id
    )
```

### 2.4 — Batch creation on delivery (via purchases_header + purchases_lines)

When a `purchases_header` is submitted with `purchases_lines`:

```
For each purchases_lines row (already created with received_qty, unit_cost):
    remaining_qty = received_qty  (set on insert)
    is_exhausted  = false         (default)

    INSERT stock_movements (
        movement_type='delivery', quantity=+received_qty,
        cost_per_unit=unit_cost, batch_id=purchases_lines.id,
        running_qty=previous_running + received_qty
    )
```

---

## Track 3 — Product Pricing History

**Priority: High** — needed for accurate selling price audit trail and margin reports.

### 3.1 — Migration: `product_prices`

**File:** `migrations/tenant/028_product_prices.sql`

Mirrors `005_pricing.sql` (fuel prices) pattern exactly:

```sql
CREATE TABLE product_prices (
    id            UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id    UUID          NOT NULL REFERENCES products(id),
    selling_price NUMERIC(12,2) NOT NULL CHECK (selling_price >= 0),
    effective_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    set_by        UUID          NOT NULL REFERENCES users(id),
    approved_by   UUID          REFERENCES users(id),
    status        TEXT          NOT NULL DEFAULT 'active'
                  CHECK (status IN ('pending', 'active', 'superseded')),
    notes         TEXT,
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- At most one active price per product
CREATE UNIQUE INDEX idx_product_prices_active
    ON product_prices(product_id) WHERE status = 'active';

CREATE INDEX idx_product_prices_product   ON product_prices(product_id);
CREATE INDEX idx_product_prices_effective ON product_prices(effective_at DESC);

-- Lock selling price at sale time
ALTER TABLE sale_items
    ADD COLUMN IF NOT EXISTS price_snapshot_id UUID REFERENCES product_prices(id);
```

**Note:** `cost_price` is NOT in `product_prices`. Cost is determined at sale time by the
FIFO batch consumed and stored in `stock_movements.cost_per_unit` and
`sale_items.unit_cost`. These are immutable COGS records.

### 3.2 — Selling price workflow

- Manager sets new price → `status='pending'`
- Senior manager approves → old price `superseded`, new price `active`

**Routes:**
```
POST  /products/{id}/prices                   → set new price
PATCH /products/{id}/prices/{priceID}/approve → approve pending price
GET   /products/{id}/prices                   → full price history
```

### 3.3 — Lock selling price at sale time

In `CreateSale`:
```go
// 1. Fetch product_prices WHERE status='active' AND product_id=X
// 2. Set sale_items.price_snapshot_id = price.id
// 3. Set sale_items.unit_price = price.selling_price  (server-side, not client)
// 4. Set sale_items.unit_cost = weighted avg of FIFO batches consumed
```

---

## Track 4 — Stock Movements

**Priority: High** — `stock_movements` is in migration; needs `batch_id` link (Track 2.1).

### 4.1 — Stock-take endpoint

**Route:** `POST /products/{id}/stock-take`
```json
{
  "physical_count": 47,
  "notes": "Monthly count — 3 units found damaged"
}
```
Computes delta vs `running_qty` from last movement. Writes `adjustment` movement.

### 4.2 — Stock audit endpoint

**Route:** `GET /products/{id}/movements?from=&to=`
```json
{
  "movements": [
    { "date": "...", "type": "delivery", "qty": +20, "cost": 800, "running_qty": 20 },
    { "date": "...", "type": "sale",     "qty":  -5, "cost": 800, "running_qty": 15 }
  ]
}
```

---

## Track 5 — Period-End GL Postings

**Priority: Medium** — operational without this; needed for audit-grade period close.

### 5.1 — Migration: `gl_postings`

**File:** `migrations/tenant/029_gl_postings.sql`

```sql
CREATE TABLE gl_postings (
    id           UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    period_id    UUID          NOT NULL REFERENCES financial_periods(id),
    account_id   UUID          NOT NULL REFERENCES chart_of_accounts(id),
    entry_type   TEXT          NOT NULL CHECK (entry_type IN ('debit','credit')),
    amount       NUMERIC(14,2) NOT NULL CHECK (amount > 0),
    description  TEXT          NOT NULL,
    source       TEXT,
    source_id    UUID,
    posted_by    UUID          REFERENCES users(id),
    posted_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_gl_postings_source_period
    ON gl_postings(period_id, source, source_id)
    WHERE source_id IS NOT NULL;
```

### 5.2 — Post Period endpoint

**Route:** `POST /financials/periods/{periodID}/post`
**Roles:** `org_admin`, `super_admin`

Computes P&L and writes balanced DR/CR pairs. Sets period `status='locked'`. Idempotent.

### 5.3 — Trial Balance

**Route:** `GET /financials/trial-balance?period_id=`

---

## Migration Sequence

```
009_fleet.sql           ✅ DONE   customers, customer_vehicles, customer_transactions
013_suppliers...sql     ✅ DONE   supplier_transporter, purchase_orders, supplier_invoices
016_shop_products.sql   ✅ DONE   products, purchases_header, purchases_lines, stock_movements, sale_items
027_stock_batch_link    TODO      ADD COLUMN batch_id ON stock_movements         [Track 2]
028_product_prices.sql  TODO      Selling price history (mirrors fuel_prices)    [Track 3]
029_gl_postings.sql     TODO      Period-end journal entries                     [Track 5]
```

---

## Files to Create / Modify

### Track 1 — Customer Accounts

| File | Change |
|------|--------|
| `internal/modules/fleet/` | Rename directory → `internal/modules/customers/` |
| `internal/modules/customers/model.go` | `Customer`, `CustomerVehicle`, `CustomerTransaction`, `CustomerPayment`, `AdjustmentReq`, `StatementResponse` |
| `internal/modules/customers/repository.go` | `ChargeAccount`, `RecordPayment`, `ReverseCharge`, `RecordAdjustment`, `GetStatement` |
| `internal/modules/customers/handler.go` | All CRUD + adjustment + statement handlers |
| `internal/modules/customers/routes.go` | All routes (adjustments BEFORE `/{id}` param route) |
| `internal/modules/pos/repository.go` | Fix `VoidSale` to call `ReverseCharge` for credit sales |

### Track 2 — FIFO Batches

| File | Change |
|------|--------|
| `migrations/tenant/027_stock_batch_link.sql` | `batch_id` column on `stock_movements` |
| `internal/modules/shop/model.go` | Add `BatchConsumption` struct |
| `internal/modules/shop/repository.go` | FIFO consumption in `CreateSale`; batch restore in `VoidSale`; `CreateDelivery` on purchases_header submit |
| `internal/modules/shop/handler.go` | `CreateDelivery`, `ListBatches` |
| `internal/modules/shop/routes.go` | Delivery + batch routes |

### Track 3 — Product Pricing

| File | Change |
|------|--------|
| `migrations/tenant/028_product_prices.sql` | New |
| `internal/modules/shop/model.go` | Add `ProductPrice`, `SetPriceReq` |
| `internal/modules/shop/repository.go` | `SetPrice`, `ApprovePrice`, `ListPrices`; lock price at sale |
| `internal/modules/shop/handler.go` | Price management handlers |
| `internal/modules/shop/routes.go` | Price routes |

### Track 4 — Stock Management

| File | Change |
|------|--------|
| `internal/modules/shop/repository.go` | `RecordStockTake`, `GetMovements` |
| `internal/modules/shop/handler.go` | `RecordStockTake`, `GetMovements` handlers |
| `internal/modules/shop/routes.go` | Stock-take + movements routes |

### Track 5 — GL Postings

| File | Change |
|------|--------|
| `migrations/tenant/029_gl_postings.sql` | New |
| `internal/modules/financials/model.go` | `GLPosting`, `TrialBalanceLine`, `TrialBalance` |
| `internal/modules/financials/repository.go` | `PostPeriod`, `GetTrialBalance` |
| `internal/modules/financials/handler.go` | `PostPeriod`, `GetTrialBalance` handlers |
| `internal/modules/financials/routes.go` | Posting + trial balance routes |

---

## Implementation Order

```
Phase 0:  009 + 013 + 016 migrations                               ✅ COMPLETE
Sprint 1: Track 1.1 → 1.3  (customers module + void fix + ledger)  CRITICAL
Sprint 2: Track 1.4 → 1.6  (adjustment + statement + daily limits)
Sprint 3: Track 2.1 → 2.2  (batch_id migration + FIFO on sale)
Sprint 4: Track 2.3 → 2.4  (FIFO void restore + delivery batch)
Sprint 5: Track 3.1 → 3.3  (product_prices + workflow + lock at sale)
Sprint 6: Track 4.1 → 4.2  (stock-take + movements audit)
Sprint 7: Track 5.1 → 5.3  (gl_postings + trial balance)
```

---

## Key Invariants (Must Not Be Violated)

1. **Every sale — cash or credit — writes one `customer_transactions` row.**
   For cash sales `customer_id = NULL` and balance fields = 0.

2. **Customer transaction writes are always in the same DB transaction as any balance change.**
   Never update `customers` credit state without inserting to `customer_transactions`.

3. **FIFO batch consumption is row-locked (`FOR UPDATE`).**
   Two concurrent sales must not consume from the same batch simultaneously.

4. **`running_balance` is a snapshot — never recomputed retroactively.**
   Reversals add new rows; they never modify historical rows.

5. **`unit_cost` in `sale_items` and `cost_per_unit` in `stock_movements`
   are sourced from `purchases_lines.unit_cost` — never from the client request.**

6. **FIFO applies to non-fuel products only.**
   Fuel uses delivery-cost / WAC (blended tank; batches are physically indistinguishable).

7. **`products.stock_qty` is a cache. `SUM(stock_movements.quantity)` is the source of truth.**

8. **Period posting is idempotent and irreversible.**
   A locked period cannot be re-posted. Corrections go in the next open period.

9. **Static chi routes before parameterised routes.**
   e.g. `/customers/{id}/adjustments` registered before `/{id}` to prevent route capture.

---

*Last updated: 2026-03-11*
*See also: ROADMAP.md (phases 1–3), ROADMAP-FRONTEND.md*
