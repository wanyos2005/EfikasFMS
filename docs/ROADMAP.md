# Fuel Station ERP — Development Roadmap & Checklist
> Single source of truth for build progress. Check off items as they are completed.
> Last updated: 2026-02-28

---

## Stack

| Layer | Technology |
|---|---|
| API | Go (Golang) |
| Database | Azure PostgreSQL Flexible Server (schema-per-tenant) |
| Cache / Jobs | Redis (containerised) + Redis Streams |
| Auth | Azure Entra ID (managers) + internal PIN (cashiers) |
| Secrets | Azure Key Vault |
| Files | Azure Blob Storage |
| Registry | Azure Container Registry |
| Hosting | Azure Container Apps (Go API + Redis containers) |
| SMS | Africa's Talking API |
| Email | Resend.com (Module 2.7) / SendGrid (legacy) |

---

## Go Project Structure

```
fuel-erp/
├── cmd/
│   └── api/            # main.go entry point
├── internal/
│   ├── auth/           # JWT, PIN, session logic
│   ├── config/         # env + Key Vault loader
│   ├── db/             # pgx pool, migrations
│   ├── middleware/      # tenant routing, auth, logging
│   ├── modules/
│   │   ├── org/        # 1.1 org/branch/station
│   │   ├── users/      # 1.2 users + roles
│   │   ├── shifts/     # 1.3 shift management
│   │   ├── pumps/      # 1.4 pump & meter
│   │   ├── pricing/    # 1.5 pricing
│   │   ├── pos/        # 1.6 POS
│   │   ├── stock/      # 1.7 wet stock
│   │   ├── reports/    # 1.8 reports
│   │   └── notify/     # 1.9 notifications + audit
│   ├── redis/          # Redis client + streams
│   └── worker/         # background job workers
├── migrations/         # SQL migration files
├── Dockerfile
├── docker-compose.yml
└── go.mod
```

---

## Stage 0 — Project Scaffold & Infrastructure

- [ ] 0.1 Initialise Go module (`go mod init`)
- [ ] 0.2 Create folder structure per layout above
- [ ] 0.3 `Dockerfile` for Go API
- [ ] 0.4 `docker-compose.yml` for local dev (PostgreSQL + Redis)
- [ ] 0.5 Environment variable loading (`.env` / Key Vault adapter)
- [ ] 0.6 Database connection pool (`pgx`)
- [ ] 0.7 Redis client connection
- [ ] 0.8 Schema migration tooling (`golang-migrate` or `goose`)
- [ ] 0.9 Tenant middleware (schema routing per request)
- [ ] 0.10 HTTP router (`chi` or `fiber`)
- [ ] 0.11 Structured logging (`zerolog` or `slog`)
- [ ] 0.12 Health check endpoint (`GET /health`)
- [ ] 0.13 Global error handler + response envelope
- [ ] 0.14 Add `source` field (`manual`/`controller`) to all meter reading + POS transaction tables **from day one**

---

## Phase 1 — Foundation
> Target: 0–20 stations (pilot). All 9 modules must be complete before Phase 2 begins.

### Module 1.1 — Organisation, Branch & Station Management ✅
- [x] DB schema: `tenants` (public), `branches`, `stations`, `pumps`, `nozzles`, `audit_log` (tenant schema)
- [x] CRUD APIs for all hierarchy levels
- [x] Fuel product assignment per nozzle (PMS, AGO, DPK)
- [x] Station profile (address, GPS, licence number, hours, receipt config)
- [x] Activate / deactivate nodes via PATCH `is_active`
- [x] Tenant data isolation — schema-per-tenant, search_path set per request
- [x] Audit log for all structural changes (immutable, write-only)

