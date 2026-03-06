# Fuel ERP — Frontend Roadmap

> **Repo:** `fuel-erp-web` (separate from Go backend)
> **Last updated:** 2026-02-28
> **Backend status:** Phase 1 + Phase 2 (Modules 1.1–2.7) ✅ complete

---

## Tech Stack

| Concern | Choice |
|---------|--------|
| Framework | Next.js 15 (App Router) + TypeScript |
| Styling | Tailwind CSS + shadcn/ui |
| Server state | TanStack Query (React Query v5) |
| Tables | TanStack Table |
| Charts | Recharts |
| Forms | react-hook-form + Zod |
| Auth | JWT in httpOnly cookie via Next.js Route Handler proxy |
| Deployment | Vercel (one project per tenant) |

---

## Roles

| Role | Login method | Scope |
|------|-------------|-------|
| `super_admin` / `org_admin` | Email + password | Entire org |
| `branch_manager` | Email + password | Branch |
| `station_manager` | Email + password | Station |
| `cashier` | Employee ID + 4–6 digit PIN + `station_id` | Single station (POS only) |

---

## Repository Scaffold

```
fuel-erp-web/
├── app/
│   ├── (auth)/
│   │   ├── login/page.tsx             # Manager email + password login
│   │   └── pin-login/page.tsx         # Cashier PIN login
│   ├── (dashboard)/
│   │   ├── layout.tsx                 # Shell: sidebar + topbar + notifications bell
│   │   ├── page.tsx                   # Role-aware home redirect
│   │   ├── shifts/
│   │   │   ├── page.tsx               # List shifts + open shift button
│   │   │   └── [shiftId]/page.tsx     # Shift detail + sales breakdown
│   │   ├── pos/
│   │   │   └── page.tsx               # POS terminal (sale form + receipt)
│   │   ├── stock/
│   │   │   ├── tanks/page.tsx
│   │   │   ├── dips/page.tsx
│   │   │   └── deliveries/page.tsx
│   │   ├── reports/
│   │   │   ├── daily/page.tsx
│   │   │   ├── pumps/page.tsx
│   │   │   ├── stock/page.tsx
│   │   │   ├── drive-offs/page.tsx
│   │   │   ├── stations/page.tsx
│   │   │   ├── branch-pl/page.tsx
│   │   │   ├── org-pl/page.tsx
│   │   │   ├── product-mix/page.tsx
│   │   │   ├── fleet/page.tsx
│   │   │   ├── attendant/page.tsx
│   │   │   └── throughput/page.tsx
│   │   ├── fleet/
│   │   │   ├── accounts/
│   │   │   │   ├── page.tsx
│   │   │   │   └── [accountId]/
│   │   │   │       ├── page.tsx       # Account detail + vehicles + invoices + statement
│   │   │   │       └── vehicles/page.tsx
│   │   │   └── invoices/[invoiceId]/page.tsx
│   │   ├── expenses/
│   │   │   ├── page.tsx
│   │   │   └── categories/page.tsx
│   │   ├── cash/
│   │   │   ├── fund/page.tsx
│   │   │   ├── replenishments/page.tsx
│   │   │   ├── deposits/page.tsx
│   │   │   └── reconciliation/page.tsx
│   │   ├── reconciliation/
│   │   │   ├── page.tsx
│   │   │   ├── [recId]/page.tsx
│   │   │   ├── theoretical/page.tsx
│   │   │   └── variance-trend/page.tsx
│   │   ├── financials/
│   │   │   ├── pl/page.tsx
│   │   │   ├── debtors/page.tsx
│   │   │   ├── cash-vs-billed/page.tsx
│   │   │   └── periods/page.tsx
│   │   ├── suppliers/
│   │   │   ├── page.tsx
│   │   │   └── [supplierId]/page.tsx
│   │   ├── purchase-orders/
│   │   │   ├── page.tsx
│   │   │   ├── new/page.tsx
│   │   │   └── [poId]/page.tsx
│   │   ├── supplier-invoices/
│   │   │   ├── page.tsx
│   │   │   └── [invId]/page.tsx
│   │   ├── notifications/
│   │   │   ├── page.tsx               # Inbox
│   │   │   ├── preferences/page.tsx
│   │   │   └── suppression/page.tsx
│   │   ├── audit/page.tsx
│   │   ├── users/
│   │   │   ├── page.tsx
│   │   │   └── [userId]/page.tsx
│   │   └── settings/page.tsx
│   └── api/
│       └── proxy/[...path]/route.ts   # Backend proxy (adds auth headers, reads cookie)
├── lib/
│   ├── api-client.ts                  # Typed fetch wrapper
│   ├── auth.ts                        # getSession(), logout(), setCookies()
│   └── utils.ts                       # cn(), formatKES(), formatLitres()
├── hooks/
│   └── use-*.ts                       # TanStack Query hooks per resource
├── components/
│   ├── ui/                            # shadcn/ui component re-exports
│   ├── layout/                        # Sidebar, Topbar, NotificationsBell
│   ├── forms/                         # Shared form components + Zod schemas
│   └── charts/                        # Recharts wrappers
├── types/
│   └── api.ts                         # TypeScript mirrors of all Go structs
└── middleware.ts                      # Route guard: redirect to /login if no cookie
```

