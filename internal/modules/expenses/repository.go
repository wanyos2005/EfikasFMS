package expenses

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fuel-erp/internal/db"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// ─── Audit helper ─────────────────────────────────────────────────────────────

type auditEntry struct {
	EntityType string
	EntityID   string
	Action     string
	Payload    interface{}
	ActorID    string
	IPAddress  string
}

func writeAudit(ctx context.Context, conn *pgxpool.Conn, e auditEntry) {
	var payloadJSON []byte
	if e.Payload != nil {
		payloadJSON, _ = json.Marshal(e.Payload)
	}
	_, _ = conn.Exec(ctx,
		`INSERT INTO audit_log (entity_type, entity_id, action, payload, actor_id, ip_address)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		e.EntityType, e.EntityID, e.Action, payloadJSON, e.ActorID, e.IPAddress,
	)
}

// ─── Expense categories ───────────────────────────────────────────────────────

func (r *Repository) CreateCategory(ctx context.Context, tenant string, req CreateCategoryReq, userID, ip string) (*ExpenseCategory, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var c ExpenseCategory
	err = conn.QueryRow(ctx,
		`INSERT INTO expense_categories (name)
		 VALUES ($1)
		 RETURNING id, name, is_active, created_at, updated_at`,
		req.Name,
	).Scan(&c.ID, &c.Name, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert expense category: %w", err)
	}
	writeAudit(ctx, conn, auditEntry{EntityType: "expense_category", EntityID: c.ID, Action: "create", ActorID: userID, IPAddress: ip})
	return &c, nil
}

func (r *Repository) ListCategories(ctx context.Context, tenant string, activeOnly bool) ([]ExpenseCategory, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	q := `SELECT id, name, is_active, created_at, updated_at FROM expense_categories`
	if activeOnly {
		q += ` WHERE is_active = true`
	}
	q += ` ORDER BY name`

	rows, err := conn.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []ExpenseCategory
	for rows.Next() {
		var c ExpenseCategory
		if err := rows.Scan(&c.ID, &c.Name, &c.IsActive, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

func (r *Repository) UpdateCategory(ctx context.Context, tenant, id string, req UpdateCategoryReq, userID, ip string) (*ExpenseCategory, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var c ExpenseCategory
	err = conn.QueryRow(ctx,
		`UPDATE expense_categories SET
			name      = COALESCE($2, name),
			is_active = COALESCE($3, is_active),
			updated_at = NOW()
		 WHERE id = $1
		 RETURNING id, name, is_active, created_at, updated_at`,
		id, req.Name, req.IsActive,
	).Scan(&c.ID, &c.Name, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	writeAudit(ctx, conn, auditEntry{EntityType: "expense_category", EntityID: id, Action: "update", ActorID: userID, IPAddress: ip})
	return &c, nil
}

// ─── Petty cash funds ─────────────────────────────────────────────────────────

func (r *Repository) GetFund(ctx context.Context, tenant, stationID string) (*PettyCashFund, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var f PettyCashFund
	err = conn.QueryRow(ctx,
		`SELECT id, station_id, current_balance, auth_limit, created_at, updated_at
		 FROM petty_cash_funds WHERE station_id = $1`, stationID,
	).Scan(&f.ID, &f.StationID, &f.CurrentBalance, &f.AuthLimit, &f.CreatedAt, &f.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *Repository) InitFund(ctx context.Context, tenant string, req InitFundReq, userID, ip string) (*PettyCashFund, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var f PettyCashFund
	err = conn.QueryRow(ctx,
		`INSERT INTO petty_cash_funds (station_id, auth_limit)
		 VALUES ($1, $2)
		 ON CONFLICT (station_id) DO UPDATE
		   SET auth_limit = EXCLUDED.auth_limit, updated_at = NOW()
		 RETURNING id, station_id, current_balance, auth_limit, created_at, updated_at`,
		req.StationID, req.AuthLimit,
	).Scan(&f.ID, &f.StationID, &f.CurrentBalance, &f.AuthLimit, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("init petty cash fund: %w", err)
	}
	writeAudit(ctx, conn, auditEntry{EntityType: "petty_cash_fund", EntityID: f.ID, Action: "init", ActorID: userID, IPAddress: ip})
	return &f, nil
}

func (r *Repository) UpdateFundLimit(ctx context.Context, tenant, stationID string, req UpdateFundLimitReq, userID, ip string) (*PettyCashFund, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var f PettyCashFund
	err = conn.QueryRow(ctx,
		`UPDATE petty_cash_funds SET auth_limit = $2, updated_at = NOW()
		 WHERE station_id = $1
		 RETURNING id, station_id, current_balance, auth_limit, created_at, updated_at`,
		stationID, req.AuthLimit,
	).Scan(&f.ID, &f.StationID, &f.CurrentBalance, &f.AuthLimit, &f.CreatedAt, &f.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	writeAudit(ctx, conn, auditEntry{EntityType: "petty_cash_fund", EntityID: f.ID, Action: "update_limit", ActorID: userID, IPAddress: ip})
	return &f, nil
}

// ─── Expenses ─────────────────────────────────────────────────────────────────

func (r *Repository) CreateExpense(ctx context.Context, tenant string, req CreateExpenseReq, userID, ip string) (*Expense, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	paidFrom := req.PaidFrom
	if paidFrom == "" {
		paidFrom = "petty_cash"
	}

	var e Expense
	var shiftIDArg, authorisedByArg, employeeIDArg, coaAccountIDArg any
	if req.ShiftID != "" {
		shiftIDArg = req.ShiftID
	}
	if req.AuthorisedBy != "" {
		authorisedByArg = req.AuthorisedBy
	}
	if req.EmployeeID != "" {
		employeeIDArg = req.EmployeeID
	}
	if req.COAAccountID != "" {
		coaAccountIDArg = req.COAAccountID
	}

	err = conn.QueryRow(ctx,
		`INSERT INTO expenses
			(station_id, shift_id, category_id, amount, description, receipt_ref,
			 paid_from, recorded_by, authorised_by, employee_id, coa_account_id)
		 VALUES ($1, $2, $3, $4, $5, NULLIF($6,''), $7, $8, $9, $10, $11)
		 RETURNING id, station_id, shift_id, category_id, amount, description,
		           COALESCE(receipt_ref,''), paid_from, recorded_by, authorised_by,
		           employee_id, coa_account_id, created_at, updated_at`,
		req.StationID, shiftIDArg, req.CategoryID, req.Amount, req.Description,
		req.ReceiptRef, paidFrom, userID, authorisedByArg, employeeIDArg, coaAccountIDArg,
	).Scan(
		&e.ID, &e.StationID, &e.ShiftID, &e.CategoryID, &e.Amount, &e.Description,
		&e.ReceiptRef, &e.PaidFrom, &e.RecordedBy, &e.AuthorisedBy,
		&e.EmployeeID, &e.COAAccountID, &e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert expense: %w", err)
	}

	// Fetch category name for response
	_ = conn.QueryRow(ctx, `SELECT name FROM expense_categories WHERE id = $1`, e.CategoryID).Scan(&e.CategoryName)

	// Debit petty cash fund if applicable
	if paidFrom == "petty_cash" {
		_, _ = conn.Exec(ctx,
			`UPDATE petty_cash_funds SET current_balance = current_balance - $2, updated_at = NOW()
			 WHERE station_id = $1`,
			req.StationID, req.Amount,
		)
	}

	writeAudit(ctx, conn, auditEntry{EntityType: "expense", EntityID: e.ID, Action: "create", ActorID: userID, IPAddress: ip})
	return &e, nil
}

func (r *Repository) GetExpense(ctx context.Context, tenant, id string) (*Expense, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var e Expense
	err = conn.QueryRow(ctx,
		`SELECT e.id, e.station_id, e.shift_id, e.category_id, ec.name,
		        e.amount, e.description, COALESCE(e.receipt_ref,''), e.paid_from,
		        e.recorded_by, e.authorised_by, e.created_at, e.updated_at
		 FROM expenses e
		 JOIN expense_categories ec ON ec.id = e.category_id
		 WHERE e.id = $1`, id,
	).Scan(
		&e.ID, &e.StationID, &e.ShiftID, &e.CategoryID, &e.CategoryName,
		&e.Amount, &e.Description, &e.ReceiptRef, &e.PaidFrom,
		&e.RecordedBy, &e.AuthorisedBy, &e.CreatedAt, &e.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *Repository) ListExpenses(ctx context.Context, tenant, stationID, shiftID, categoryID, from, to string) ([]Expense, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	q := `SELECT e.id, e.station_id, e.shift_id, e.category_id, ec.name,
		         e.amount, e.description, COALESCE(e.receipt_ref,''), e.paid_from,
		         e.recorded_by, e.authorised_by, e.created_at, e.updated_at
		  FROM expenses e
		  JOIN expense_categories ec ON ec.id = e.category_id
		  WHERE e.station_id = $1`
	args := []interface{}{stationID}

	if shiftID != "" {
		args = append(args, shiftID)
		q += fmt.Sprintf(` AND e.shift_id = $%d`, len(args))
	}
	if categoryID != "" {
		args = append(args, categoryID)
		q += fmt.Sprintf(` AND e.category_id = $%d`, len(args))
	}
	if from != "" {
		args = append(args, from)
		q += fmt.Sprintf(` AND e.created_at >= $%d`, len(args))
	}
	if to != "" {
		args = append(args, to)
		q += fmt.Sprintf(` AND e.created_at < $%d`, len(args))
	}
	q += ` ORDER BY e.created_at DESC`

	rows, err := conn.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var expenses []Expense
	for rows.Next() {
		var e Expense
		if err := rows.Scan(
			&e.ID, &e.StationID, &e.ShiftID, &e.CategoryID, &e.CategoryName,
			&e.Amount, &e.Description, &e.ReceiptRef, &e.PaidFrom,
			&e.RecordedBy, &e.AuthorisedBy, &e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			return nil, err
		}
		expenses = append(expenses, e)
	}
	return expenses, rows.Err()
}

// ─── Cash replenishments ──────────────────────────────────────────────────────

func (r *Repository) RequestReplenishment(ctx context.Context, tenant string, req RequestReplenishmentReq, userID, ip string) (*CashReplenishment, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var rep CashReplenishment
	err = conn.QueryRow(ctx,
		`INSERT INTO cash_replenishments (station_id, amount, reason, requested_by)
		 VALUES ($1, $2, NULLIF($3,''), $4)
		 RETURNING id, station_id, amount, COALESCE(reason,''), status,
		           requested_by, reviewed_by, reviewed_at, created_at, updated_at`,
		req.StationID, req.Amount, req.Reason, userID,
	).Scan(
		&rep.ID, &rep.StationID, &rep.Amount, &rep.Reason, &rep.Status,
		&rep.RequestedBy, &rep.ReviewedBy, &rep.ReviewedAt, &rep.CreatedAt, &rep.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert replenishment: %w", err)
	}
	writeAudit(ctx, conn, auditEntry{EntityType: "cash_replenishment", EntityID: rep.ID, Action: "request", ActorID: userID, IPAddress: ip})
	return &rep, nil
}

func (r *Repository) ReviewReplenishment(ctx context.Context, tenant, id string, approve bool, reviewerID, ip string) (*CashReplenishment, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// Check current status
	var currentStatus string
	var stationID string
	var amount float64
	err = conn.QueryRow(ctx,
		`SELECT status, station_id, amount FROM cash_replenishments WHERE id = $1`, id,
	).Scan(&currentStatus, &stationID, &amount)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if currentStatus != "pending" {
		return nil, ErrReplenishmentNotPending
	}

	newStatus := "rejected"
	if approve {
		newStatus = "approved"
	}

	var rep CashReplenishment
	err = conn.QueryRow(ctx,
		`UPDATE cash_replenishments SET
			status      = $2,
			reviewed_by = $3,
			reviewed_at = NOW(),
			updated_at  = NOW()
		 WHERE id = $1
		 RETURNING id, station_id, amount, COALESCE(reason,''), status,
		           requested_by, reviewed_by, reviewed_at, created_at, updated_at`,
		id, newStatus, reviewerID,
	).Scan(
		&rep.ID, &rep.StationID, &rep.Amount, &rep.Reason, &rep.Status,
		&rep.RequestedBy, &rep.ReviewedBy, &rep.ReviewedAt, &rep.CreatedAt, &rep.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("review replenishment: %w", err)
	}

	// Credit petty cash fund on approval
	if approve {
		_, _ = conn.Exec(ctx,
			`UPDATE petty_cash_funds SET current_balance = current_balance + $2, updated_at = NOW()
			 WHERE station_id = $1`,
			stationID, amount,
		)
	}

	action := "reject"
	if approve {
		action = "approve"
	}
	writeAudit(ctx, conn, auditEntry{EntityType: "cash_replenishment", EntityID: id, Action: action, ActorID: reviewerID, IPAddress: ip})
	return &rep, nil
}

func (r *Repository) ListReplenishments(ctx context.Context, tenant, stationID, statusFilter string) ([]CashReplenishment, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	q := `SELECT id, station_id, amount, COALESCE(reason,''), status,
		         requested_by, reviewed_by, reviewed_at, created_at, updated_at
		  FROM cash_replenishments WHERE station_id = $1`
	args := []interface{}{stationID}
	if statusFilter != "" {
		args = append(args, statusFilter)
		q += ` AND status = $2`
	}
	q += ` ORDER BY created_at DESC`

	rows, err := conn.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reps []CashReplenishment
	for rows.Next() {
		var rep CashReplenishment
		if err := rows.Scan(
			&rep.ID, &rep.StationID, &rep.Amount, &rep.Reason, &rep.Status,
			&rep.RequestedBy, &rep.ReviewedBy, &rep.ReviewedAt, &rep.CreatedAt, &rep.UpdatedAt,
		); err != nil {
			return nil, err
		}
		reps = append(reps, rep)
	}
	return reps, rows.Err()
}

// ─── Bank deposits ────────────────────────────────────────────────────────────

func (r *Repository) RecordDeposit(ctx context.Context, tenant string, req RecordDepositReq, userID, ip string) (*BankDeposit, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	depositedAt := time.Now()
	if req.DepositedAt != "" {
		if t, err := time.Parse(time.RFC3339, req.DepositedAt); err == nil {
			depositedAt = t
		}
	}

	var depositShiftIDArg interface{}
	if req.ShiftID != "" {
		depositShiftIDArg = req.ShiftID
	}

	var d BankDeposit
	err = conn.QueryRow(ctx,
		`INSERT INTO bank_deposits
			(station_id, shift_id, amount, bank_name, slip_ref, deposited_at, recorded_by, notes)
		 VALUES ($1, $2, $3, NULLIF($4,''), NULLIF($5,''), $6, $7, NULLIF($8,''))
		 RETURNING id, station_id, shift_id, amount, COALESCE(bank_name,''), COALESCE(slip_ref,''),
		           deposited_at, recorded_by, COALESCE(notes,''), created_at`,
		req.StationID, depositShiftIDArg, req.Amount, req.BankName, req.SlipRef, depositedAt, userID, req.Notes,
	).Scan(
		&d.ID, &d.StationID, &d.ShiftID, &d.Amount, &d.BankName, &d.SlipRef,
		&d.DepositedAt, &d.RecordedBy, &d.Notes, &d.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert bank deposit: %w", err)
	}
	writeAudit(ctx, conn, auditEntry{EntityType: "bank_deposit", EntityID: d.ID, Action: "create", ActorID: userID, IPAddress: ip})
	return &d, nil
}

func (r *Repository) ListDeposits(ctx context.Context, tenant, stationID, from, to string) ([]BankDeposit, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	q := `SELECT id, station_id, shift_id, amount, COALESCE(bank_name,''), COALESCE(slip_ref,''),
		         deposited_at, recorded_by, COALESCE(notes,''), created_at
		  FROM bank_deposits WHERE station_id = $1`
	args := []interface{}{stationID}
	if from != "" {
		args = append(args, from)
		q += fmt.Sprintf(` AND deposited_at >= $%d`, len(args))
	}
	if to != "" {
		args = append(args, to)
		q += fmt.Sprintf(` AND deposited_at < $%d`, len(args))
	}
	q += ` ORDER BY deposited_at DESC`

	rows, err := conn.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deposits []BankDeposit
	for rows.Next() {
		var d BankDeposit
		if err := rows.Scan(
			&d.ID, &d.StationID, &d.ShiftID, &d.Amount, &d.BankName, &d.SlipRef,
			&d.DepositedAt, &d.RecordedBy, &d.Notes, &d.CreatedAt,
		); err != nil {
			return nil, err
		}
		deposits = append(deposits, d)
	}
	return deposits, rows.Err()
}

// ─── Cash reconciliation ──────────────────────────────────────────────────────

func (r *Repository) GetReconciliation(ctx context.Context, tenant, shiftID string) (*CashReconciliation, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// Fetch shift base data
	var stationID string
	var openingCash float64
	var closingCash *float64
	err = conn.QueryRow(ctx,
		`SELECT station_id, opening_cash, closing_cash FROM shifts WHERE id = $1`, shiftID,
	).Scan(&stationID, &openingCash, &closingCash)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("fetch shift: %w", err)
	}

	// Sum cash sales
	var cashSales float64
	_ = conn.QueryRow(ctx,
		`SELECT COALESCE(SUM(total_amount),0) FROM sales
		 WHERE shift_id=$1 AND payment_method='cash' AND status='completed'`, shiftID,
	).Scan(&cashSales)

	// Sum expenses
	var expensesTotal float64
	_ = conn.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount),0) FROM expenses WHERE shift_id=$1`, shiftID,
	).Scan(&expensesTotal)

	// Sum bank deposits
	var depositsTotal float64
	_ = conn.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount),0) FROM bank_deposits WHERE shift_id=$1`, shiftID,
	).Scan(&depositsTotal)

	expected := openingCash + cashSales - expensesTotal - depositsTotal

	rec := &CashReconciliation{
		StationID:    stationID,
		ShiftID:      shiftID,
		OpeningCash:  openingCash,
		CashSales:    cashSales,
		Expenses:     expensesTotal,
		BankDeposits: depositsTotal,
		ExpectedCash: expected,
	}

	if closingCash != nil {
		v := *closingCash - expected
		rec.ActualCash = closingCash
		rec.Variance = &v
	}

	return rec, nil
}

// ─── Cash movement log ────────────────────────────────────────────────────────

func (r *Repository) ListMovements(ctx context.Context, tenant, stationID, from, to string) ([]CashMovement, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	dateFilter := ""
	args := []interface{}{stationID}
	if from != "" {
		args = append(args, from)
		dateFilter += fmt.Sprintf(` AND ts >= $%d`, len(args))
	}
	if to != "" {
		args = append(args, to)
		dateFilter += fmt.Sprintf(` AND ts < $%d`, len(args))
	}

	q := fmt.Sprintf(`
		SELECT id, type, amount, description, reference, ts, recorded_by FROM (
			-- Shift opens
			SELECT id::text, 'shift_open' AS type, opening_cash AS amount,
			       'Shift opened' AS description, '' AS reference,
			       opened_at AS ts, cashier_id::text AS recorded_by
			FROM shifts WHERE station_id = $1 %s

			UNION ALL

			-- Cash sales (positive: cash in)
			SELECT s.id::text, 'cash_sale', s.total_amount,
			       s.fuel_product || ' sale ' || s.quantity_litres || 'L', s.receipt_number,
			       s.created_at, s.cashier_id::text
			FROM sales s
			JOIN shifts sh ON sh.id = s.shift_id
			WHERE sh.station_id = $1 AND s.payment_method = 'cash' AND s.status = 'completed' %s

			UNION ALL

			-- Expenses (negative: cash out)
			SELECT e.id::text, 'expense', -e.amount,
			       ec.name || ': ' || e.description, COALESCE(e.receipt_ref,''),
			       e.created_at, e.recorded_by::text
			FROM expenses e
			JOIN expense_categories ec ON ec.id = e.category_id
			WHERE e.station_id = $1 AND e.paid_from = 'petty_cash' %s

			UNION ALL

			-- Bank deposits (negative: cash out of station)
			SELECT id::text, 'deposit', -amount,
			       'Bank deposit' || CASE WHEN bank_name IS NOT NULL THEN ' to ' || bank_name ELSE '' END,
			       COALESCE(slip_ref,''), deposited_at, recorded_by::text
			FROM bank_deposits WHERE station_id = $1 %s

			UNION ALL

			-- Approved replenishments (positive: cash in to petty cash)
			SELECT id::text, 'replenishment', amount,
			       'Petty cash replenishment', '', reviewed_at, reviewed_by::text
			FROM cash_replenishments
			WHERE station_id = $1 AND status = 'approved' AND reviewed_at IS NOT NULL %s

			UNION ALL

			-- Shift closes
			SELECT id::text, 'shift_close', COALESCE(closing_cash, 0),
			       'Shift closed', '', closed_at, cashier_id::text
			FROM shifts WHERE station_id = $1 AND status = 'closed' %s
		) mv
		ORDER BY ts DESC`,
		dateFilter, dateFilter, dateFilter, dateFilter, dateFilter, dateFilter,
	)

	rows, err := conn.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("list movements: %w", err)
	}
	defer rows.Close()

	var movements []CashMovement
	for rows.Next() {
		var m CashMovement
		if err := rows.Scan(&m.ID, &m.Type, &m.Amount, &m.Description, &m.Reference, &m.Timestamp, &m.RecordedBy); err != nil {
			return nil, err
		}
		movements = append(movements, m)
	}
	return movements, rows.Err()
}

// ─── Monthly summary ──────────────────────────────────────────────────────────

func (r *Repository) GetMonthlySummary(ctx context.Context, tenant, stationID, month string) ([]MonthlyCategoryTotal, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// month format: "2026-02"
	rows, err := conn.Query(ctx, `
		SELECT ec.id, ec.name, COALESCE(SUM(e.amount),0), COUNT(e.id)
		FROM expense_categories ec
		LEFT JOIN expenses e ON e.category_id = ec.id
		  AND e.station_id = $1
		  AND TO_CHAR(e.created_at AT TIME ZONE 'UTC', 'YYYY-MM') = $2
		WHERE ec.is_active = true
		GROUP BY ec.id, ec.name
		ORDER BY SUM(e.amount) DESC NULLS LAST`,
		stationID, month,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var totals []MonthlyCategoryTotal
	for rows.Next() {
		var t MonthlyCategoryTotal
		if err := rows.Scan(&t.CategoryID, &t.CategoryName, &t.TotalAmount, &t.Count); err != nil {
			return nil, err
		}
		totals = append(totals, t)
	}
	return totals, rows.Err()
}