### Module 1.2 — User Management & Access Control ✅
- [x] Roles: Super Admin, Org Admin, Branch Manager, Station Manager, Cashier, Auditor
- [x] Role scoped to hierarchy level (scope_id on user; station assignment for cashiers)
- [x] User profile: name, phone, email, employee ID, assigned station(s)
- [x] PIN-based login for cashiers + password-based login for managers
- [x] Strong password policy enforcement (min 8 chars, upper, lower, digit, special)
- [x] Account lockout after N failed attempts (configurable max_attempts)
- [x] Force PIN/password reset on first login (must_change_credential flag)
- [x] Session expiry per role (JWT with configurable expiry hours)
- [ ] Multi-session control (optional single-session restriction) — deferred to Phase 2
- [x] User activity log (login, logout, every action + IP) — activity_log table
- [x] Deactivate without deletion (is_active flag, PATCH /users/{id})

### Module 1.3 — Shift Management ✅
- [x] Open shift: cashier, opening float, opening meter readings per nozzle
- [x] Close shift: closing cash, declared sales, shift summary
- [x] Reopen closed shift (POST /shifts/{id}/reopen)
- [x] Shift statuses: open → closed
- [ ] Auto-calculate variance (expected vs. declared cash) — deferred to Phase 2
- [ ] Variance threshold config + alert on breach — deferred to Phase 2
- [ ] Multiple attendants per shift — deferred to Phase 2

### Module 1.4 — Pump & Meter Management ✅
- [x] Opening/closing totalizer readings per nozzle per shift
- [x] source field on every reading (manual/controller) — from day one
- [x] Pump downtime log (reason, start/end time)
- [x] Historical reading log per nozzle (GET /pumps/{id}/readings)
- [ ] Volume dispensed auto-calculation in shift report — deferred to Phase 2
- [ ] Nozzle calibration test log — deferred to Phase 2

### Module 1.5 — Pricing Management ✅
- [x] Set pump price per product (immediate, auto-approved for super_admin)
- [x] Schedule future price change (effective_at datetime)
- [x] Approval workflow: pending → approved (POST /pricing/approve/{changeID})
- [x] Full price history per product (all rows kept, status: active/superseded)
- [ ] Broadcast price change across branch/org — deferred to Phase 2
- [ ] Cost price per product per delivery — deferred to Phase 2
- [ ] Non-fuel product price catalogue — deferred to Phase 2

### Module 1.6 — Point of Sale (POS) ✅
- [x] Fuel sale by volume + unit price
- [x] Payment methods: Cash, M-Pesa, Card, Credit
- [x] Receipt generation (receipt_number auto-incremented)
- [x] Receipt reprint by transaction ID (GET /pos/sales/{id}/receipt)
- [x] Void with reason (never deleted, status → voided)
- [x] Drive-off recording (vehicle reg + nozzle)
- [x] Transaction reference number per sale
- [ ] Fuel sale by amount — deferred to Phase 2
- [ ] Split payment — deferred to Phase 2
- [ ] Discount with manager auth — deferred to Phase 2
- [ ] POS locked to active shift (enforcement at client layer) — deferred to Phase 2

### Module 1.7 — Wet Stock & Inventory Management ✅
- [x] Tank config: ID, product, capacity (managers supply station_id; cashiers auto-scoped)
- [x] Dip readings on demand (POST /stock/dips)
- [x] Dip history per tank (GET /stock/tanks/{id}/dips)
- [x] Fuel delivery recording (supplier, delivery note, quantity)
- [x] Delivery log per station (GET /stock/deliveries)
- [ ] Dip chart management (cm → litres calibration) — deferred to Phase 2
- [ ] Theoretical stock / wet stock variance — deferred to Phase 2
- [ ] Water dip / contamination alert — deferred to Phase 2
- [ ] Low stock alert at reorder level — deferred to Phase 2

### Module 1.8 — Operational Reporting ✅
- [x] Shift Report (sales breakdown + drive-offs per shift)
- [x] Daily Sales Summary per station (GET /reports/daily?date=)
- [x] Pump Performance Report per nozzle (GET /reports/pumps?from=&to=)
- [x] Wet Stock Summary per station (GET /reports/stock)
- [x] Drive-Off Log (GET /reports/drive-offs?from=&to=)
- [ ] Cash Declaration Report — deferred to Phase 2
- [ ] Delivery Log report — deferred to Phase 2
- [ ] Export to PDF + Excel/CSV — deferred to Phase 2