---

## API Client Layer

### Base client — `lib/api-client.ts`

```ts
// Backend response envelope (all endpoints):
// { "success": true, "data": <T> }  OR  { "success": false, "error": "<message>" }
type ApiResponse<T> = { success: true; data: T } | { success: false; error: string }

class ApiError extends Error {
  constructor(public status: number, message: string) { super(message) }
}

async function apiFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`/api/proxy${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  })
  const json: ApiResponse<T> = await res.json()
  if (!json.success) throw new ApiError(res.status, (json as any).error)
  return json.data
}
```

### Proxy route — `app/api/proxy/[...path]/route.ts`

- Reads JWT from `fuel_erp_token` httpOnly cookie
- Reads tenant slug from `fuel_erp_tenant` httpOnly cookie
- Forwards request to `process.env.BACKEND_URL + /api/v1/<path>`
- Injects headers: `X-Tenant: <tenant>` and `Authorization: Bearer <token>`
- Passes through request body and query params unchanged

### Error handling (global)

```ts
// HTTP status → UI treatment
// 400  → field-level error or toast with error string from response
// 401  → clear cookies + redirect to /login
// 403  → "Access denied" toast
// 409  → conflict message (e.g. "Shift already open for this station")
// 422  → business-rule error (e.g. "Credit limit exceeded")
// 500  → "Something went wrong, please try again" toast
```

---

## Authentication Flow

### Manager login (`POST /api/v1/auth/login`)

```ts
// Request body
{ email: string, password: string }

// Response
{ token: string, expires_in: number, user: { id, name, role, tenant_id, ... } }
```

- Set `fuel_erp_token` (httpOnly, Secure, SameSite=Lax) cookie
- Set `fuel_erp_tenant` (httpOnly) cookie with tenant slug
- Read `user.role` to determine home redirect:
  - `cashier` → `/pos`
  - `station_manager` → `/shifts`
  - `branch_manager` / `org_admin` / `super_admin` → `/reports/daily`

### Cashier PIN login (`POST /api/v1/auth/pin-login`)

```ts
// Request body
{ employee_id: string, pin: string, station_id: string }
```

- Same cookie handling; always redirect to `/pos`

### Route guard — `middleware.ts`

- Check for `fuel_erp_token` cookie on every `/(dashboard)` route
- Redirect to `/login` if missing
- Role-based page guards live inside each route's layout component

---

## TypeScript Types — `types/api.ts`

All types mirror Go structs exactly. Key enum types (must match backend `CHECK` constraints):

```ts
// ─── Enum types ──────────────────────────────────────────────────────────────
export type FuelProduct            = 'PMS' | 'AGO' | 'DPK'
export type PaymentMethod          = 'cash' | 'mpesa' | 'card' | 'credit'
export type ShiftStatus            = 'open' | 'closed'
export type SaleStatus             = 'completed' | 'void'
export type POStatus               = 'draft' | 'submitted' | 'approved' | 'rejected'
                                   | 'partially_delivered' | 'fully_delivered' | 'cancelled'
