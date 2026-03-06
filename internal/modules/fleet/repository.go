package fleet

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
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

// ─── Fleet accounts ───────────────────────────────────────────────────────────

func (r *Repository) CreateAccount(ctx context.Context, tenant string, req CreateAccountReq, userID, ip string) (*FleetAccount, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	cycle := req.BillingCycle
	if cycle == "" {
		cycle = "monthly"
	}

	var a FleetAccount
	err = conn.QueryRow(ctx, `
		INSERT INTO fleet_accounts (name, contact_person, contact_phone, contact_email, credit_limit, billing_cycle)
		VALUES ($1, NULLIF($2,''), NULLIF($3,''), NULLIF($4,''), $5, $6)
		RETURNING id, name, contact_person, contact_phone, contact_email,
		          credit_limit, billing_cycle, current_balance, is_suspended, is_active, created_at, updated_at`,
		req.Name, req.ContactPerson, req.ContactPhone, req.ContactEmail, req.CreditLimit, cycle,
	).Scan(
		&a.ID, &a.Name, &a.ContactPerson, &a.ContactPhone, &a.ContactEmail,
		&a.CreditLimit, &a.BillingCycle, &a.CurrentBalance,
		&a.IsSuspended, &a.IsActive, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert fleet account: %w", err)
	}
	computeUtilisation(&a)
	writeAudit(ctx, conn, auditEntry{EntityType: "fleet_account", EntityID: a.ID, Action: "create", ActorID: userID, IPAddress: ip})
	return &a, nil
}