### Module 1.9 — Notifications & Audit Log ✅
- [x] In-app notification centre (per-user inbox, unread filter)
- [x] Immutable audit log (write-only, entity_type/entity_id/actor_id/payload)
- [x] Audit log search/filter by entity_type, entity_id (GET /audit)
- [ ] SMS via Africa's Talking — deferred to Phase 2
- [ ] Email alerts — deferred to Phase 2
- [ ] Notification preferences per user — deferred to Phase 2
- [ ] Audit log CSV export — deferred to Phase 2

---

## Phase 2 — Business Layer
> Target: 20–100 stations. Requires all Phase 1 modules complete and in production.

### Module 2.1 — Fleet Account & Credit Customer Management ✅
- [x] Fleet account CRUD (company, credit limit, billing cycle)
- [x] Vehicle assignment per account (reg, make, model, fuel type, driver)
- [x] Virtual auth codes per vehicle (auto-generated 8-char if not supplied; unique index)
- [x] Per-vehicle restrictions (litres/tx, fuel type mismatch returns 422)
- [ ] Per-vehicle daily litre limit enforcement — deferred
- [ ] Per-account daily spend cap — deferred
- [x] Real-time credit balance tracking (current_balance on fleet_accounts)
- [x] Credit utilisation % (credit_utilisation_pct computed on GET)
- [x] Credit limit block at 100% (ChargeAccount returns ErrCreditLimitExceeded → 422)
- [ ] Credit limit warning at 80% — deferred
- [x] Invoice generation per billing cycle (invoice_number: INV-000001 sequence)
- [x] Payment recording against invoices (full/partial; status: unpaid→partial→paid)
- [x] Account statement (credit sales history with vehicle registration)
- [ ] Overdue invoice flagging (status auto-update to overdue) — deferred
- [x] Account suspension (POST /fleet/accounts/{id}/suspend; blocks credit sales → 403)

### Module 2.2 — Cash & Expense Management ✅
- [x] Petty cash fund per station (current_balance, auth_limit; POST /cash/funds to init/upsert)
- [x] Expense recording (category, amount, description, receipt_ref, paid_from, authorised_by; auto-debits fund)
- [x] Petty cash replenishment request + approval workflow (pending→approved/rejected; credits fund on approval)
- [x] Bank deposit recording (amount, bank_name, slip_ref, deposited_at; linked to shift)
- [x] Cash reconciliation per shift (opening + cash_sales - expenses - deposits = expected; variance vs actual closing)
- [x] Cash movement log (UNION of shift opens/closes, cash sales, expenses, deposits, replenishments; chronological)
- [x] Configurable expense categories per org (7 seeded defaults; POST /expenses/categories to add custom)
- [x] Monthly expense summary per station per category (GET /cash/summary?station_id=&month=2026-02)

### Module 2.3 — Advanced Wet Stock Reconciliation ✅
- [x] Monthly wet stock reconciliation report per tank (GET /reconciliation + variance_trend)
- [x] Cumulative variance trend charting (GET /reconciliation/variance-trend?tank_id=&months=)
- [x] Shrinkage category analysis (evaporation / measurement error / theft / other) — POST /reconciliation/{id}/shrinkage
- [x] Supplier delivery performance tracking (GET /reconciliation/supplier-performance + cost_price_per_litre on deliveries)
- [ ] Tank calibration alert (consistent variance pattern) — deferred to Phase 3
- [x] Period reconciliation lock (Station Manager submits → Branch Manager approves)
- [x] Year-to-date shrinkage cost (litres × cost price) — GET /reconciliation/ytd-cost

### Module 2.4 — Financial Management & Station P&L ✅
- [x] Revenue recognition per product per period
- [x] Cost of goods sold per product (delivery-based weighted average)
- [x] Gross profit per product and per station
- [x] Operating expenses per station (from 2.2)
- [x] Net operating profit per station per period
- [x] Outstanding debtors balance
- [x] Cash collected vs. revenue billed
- [x] VAT tracking (output VAT, input VAT, net payable)
- [x] Accounting export — CSV journal entries (QuickBooks/Sage/Xero compatible)
- [x] Financial period lock (soft lock; hard enforcement deferred to Phase 3)