export type SupplierInvoiceStatus  = 'unpaid' | 'partial' | 'paid'
export type ReconStatus            = 'draft' | 'submitted' | 'approved' | 'rejected'
export type ShrinkageCategory      = 'evaporation' | 'measurement_error' | 'theft' | 'other'
export type NotificationCategory   = 'info' | 'warning' | 'alert'
export type NotifChannel           = 'in_app' | 'sms' | 'email'
export type DeliveryStatus         = 'delivered' | 'pending' | 'failed' | 'no_credentials'
export type UserRole               = 'super_admin' | 'org_admin' | 'branch_manager'
                                   | 'station_manager' | 'cashier' | 'auditor'
export type ReplenishmentStatus    = 'pending' | 'approved' | 'rejected'
export type PaidFrom               = 'petty_cash' | 'bank'
export type PeriodStatus           = 'open' | 'locked'
export type SupplierPaymentMethod  = 'cash' | 'mpesa' | 'bank_transfer' | 'cheque'
```

---

## Zod Validation Schemas (cross-referenced to backend rules)

| Backend rule | Zod schema |
|-------------|------------|
| Password: ≥8 chars, upper, lower, digit, special char | `z.string().min(8).regex(/[A-Z]/).regex(/[a-z]/).regex(/[0-9]/).regex(/[^A-Za-z0-9]/)` |
| PIN: 4–6 digits only | `z.string().regex(/^\d{4,6}$/, 'PIN must be 4–6 digits')` |
| Monetary amount: > 0 | `z.number().positive()` |
| Volume: > 0 | `z.number().positive()` |
| Credit limit: ≥ 0 (0 = unlimited) | `z.number().min(0)` |
| Date/time: RFC3339 | `z.string().datetime()` (outputs `toISOString()`) |
| UUID fields | `z.string().uuid()` |
| Enum values | `z.enum(['PMS', 'AGO', 'DPK'])` etc. |

---

## Build Phases

---

### Phase F1 — Foundation ✅ start here

**Goal:** Working skeleton with auth, layout, and API plumbing.

- [ ] `npx create-next-app@latest fuel-erp-web --typescript --tailwind --app`
- [ ] Install: `shadcn/ui`, `@tanstack/react-query`, `@tanstack/react-table`, `recharts`,
       `react-hook-form`, `zod`, `@hookform/resolvers`
- [ ] `lib/api-client.ts` — base fetch wrapper
- [ ] `app/api/proxy/[...path]/route.ts` — backend proxy
- [ ] `app/(auth)/login/page.tsx` — manager login form
- [ ] `app/(auth)/pin-login/page.tsx` — cashier PIN login form
- [ ] `middleware.ts` — cookie-based route guard
- [ ] `app/(dashboard)/layout.tsx` — sidebar + topbar shell
- [ ] `components/layout/NotificationsBell.tsx` — polls `GET /notify?unread=true&limit=5` every 30s
- [ ] TanStack Query `QueryClientProvider` in root layout

**Deliverable:** Login → dashboard shell renders with empty pages.

---

### Phase F2 — Core Station Operations

**Target roles:** Station Manager, Cashier

#### Shifts — `app/(dashboard)/shifts/`

| Endpoint | Method | When |
|----------|--------|------|
| `GET /shifts?status=open` | GET | Page load |
| `POST /shifts` | POST | Open shift button |
| `POST /shifts/{id}/close` | POST | Close shift button |
| `GET /shifts/{id}` | GET | Shift detail page |

```ts
// Open shift form
{ opening_cash: number }   // z.number().min(0)

// Close shift form
{ closing_cash: number }   // z.number().min(0)
```

UI note: Poll `GET /shifts?status=open&station_id=<id>` on load. If one exists, show
"Close Shift" prominently. If none, show "Open Shift" form. Handle 409 ("shift already open")
as a friendly message, not an error toast.

#### POS — `app/(dashboard)/pos/`

```ts
// POST /sales — form fields (snake_case must match backend exactly)
{
  shift_id: string,                   // UUID — from open shift
  nozzle_id: string,                  // UUID — select from GET /nozzles
  fuel_product: FuelProduct,          // 'PMS' | 'AGO' | 'DPK'
  quantity_litres: number,            // z.number().positive()
  unit_price: number,                 // z.number().positive()
  payment_method: PaymentMethod,      // 'cash' | 'mpesa' | 'card' | 'credit'
  fleet_account_id?: string,          // required when payment_method === 'credit'
  fleet_vehicle_id?: string,
}