func (r *Repository) GetAccount(ctx context.Context, tenant, id string) (*FleetAccount, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var a FleetAccount
	err = conn.QueryRow(ctx, `
		SELECT id, name, contact_person, contact_phone, contact_email,
		       credit_limit, billing_cycle, current_balance, is_suspended, is_active, created_at, updated_at
		FROM fleet_accounts WHERE id = $1`, id,
	).Scan(
		&a.ID, &a.Name, &a.ContactPerson, &a.ContactPhone, &a.ContactEmail,
		&a.CreditLimit, &a.BillingCycle, &a.CurrentBalance,
		&a.IsSuspended, &a.IsActive, &a.CreatedAt, &a.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	computeUtilisation(&a)
	return &a, nil
}

func (r *Repository) ListAccounts(ctx context.Context, tenant string, activeOnly bool) ([]FleetAccount, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	q := `SELECT id, name, contact_person, contact_phone, contact_email,
		         credit_limit, billing_cycle, current_balance, is_suspended, is_active, created_at, updated_at
		  FROM fleet_accounts`
	if activeOnly {
		q += ` WHERE is_active = true`
	}
	q += ` ORDER BY name`

	rows, err := conn.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []FleetAccount
	for rows.Next() {
		var a FleetAccount
		if err := rows.Scan(
			&a.ID, &a.Name, &a.ContactPerson, &a.ContactPhone, &a.ContactEmail,
			&a.CreditLimit, &a.BillingCycle, &a.CurrentBalance,
			&a.IsSuspended, &a.IsActive, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		computeUtilisation(&a)
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

func (r *Repository) UpdateAccount(ctx context.Context, tenant, id string, req UpdateAccountReq, userID, ip string) (*FleetAccount, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var a FleetAccount
	err = conn.QueryRow(ctx, `
		UPDATE fleet_accounts SET
			name           = COALESCE($2, name),
			contact_person = COALESCE($3, contact_person),
			contact_phone  = COALESCE($4, contact_phone),
			contact_email  = COALESCE($5, contact_email),
			credit_limit   = COALESCE($6, credit_limit),
			billing_cycle  = COALESCE($7, billing_cycle),
			updated_at     = NOW()
		WHERE id = $1
		RETURNING id, name, contact_person, contact_phone, contact_email,
		          credit_limit, billing_cycle, current_balance, is_suspended, is_active, created_at, updated_at`,
		id, req.Name, req.ContactPerson, req.ContactPhone, req.ContactEmail, req.CreditLimit, req.BillingCycle,
	).Scan(
		&a.ID, &a.Name, &a.ContactPerson, &a.ContactPhone, &a.ContactEmail,
		&a.CreditLimit, &a.BillingCycle, &a.CurrentBalance,
		&a.IsSuspended, &a.IsActive, &a.CreatedAt, &a.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	computeUtilisation(&a)
	writeAudit(ctx, conn, auditEntry{EntityType: "fleet_account", EntityID: id, Action: "update", ActorID: userID, IPAddress: ip})
	return &a, nil
}

func (r *Repository) SetSuspended(ctx context.Context, tenant, id string, suspend bool, userID, ip string) (*FleetAccount, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	action := "suspend"
	if !suspend {
		action = "unsuspend"
	}

	var a FleetAccount
	err = conn.QueryRow(ctx, `
		UPDATE fleet_accounts SET is_suspended = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, contact_person, contact_phone, contact_email,
		          credit_limit, billing_cycle, current_balance, is_suspended, is_active, created_at, updated_at`,
		id, suspend,
	).Scan(
		&a.ID, &a.Name, &a.ContactPerson, &a.ContactPhone, &a.ContactEmail,
		&a.CreditLimit, &a.BillingCycle, &a.CurrentBalance,
		&a.IsSuspended, &a.IsActive, &a.CreatedAt, &a.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	computeUtilisation(&a)
	writeAudit(ctx, conn, auditEntry{EntityType: "fleet_account", EntityID: id, Action: action, ActorID: userID, IPAddress: ip})
	return &a, nil
}

// ChargeAccount validates and debits a fleet account balance for a credit sale.
// Called by the POS repository within the same DB transaction.
func (r *Repository) ChargeAccount(ctx context.Context, tenant, accountID string, vehicleID *string, amount float64, fuelProduct string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	// Validate account
	var creditLimit, currentBalance float64
	var isSuspended, isActive bool
	err = conn.QueryRow(ctx,
		`SELECT credit_limit, current_balance, is_suspended, is_active FROM fleet_accounts WHERE id = $1`,
		accountID,
	).Scan(&creditLimit, &currentBalance, &isSuspended, &isActive)
	if err == pgx.ErrNoRows {
		return fmt.Errorf("fleet account not found")
	}
	if err != nil {
		return err
	}
	if !isActive || isSuspended {
		return ErrAccountSuspended
	}
	if creditLimit > 0 && currentBalance+amount > creditLimit {
		return ErrCreditLimitExceeded
	}

	// Validate vehicle restrictions if provided
	if vehicleID != nil {
		var vFuelType string
		var txLimit *float64
		err = conn.QueryRow(ctx,
			`SELECT fuel_type, tx_limit_litres FROM fleet_vehicles WHERE id = $1 AND account_id = $2 AND is_active = true`,
			*vehicleID, accountID,
		).Scan(&vFuelType, &txLimit)
		if err == pgx.ErrNoRows {
			return fmt.Errorf("vehicle not found or not assigned to this account")
		}
		if err != nil {
			return err
		}
		if vFuelType != "any" && !strings.EqualFold(vFuelType, fuelProduct) {
			return ErrVehicleFuelMismatch
		}
		// Note: tx litre limit checked against quantity by caller (POS handler)
		_ = txLimit
	}

	// Debit balance
	_, err = conn.Exec(ctx,
		`UPDATE fleet_accounts SET current_balance = current_balance + $2, updated_at = NOW() WHERE id = $1`,
		accountID, amount,
	)
	return err
}

// ─── Fleet vehicles ───────────────────────────────────────────────────────────

func (r *Repository) CreateVehicle(ctx context.Context, tenant, accountID string, req CreateVehicleReq, userID, ip string) (*FleetVehicle, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	fuelType := req.FuelType
	if fuelType == "" {
		fuelType = "any"
	}
	// Auto-generate auth_code from UUID prefix if not supplied
	authCode := req.AuthCode
	if authCode == "" {
		var generated string
		_ = conn.QueryRow(ctx, `SELECT UPPER(REPLACE(gen_random_uuid()::text, '-', '')) `).Scan(&generated)
		if len(generated) >= 8 {
			authCode = generated[:8]
		}
	}

	var v FleetVehicle
	err = conn.QueryRow(ctx, `
		INSERT INTO fleet_vehicles
			(account_id, registration, make, model, fuel_type, driver_name, auth_code, tx_limit_litres, daily_limit_litres)
		VALUES ($1, $2, NULLIF($3,''), NULLIF($4,''), $5, NULLIF($6,''), NULLIF($7,''), $8, $9)
		RETURNING id, account_id, registration, make, model, fuel_type, driver_name,
		          auth_code, tx_limit_litres, daily_limit_litres, is_active, created_at, updated_at`,
		accountID, req.Registration, req.Make, req.Model, fuelType, req.DriverName,
		authCode, req.TxLimitLitres, req.DailyLimitLitres,
	).Scan(
		&v.ID, &v.AccountID, &v.Registration, &v.Make, &v.Model, &v.FuelType, &v.DriverName,
		&v.AuthCode, &v.TxLimitLitres, &v.DailyLimitLitres, &v.IsActive, &v.CreatedAt, &v.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert fleet vehicle: %w", err)
	}
	writeAudit(ctx, conn, auditEntry{EntityType: "fleet_vehicle", EntityID: v.ID, Action: "create", ActorID: userID, IPAddress: ip})
	return &v, nil
}

func (r *Repository) ListVehicles(ctx context.Context, tenant, accountID string) ([]FleetVehicle, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT id, account_id, registration, make, model, fuel_type, driver_name,
		       auth_code, tx_limit_litres, daily_limit_litres, is_active, created_at, updated_at
		FROM fleet_vehicles WHERE account_id = $1 ORDER BY registration`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vehicles []FleetVehicle
	for rows.Next() {
		var v FleetVehicle
		if err := rows.Scan(
			&v.ID, &v.AccountID, &v.Registration, &v.Make, &v.Model, &v.FuelType, &v.DriverName,
			&v.AuthCode, &v.TxLimitLitres, &v.DailyLimitLitres, &v.IsActive, &v.CreatedAt, &v.UpdatedAt,
		); err != nil {
			return nil, err
		}
		vehicles = append(vehicles, v)
	}
	return vehicles, rows.Err()
}

func (r *Repository) UpdateVehicle(ctx context.Context, tenant, vehicleID string, req UpdateVehicleReq, userID, ip string) (*FleetVehicle, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var v FleetVehicle
	err = conn.QueryRow(ctx, `
		UPDATE fleet_vehicles SET
			registration       = COALESCE($2, registration),
			make               = COALESCE($3, make),
			model              = COALESCE($4, model),
			fuel_type          = COALESCE($5, fuel_type),
			driver_name        = COALESCE($6, driver_name),
			tx_limit_litres    = COALESCE($7, tx_limit_litres),
			daily_limit_litres = COALESCE($8, daily_limit_litres),
			is_active          = COALESCE($9, is_active),
			updated_at         = NOW()
		WHERE id = $1
		RETURNING id, account_id, registration, make, model, fuel_type, driver_name,
		          auth_code, tx_limit_litres, daily_limit_litres, is_active, created_at, updated_at`,
		vehicleID, req.Registration, req.Make, req.Model, req.FuelType, req.DriverName,
		req.TxLimitLitres, req.DailyLimitLitres, req.IsActive,
	).Scan(
		&v.ID, &v.AccountID, &v.Registration, &v.Make, &v.Model, &v.FuelType, &v.DriverName,
		&v.AuthCode, &v.TxLimitLitres, &v.DailyLimitLitres, &v.IsActive, &v.CreatedAt, &v.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	writeAudit(ctx, conn, auditEntry{EntityType: "fleet_vehicle", EntityID: vehicleID, Action: "update", ActorID: userID, IPAddress: ip})
	return &v, nil
}

func (r *Repository) GetVehicleByAuthCode(ctx context.Context, tenant, authCode string) (*FleetVehicle, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var v FleetVehicle
	err = conn.QueryRow(ctx, `
		SELECT id, account_id, registration, make, model, fuel_type, driver_name,
		       auth_code, tx_limit_litres, daily_limit_litres, is_active, created_at, updated_at
		FROM fleet_vehicles WHERE auth_code = $1 AND is_active = true`, authCode,
	).Scan(
		&v.ID, &v.AccountID, &v.Registration, &v.Make, &v.Model, &v.FuelType, &v.DriverName,
		&v.AuthCode, &v.TxLimitLitres, &v.DailyLimitLitres, &v.IsActive, &v.CreatedAt, &v.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &v, err
}

// ─── Fleet invoices ───────────────────────────────────────────────────────────

func (r *Repository) CreateInvoice(ctx context.Context, tenant, accountID string, req CreateInvoiceReq, userID, ip string) (*FleetInvoice, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	periodFrom, err := time.Parse(time.RFC3339, req.PeriodFrom)
	if err != nil {
		return nil, fmt.Errorf("invalid period_from: %w", err)
	}
	periodTo, err := time.Parse(time.RFC3339, req.PeriodTo)
	if err != nil {
		return nil, fmt.Errorf("invalid period_to: %w", err)
	}
	dueDate, err := time.Parse(time.RFC3339, req.DueDate)
	if err != nil {
		return nil, fmt.Errorf("invalid due_date: %w", err)
	}

	var inv FleetInvoice
	err = conn.QueryRow(ctx, `
		INSERT INTO fleet_invoices (account_id, invoice_number, period_from, period_to, total_amount, due_date, notes)
		VALUES ($1, 'INV-' || LPAD(nextval('invoice_seq')::TEXT, 6, '0'), $2, $3, $4, $5, NULLIF($6,''))
		RETURNING id, account_id, invoice_number, period_from, period_to,
		          total_amount, paid_amount, balance_due, status, due_date, COALESCE(notes,''), created_at, updated_at`,
		accountID, periodFrom, periodTo, req.TotalAmount, dueDate, req.Notes,
	).Scan(
		&inv.ID, &inv.AccountID, &inv.InvoiceNumber, &inv.PeriodFrom, &inv.PeriodTo,
		&inv.TotalAmount, &inv.PaidAmount, &inv.BalanceDue, &inv.Status, &inv.DueDate,
		&inv.Notes, &inv.CreatedAt, &inv.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert invoice: %w", err)
	}
	writeAudit(ctx, conn, auditEntry{EntityType: "fleet_invoice", EntityID: inv.ID, Action: "create", ActorID: userID, IPAddress: ip})
	return &inv, nil
}

func (r *Repository) GetInvoice(ctx context.Context, tenant, invoiceID string) (*FleetInvoice, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var inv FleetInvoice
	err = conn.QueryRow(ctx, `
		SELECT id, account_id, invoice_number, period_from, period_to,
		       total_amount, paid_amount, balance_due, status, due_date, COALESCE(notes,''), created_at, updated_at
		FROM fleet_invoices WHERE id = $1`, invoiceID,
	).Scan(
		&inv.ID, &inv.AccountID, &inv.InvoiceNumber, &inv.PeriodFrom, &inv.PeriodTo,
		&inv.TotalAmount, &inv.PaidAmount, &inv.BalanceDue, &inv.Status, &inv.DueDate,
		&inv.Notes, &inv.CreatedAt, &inv.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &inv, err
}

func (r *Repository) ListInvoices(ctx context.Context, tenant, accountID, statusFilter string) ([]FleetInvoice, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	q := `SELECT id, account_id, invoice_number, period_from, period_to,
		         total_amount, paid_amount, balance_due, status, due_date, COALESCE(notes,''), created_at, updated_at
		  FROM fleet_invoices WHERE account_id = $1`
	args := []interface{}{accountID}
	if statusFilter != "" {
		q += ` AND status = $2`
		args = append(args, statusFilter)
	}
	q += ` ORDER BY created_at DESC`

	rows, err := conn.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invoices []FleetInvoice
	for rows.Next() {
		var inv FleetInvoice
		if err := rows.Scan(
			&inv.ID, &inv.AccountID, &inv.InvoiceNumber, &inv.PeriodFrom, &inv.PeriodTo,
			&inv.TotalAmount, &inv.PaidAmount, &inv.BalanceDue, &inv.Status, &inv.DueDate,
			&inv.Notes, &inv.CreatedAt, &inv.UpdatedAt,
		); err != nil {
			return nil, err
		}
		invoices = append(invoices, inv)
	}
	return invoices, rows.Err()
}

func (r *Repository) RecordPayment(ctx context.Context, tenant, invoiceID string, req RecordPaymentReq, userID, ip string) (*FleetPayment, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	paidAt := time.Now()
	if req.PaidAt != "" {
		if t, err := time.Parse(time.RFC3339, req.PaidAt); err == nil {
			paidAt = t
		}
	}
	method := req.PaymentMethod
	if method == "" {
		method = "bank_transfer"
	}

	// Get invoice to find account_id and current amounts
	var accountID string
	var totalAmount, paidAmount float64
	err = conn.QueryRow(ctx,
		`SELECT account_id, total_amount, paid_amount FROM fleet_invoices WHERE id = $1`, invoiceID,
	).Scan(&accountID, &totalAmount, &paidAmount)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	newPaid := paidAmount + req.Amount
	newStatus := "partial"
	if newPaid >= totalAmount {
		newStatus = "paid"
		newPaid = totalAmount // cap at total
	}

	// Update invoice
	_, err = conn.Exec(ctx,
		`UPDATE fleet_invoices SET paid_amount = $2, status = $3, updated_at = NOW() WHERE id = $1`,
		invoiceID, newPaid, newStatus,
	)
	if err != nil {
		return nil, err
	}

	// Reduce account balance
	_, err = conn.Exec(ctx,
		`UPDATE fleet_accounts SET current_balance = GREATEST(0, current_balance - $2), updated_at = NOW() WHERE id = $1`,
		accountID, req.Amount,
	)
	if err != nil {
		return nil, err
	}

	// Insert payment record
	var p FleetPayment
	err = conn.QueryRow(ctx, `
		INSERT INTO fleet_payments (invoice_id, account_id, amount, payment_method, reference, recorded_by, paid_at)
		VALUES ($1, $2, $3, $4, NULLIF($5,''), $6, $7)
		RETURNING id, invoice_id, account_id, amount, payment_method, COALESCE(reference,''), recorded_by, paid_at, created_at`,
		invoiceID, accountID, req.Amount, method, req.Reference, userID, paidAt,
	).Scan(&p.ID, &p.InvoiceID, &p.AccountID, &p.Amount, &p.PaymentMethod, &p.Reference, &p.RecordedBy, &p.PaidAt, &p.CreatedAt)
	if err != nil {
		return nil, err
	}

	writeAudit(ctx, conn, auditEntry{
		EntityType: "fleet_invoice", EntityID: invoiceID, Action: "payment",
		Payload:   map[string]interface{}{"amount": req.Amount, "method": method},
		ActorID:   userID, IPAddress: ip,
	})
	return &p, nil
}

// ─── Statement ────────────────────────────────────────────────────────────────

func (r *Repository) GetStatement(ctx context.Context, tenant, accountID, from, to string) ([]StatementEntry, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	q := `
		SELECT s.id, s.created_at, s.fuel_product, s.quantity_litres, s.unit_price, s.total_amount,
		       s.fleet_vehicle_id, fv.registration
		FROM sales s
		LEFT JOIN fleet_vehicles fv ON fv.id = s.fleet_vehicle_id
		WHERE s.fleet_account_id = $1 AND s.status = 'completed'`
	args := []interface{}{accountID}
	if from != "" {
		q += ` AND s.created_at >= $2`
		args = append(args, from)
	}
	if to != "" {
		q += fmt.Sprintf(` AND s.created_at < $%d`, len(args)+1)
		args = append(args, to)
	}
	q += ` ORDER BY s.created_at DESC`

	rows, err := conn.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []StatementEntry
	for rows.Next() {
		var e StatementEntry
		if err := rows.Scan(&e.SaleID, &e.SaleDate, &e.FuelProduct, &e.Litres, &e.UnitPrice, &e.Amount, &e.VehicleID, &e.Registration); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func computeUtilisation(a *FleetAccount) {
	if a.CreditLimit > 0 {
		a.CreditUtilisationPct = (a.CurrentBalance / a.CreditLimit) * 100
	}
}