### Module 2.5 — Management & Cross-Station Reporting ✅
- [x] Cross-station sales comparison (revenue + volume side by side)
- [x] Branch-level P&L (aggregate of stations)
- [x] Organisation-level P&L (aggregate of branches)
- [x] Station ranking (by revenue, volume, margin)
- [x] Product mix analysis (PMS vs. AGO vs. DPK %)
- [x] Top fleet customers by volume (cross-station)
- [x] Attendant performance report (with drive-offs)
- [x] 12-month rolling throughput trend per station
- [x] Wet stock variance comparison across stations
- [x] All reports filterable by branch, station, product, date range
- [ ] Scheduled report delivery (daily/weekly/monthly email) — deferred to Module 2.7

### Module 2.6 — Supplier & Purchase Order Management ✅
- [x] Supplier master record (company, contact, account, tax_id, is_active)
- [x] Purchase order creation per product per tank (PO number: PO-YYYY-NNNNN)
- [x] PO approval workflow: draft → submitted → approved → partially_delivered | fully_delivered
- [x] PO rejection (submitted → rejected) and cancellation (draft | submitted → cancelled)
- [x] Match delivery to open PO (volume-based variance; <5% → matched, else → variance)
- [x] Automatic PO status transition on delivery (partially_delivered → fully_delivered when all line items satisfied)
- [x] Supplier invoice recording (manual, optionally linked to PO)
- [x] Payment recording against invoices (full/partial; status: unpaid→partial→paid)
- [x] Outstanding PO report (submitted, approved, partially_delivered)
- [x] Supplier invoice aging report (unpaid/overdue per supplier)
- [x] Delivery schedule calendar — served by GET /purchase-orders?status=approved (no extra endpoint needed)

### Module 2.7 — Enhanced Notifications & Alert Engine ✅
- [x] Additional Phase 2 alert types (overdue invoice, payment received, PO delivered, etc.)
- [x] Alert escalation (unacknowledged critical alert → next management level after 4 hours)
- [x] SMS / email retry (up to 3 retries before marking failed; no_credentials when keys absent)
- [x] Notification delivery status tracking (channel, delivery_status, attempts, last_attempt_at, escalated)
- [x] Alert suppression windows (maintenance periods; org-wide or per-station)
- [x] Alert digest option (daily batch email for non-urgent alerts at 07:00 UTC)
- [x] Per-user notification preferences (in_app always on; SMS/email/digest opt-in)
- [x] Background worker (retry, escalation, digest, hourly overdue-invoice check)
- [x] Cross-module hook: suppliers payment confirmed → actor notified via SendAlert()
- [x] Email via Resend.com; SMS via Africa's Talking (graceful no_credentials fallback)

---

## Frontend — Web Application (fuel-erp-web)
> Separate Next.js 15 + TypeScript repo. Full build guide: [ROADMAP-FRONTEND.md](ROADMAP-FRONTEND.md)

| Phase | Focus | Status |
|-------|-------|--------|
| F1 | Foundation: scaffold, auth, API proxy, dashboard shell | [ ] |
| F2 | Core station ops: shifts, POS, stock tanks/dips/deliveries | [ ] |
| F3 | People & org: users, stations, pumps, nozzles | [ ] |
| F4 | Fleet: credit accounts, vehicles, invoices | [ ] |
| F5 | Cash & expenses: petty cash, replenishments, deposits | [ ] |
| F6 | Stock reconciliation: recon workflow, variance charts | [ ] |
| F7 | Suppliers & POs: supplier management, PO workflow, invoices | [ ] |
| F8 | Financial management: P&L, debtors, period lock | [ ] |
| F9 | Reports: all 11 report pages + charts | [ ] |
| F10 | Notifications & settings: inbox, preferences, suppression | [ ] |

**Stack:** Next.js 15, TypeScript, Tailwind CSS, shadcn/ui, TanStack Query + Table, Recharts, Vercel
**Auth:** JWT httpOnly cookie via Next.js Route Handler proxy (`X-Tenant` + `Authorization` forwarded)

---

## Phase 3 — Scale & Intelligence
> Target: 100+ stations. Requires all Phase 1 + Phase 2 complete and stable.