// POST /drive-offs — form fields
{
  shift_id: string,
  nozzle_id: string,
  fuel_product: FuelProduct,
  quantity_litres: number,            // z.number().positive()
  unit_price: number,                 // z.number().positive()
  vehicle_reg: string,                // required
  description: string,               // required
}
```

UI notes:
- `fleet_account_id` field appears only when `payment_method === 'credit'`
- Fleet vehicle dropdown populated from `GET /fleet/accounts/{accountId}/vehicles`
- On 422 "credit limit exceeded" → show inline error on amount field

#### Stock — `app/(dashboard)/stock/`

```ts
// POST /tanks
{ station_id?, name, fuel_product: FuelProduct, capacity_litres }

// POST /dips
{ tank_id, shift_id?, dip_cm, volume_litres }

// POST /deliveries
{ station_id?, tank_id, fuel_product: FuelProduct, quantity_litres,
  supplier, delivery_note?, cost_price_per_litre?, delivered_at?, purchase_order_id? }
```

---

### Phase F3 — People & Org Setup

**Target roles:** Super Admin, Org Admin

#### Users — `app/(dashboard)/users/`

```ts
// POST /users — base fields
{ name: string, role: UserRole, email?: string, phone?: string }

// Additional for password-login roles (branch_manager, station_manager, org_admin, auditor):
{ password: string }   // Zod: min 8, upper, lower, digit, special

// Additional for cashier role:
{ employee_id: string, pin: string, stations: string[] }
// pin Zod: /^\d{4,6}$/
// stations: at least 1 UUID

// PATCH /users/{id}
{ name?: string, email?: string, phone?: string, is_active?: boolean }
```

#### Stations, Pumps, Nozzles — `app/(dashboard)/stations/`

```ts
// POST /stations
{ branch_id, name, address?, latitude?, longitude? }

// POST /pumps
{ station_id, name }

// POST /nozzles
{ pump_id, fuel_product: FuelProduct, label }
```

---

### Phase F4 — Fleet (Credit Customers)

**Target roles:** Super Admin, Org Admin, Branch Manager, Station Manager

#### Fleet accounts — `app/(dashboard)/fleet/accounts/`

```ts
// POST /fleet/accounts
{
  name: string,                // required
  contact_person: string,      // required
  contact_phone: string,       // required
  contact_email: string,       // required
  credit_limit: number,        // z.number().min(0); 0 = unlimited
  billing_cycle: string,       // e.g. 'monthly' | 'weekly'
}

// PATCH /fleet/accounts/{id}
{ name?, contact_person?, contact_phone?, contact_email?, credit_limit?, billing_cycle? }
```

Actions: Suspend (`POST /fleet/accounts/{id}/suspend`),
Unsuspend (`POST /fleet/accounts/{id}/unsuspend`)

#### Vehicles — `app/(dashboard)/fleet/accounts/[accountId]/vehicles/`

```ts
// POST /fleet/accounts/{accountId}/vehicles
{
  registration: string,           // required
  make: string,                   // required
  model: string,                  // required
  fuel_type: FuelProduct,         // 'PMS' | 'AGO' | 'DPK' — must match nozzle fuel
  driver_name: string,            // required
  auth_code?: string,             // auto-generated if blank
  tx_limit_litres?: number | null,    // null = no limit
  daily_limit_litres?: number | null,
}
```

UI note: On 422 "vehicle fuel mismatch" at POS, inform cashier that the vehicle's
registered fuel type doesn't match the selected nozzle.

#### Fleet invoices + payments

```ts
// POST /fleet/invoices/{id}/payments
{
  amount: number,           // z.number().positive(); ≤ balance_due
  payment_method: string,   // free-form string for fleet payments
  reference?: string,
  paid_at?: string,         // RFC3339; omit → NOW()
}
```

---

### Phase F5 — Cash & Expenses

**Target roles:** All roles (scope varies)

```ts
// POST /expenses
{
  station_id?: string,      // omit for cashiers (auto-scoped via JWT station_id)
  shift_id?: string,
  category_id: string,      // UUID from GET /expenses/categories
  amount: number,           // z.number().positive()
  description: string,      // required
  receipt_ref?: string,
  paid_from: PaidFrom,      // 'petty_cash' | 'bank'
  authorised_by?: string,
}

// POST /cash/replenishments
{ station_id?, amount: number, reason?: string }

// POST /cash/deposits
{ station_id?, shift_id?, amount: number, bank_name: string, slip_ref: string,
  deposited_at?: string, notes?: string }

// POST /cash/funds  (init petty cash)
{ station_id: string, auth_limit: number }   // auth_limit >= 0

// PATCH /cash/funds  (update limit)
{ auth_limit: number }
```

Replenishment workflow:
```
cashier requests → status: pending
manager approves (POST /cash/replenishments/{id}/approve) → status: approved
manager rejects  (POST /cash/replenishments/{id}/reject)  → status: rejected
```

Handle 409 on approve/reject: "Replenishment is not pending" — reload and show current status.

---

### Phase F6 — Stock Reconciliation

**Target roles:** Station Manager, Branch Manager, Auditor (approve/reject)

```ts
// POST /reconciliation
{
  tank_id: string,       // UUID — tank must have an opening dip at period_start
  period_start: string,  // RFC3339
  period_end: string,    // RFC3339
}
// 422 "no opening dip" → prompt user to record a dip first

// POST /reconciliation/{id}/shrinkage
{
  category: ShrinkageCategory,   // 'evaporation' | 'measurement_error' | 'theft' | 'other'
  litres: number,                // z.number().min(0)
  notes?: string,
}
```

Status workflow → button visibility:

| Status | Actions shown |
|--------|--------------|
| `draft` | [Submit for Review] |
| `submitted` | [Approve] [Reject] (auditor/manager only) |
| `approved` | none |
| `rejected` | none (create new) |

Recharts `LineChart` for variance trend (`GET /reconciliation/variance-trend?tank_id=&months=12`):
- X-axis: month string
- Lines: `theoretical_vol`, `actual_vol`
- Area fill shows variance visually

---

### Phase F7 — Suppliers & Purchase Orders

**Target roles:** Station Manager (create/submit), Branch Manager (approve/reject)

#### Purchase Orders

```ts
// POST /purchase-orders
{
  station_id: string,
  supplier_id: string,
  expected_delivery_date?: string,   // RFC3339
  line_items: Array<{
    tank_id: string,
    fuel_product: FuelProduct,       // 'PMS' | 'AGO' | 'DPK'
    quantity_litres: number,         // z.number().positive()
    unit_price: number,              // z.number().positive()
  }>,   // min 1 item
}

// POST /purchase-orders/{id}/approve   or   /reject
{ notes?: string }
```

PO status → button visibility:

| Status | Buttons |
|--------|---------|
| `draft` | [Submit] |
| `submitted` | [Approve] [Reject] |
| `approved` | [Cancel] |
| `partially_delivered` | [Cancel] |
| `fully_delivered` | — |
| `cancelled` | — |
| `rejected` | — |

#### Supplier Invoices

```ts
// POST /supplier-invoices
{
  supplier_id: string,
  purchase_order_id?: string,
  invoice_number: string,          // required + unique
  invoice_date: string,            // RFC3339
  due_date: string,                // RFC3339
  total_amount: number,            // z.number().positive()
  notes?: string,
}

// POST /supplier-invoices/{id}/pay
{
  amount: number,                          // z.number().positive(); ≤ balance_due
  payment_method: SupplierPaymentMethod,   // 'cash' | 'mpesa' | 'bank_transfer' | 'cheque'
  reference?: string,
  paid_at?: string,                        // RFC3339; omit → NOW()
}
// 422 "invoice already paid" → disable pay button, show "Paid" badge
```

Aging report (`GET /supplier-invoices/reports/aging`) — TanStack Table with
columns: supplier, invoice #, due date, balance due, days overdue (coloured: green/amber/red).

---

### Phase F8 — Financial Management

**Target roles:** Super Admin, Org Admin, Branch Manager

```ts
// GET /financials/pl?station_id=&from=&to=
// Response: StationPL with products[] breakdown