### Module 3.1 — Pump Controller Hardware Integration
- [ ] Support Gilbarco, Wayne, Tokheim protocols (TCP/IP + RS-232/RS-485)
- [ ] Go station agent (lightweight, runs on local PC or Raspberry Pi)
- [ ] Real-time dispenser transaction capture (nozzle, volume, amount, timestamp)
- [ ] Automatic controller vs. POS volume reconciliation
- [ ] Shift open/close triggered by controller data
- [ ] Fallback to manual entry on agent disconnect
- [ ] Agent health dashboard (status + last heartbeat per station)

### Module 3.2 — Mobile Application — Station Manager
- [ ] Dashboard: shift status, tank levels, today's sales
- [ ] Push notifications for critical alerts
- [ ] Shift approval and closure authorisation from mobile
- [ ] Price change approval from mobile
- [ ] Void authorisation from mobile
- [ ] Wet stock dip reading entry from mobile
- [ ] Fleet account quick view
- [ ] Key reports on mobile (daily sales, shift, stock)
- [ ] Offline mode (24h cache, queue approvals, sync on reconnect)
- [ ] Biometric login (fingerprint / face ID)

### Module 3.3 — Advanced Analytics & Business Intelligence
- [ ] Wet stock anomaly detection (ML on historical variance)
- [ ] Demand forecasting (per product per station)
- [ ] Revenue trend analysis (12/24-month rolling)
- [ ] Attendant anomaly detection (statistical cash variance)
- [ ] Product margin optimisation suggestions
- [ ] Fleet customer churn risk detection
- [ ] Executive dashboard (KPI single-screen view)
- [ ] Custom report builder (no-code, for Org Admins)
- [ ] Data export API (for Power BI / Tableau)

### Module 3.4 — Offline Station Operation
- [ ] Local transaction queue (minimum 8h capacity)
- [ ] Automatic sync on reconnect (chronological order)
- [ ] Conflict resolution (flag conflicts, don't silently override)
- [ ] Offline price caching
- [ ] Offline user authentication (cached credentials)
- [ ] Connectivity status indicator on POS
- [ ] Post-sync reconciliation report

### Module 3.5 — SaaS Administration Console
- [ ] Tenant onboarding workflow (provision + default admin + setup email < 5 min)
- [ ] Subscription plan management (Starter / Growth / Enterprise)
- [ ] Feature flag control per tenant
- [ ] Platform health dashboard (tenants, stations, API volumes, error rate)
- [ ] Support impersonation (logged + tenant notified)
- [ ] Automated tenant data isolation audit
- [ ] Platform-wide announcement broadcast
- [ ] Billing integration (Stripe)
- [ ] Tenant offboarding (data export → archive)
- [ ] API usage monitoring + rate limiting per tenant

### Module 3.6 — Enterprise Reliability & Compliance
- [ ] Automated daily DB backups (35-day point-in-time restore)
- [ ] Geo-redundant backup storage (secondary Azure region)
- [ ] Disaster recovery runbook (tested, < 4h restoration)
- [ ] Data residency configuration per tenant
- [ ] GDPR compliance mode (access requests, right to erasure, DPA)
- [ ] SOC 2 Type II readiness documentation
- [ ] Penetration testing scope definition
- [ ] SLA uptime monitoring + reporting (99.9% per tenant)
- [ ] Incident management + public status page
- [ ] TLS 1.3 in transit + AES-256 at rest

---

## Key Architectural Rules (never break these)

1. **`source` field on every meter reading and POS transaction** — values: `manual` | `controller`. Set from day one.
2. **Tenant isolation** — every DB query must be scoped to the tenant schema. No cross-tenant data ever.
3. **Audit log is write-only** — no update or delete permitted at any level, including Super Admin.
4. **Theoretical stock and actual stock are always calculated independently** — never allow one to overwrite the other.
5. **No shift, no sale** — POS must be locked to an open shift at all times.
6. **Voids are never deleted** — only marked void with manager auth + reason.
7. **Phase gate rule** — no Phase 2 module starts until all Phase 1 modules are complete and tested. Same for Phase 3.