// GET /financials/export?station_id=&from=&to=
// Response: CSV file download (use <a href="/api/proxy/financials/export?...">)

// POST /financials/periods/lock
{ station_id?, period_month: string, notes?: string }
// period_month format: "2026-02"
```

P&L page: Recharts `BarChart` (stacked) — one bar per `fuel_product`, segments for
`revenue`, `cogs`, `gross_profit`. Summary cards: total revenue, gross margin %, net margin %.

---

### Phase F9 — Reports

**Target roles:** Super Admin, Org Admin, Branch Manager, Station Manager

All report pages share a common date-range filter component:

```ts
// Common filter shape (query params)
{ station_id?: string, branch_id?: string, from?: string, to?: string }

// Output dates as RFC3339: new Date(picker).toISOString()
// Never send locale date strings like "02/28/2026"
```

| Page | Chart type | API |
|------|-----------|-----|
| Daily sales | Recharts `BarChart` by day | `GET /reports/daily` |
| Pump performance | TanStack Table | `GET /reports/pumps` |
| Wet stock summary | TanStack Table | `GET /reports/stock` |
| Drive-offs | TanStack Table + total KES | `GET /reports/drive-offs` |
| Station comparison | TanStack Table | `GET /reports/stations/comparison` |
| Station ranking | Ranked list / bar chart | `GET /reports/stations/ranking` |
| Branch P&L | Summary cards + table | `GET /reports/branch/pl` |
| Org P&L | Summary cards + table | `GET /reports/org/pl` |
| Product mix | Recharts `PieChart` | `GET /reports/product-mix` |
| Top fleet customers | TanStack Table | `GET /reports/fleet/top-customers` |
| Attendant performance | TanStack Table | `GET /reports/attendant` |
| Throughput trend | Recharts `LineChart` | `GET /reports/throughput-trend?months=12` |
| Stock variance comparison | TanStack Table | `GET /reports/stock/variance-comparison` |

---

### Phase F10 — Notifications & Settings

**Target roles:** All roles

#### Notification inbox — `app/(dashboard)/notifications/`

- `GET /notify?unread=true&limit=50` — filter toggle for unread
- `POST /notify/{notifID}/read` — mark individual read
- `POST /notify/read-all` — bulk mark read
- `POST /notify/{notifID}/escalate` — escalate to manager (422 if already at top)

Topbar bell badge: polls `GET /notify?unread=true&limit=5` every 30 seconds.
Show count badge if `data.length > 0`.

#### Preferences — `app/(dashboard)/notifications/preferences/`

```ts
// PUT /notify/preferences
{
  sms?: boolean,
  email?: boolean,
  digest?: boolean,          // true = batch into daily email at 07:00 UTC
  phone?: string,            // override; falls back to users.phone
  email_addr?: string,       // override; falls back to users.email
}
```

#### Suppression windows — `app/(dashboard)/notifications/suppression/`

```ts
// POST /notify/suppression-windows
{
  station_id?: string,   // omit for org-wide suppression
  label: string,         // required
  starts_at: string,     // RFC3339 required
  ends_at: string,       // RFC3339 required; must be after starts_at
}

// DELETE /notify/suppression-windows/{winID}  → 204 No Content
```

#### Audit log — `app/(dashboard)/audit/`

```
GET /audit?entity_type=<string>&entity_id=<uuid>&limit=100
```

TanStack Table with columns: timestamp, actor, action, entity type, entity ID.
Filter dropdowns for `entity_type` (sale, shift, user, po, invoice, etc.).

#### Settings — `app/(dashboard)/settings/`

- Change password: `POST /auth/change-password` — `{ old_password, new_password }`
  (same Zod password policy as create)
- Change PIN: `POST /auth/change-pin` — `{ old_pin, new_pin }` (Zod: `/^\d{4,6}$/`)

---

## Role-Based Navigation Guard

| Route | super_admin | org_admin | branch_mgr | station_mgr | cashier |
|-------|:-----------:|:---------:|:----------:|:-----------:|:-------:|
| `/pos` | — | — | — | ✓ | ✓ |
| `/shifts` | — | — | ✓ | ✓ | ✓ |
| `/stock/*` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `/reports/*` | ✓ | ✓ | ✓ | ✓ | — |
| `/fleet/*` | ✓ | ✓ | ✓ | ✓ | — |
| `/expenses/*` + `/cash/*` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `/reconciliation/*` | ✓ | ✓ | ✓ | ✓ | — |
| `/financials/*` | ✓ | ✓ | ✓ | — | — |
| `/suppliers/*` + `/purchase-orders/*` + `/supplier-invoices/*` | ✓ | ✓ | ✓ | ✓ | — |
| `/users/*` | ✓ | ✓ | — | — | — |
| `/stations/*` | ✓ | ✓ | — | — | — |
| `/audit` | ✓ | ✓ | ✓ | — | — |
| `/notifications/*` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `/settings` | ✓ | ✓ | — | — | — |

---

## Cross-Validation Reference

### Field name conventions
- All JSON request keys use `snake_case` — form field names must match exactly
- UUIDs sent as plain strings: `station_id: "6ba7b810-9dad-11d1-80b4-00c04fd430c8"`
- Monetary amounts always sent as `number` (not string)
- Dates always sent as RFC3339: `new Date(picker.value).toISOString()`
- Never send locale-formatted strings like `"02/28/2026"`

### Dropdown enum values (case-sensitive — must match backend `CHECK` constraints)

```ts
export const FUEL_PRODUCTS            = ['PMS', 'AGO', 'DPK'] as const
export const PAYMENT_METHODS          = ['cash', 'mpesa', 'card', 'credit'] as const
export const SHRINKAGE_CATEGORIES     = ['evaporation', 'measurement_error', 'theft', 'other'] as const
export const EXPENSE_PAID_FROM        = ['petty_cash', 'bank'] as const
export const SUPPLIER_PAYMENT_METHODS = ['cash', 'mpesa', 'bank_transfer', 'cheque'] as const
export const NOTIFICATION_CATEGORIES  = ['info', 'warning', 'alert'] as const
export const USER_ROLES               = ['super_admin', 'org_admin', 'branch_manager',
                                         'station_manager', 'cashier', 'auditor'] as const
```

### Null vs omit for optional number fields
- `tx_limit_litres`, `daily_limit_litres` on vehicles: send `null` to clear the limit,
  omit the key to leave unchanged
- `credit_limit: 0` means unlimited (not null)

---

## Vercel Deployment

**Environment variables (per Vercel project):**

```
BACKEND_URL=https://api.yourdomain.com   # Go API base URL (no trailing slash)
NEXT_PUBLIC_TENANT=acme                  # Tenant slug — shown in X-Tenant header
COOKIE_SECRET=<random 32-byte string>    # Signs the httpOnly session cookie
```

**Multi-tenant:** Deploy one Vercel project per tenant. Set `NEXT_PUBLIC_TENANT` to the
tenant slug. Point `BACKEND_URL` at the shared Go API server.

**No `vercel.json` needed** — Next.js 15 App Router is natively supported.

---

## Verification Checklist

Run through this after completing each phase:

- [ ] Manager login → JWT cookie set (httpOnly, not readable from browser JS)
- [ ] Cashier PIN login → redirect to `/pos`, `station_id` scoped in cookie
- [ ] Proxy route: all requests include `X-Tenant` + `Authorization` headers
- [ ] POS credit sale: `fleet_account_id` field appears only when `payment_method = 'credit'`
- [ ] POS 422 "credit limit exceeded" → inline error on amount field
- [ ] Shift: opening second shift while one is open → 409 shown as "Shift already open"
- [ ] Enum dropdowns: values exactly match backend (e.g. `'PMS'` not `'Pms'`)
- [ ] Date pickers: send `toISOString()` — never locale strings like `"28/02/2026"`
- [ ] Amount inputs: parsed as `number` before sending — never `string`
- [ ] Role guard: `/pos` redirects if role is `branch_manager` or above
- [ ] Role guard: `/users` redirects if role is `station_manager` or `cashier`
- [ ] Notification bell: updates within 30 s of new notification arriving
- [ ] Audit log: filters by `entity_type` and `entity_id` work correctly
- [ ] CSV export: `GET /financials/export` triggers file download
- [ ] ROADMAP-FRONTEND.md reviewed and matches this document ✅
