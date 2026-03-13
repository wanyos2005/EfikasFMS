package customers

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

// ─── Customer categories ──────────────────────────────────────────────────────

func (r *Repository) CreateCategory(ctx context.Context, tenant string, req CreateCategoryReq) (*CustomerCategory, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var c CustomerCategory
	err = conn.QueryRow(ctx, `
		INSERT INTO customer_categories (name, description)
		VALUES ($1, NULLIF($2,''))
		RETURNING id, name, description, is_active, created_at, updated_at`,
		req.Name, req.Description,
	).Scan(&c.ID, &c.Name, &c.Description, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert customer category: %w", err)
	}
	return &c, nil
}

func (r *Repository) ListCategories(ctx context.Context, tenant string) ([]CustomerCategory, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT id, name, description, is_active, created_at, updated_at
		FROM customer_categories WHERE is_active = true ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []CustomerCategory
	for rows.Next() {
		var c CustomerCategory
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.IsActive, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

// ─── Customers ────────────────────────────────────────────────────────────────

// customerSelectSQL fetches a customer joined with its category name and
// the running_balance/available_limit from the most recent transaction row.
const customerSelectSQL = `
	SELECT c.id, c.name, c.category_id, cc.name, c.station_id,
	       c.contact_person, c.contact_phone, c.contact_email,
	       c.credit_limit, c.billing_cycle, c.is_suspended, c.status,
	       c.created_at, c.updated_at,
	       COALESCE(bal.running_balance, 0),
	       COALESCE(bal.available_limit, 0)
	FROM customers c
	LEFT JOIN customer_categories cc ON cc.id = c.category_id
	LEFT JOIN LATERAL (
	    SELECT running_balance, available_limit
	    FROM customer_transactions
	    WHERE customer_id = c.id
	    ORDER BY created_at DESC
	    LIMIT 1
	) bal ON true`

func scanCustomerRow(row pgx.Row) (*Customer, error) {
	var c Customer
	err := row.Scan(
		&c.ID, &c.Name, &c.CategoryID, &c.CategoryName, &c.StationID,
		&c.ContactPerson, &c.ContactPhone, &c.ContactEmail,
		&c.CreditLimit, &c.BillingCycle, &c.IsSuspended, &c.Status,
		&c.CreatedAt, &c.UpdatedAt,
		&c.CurrentBalance, &c.AvailableLimit,
	)
	if err != nil {
		return nil, err
	}
	computeUtilisation(&c)
	return &c, nil
}

func (r *Repository) CreateCustomer(ctx context.Context, tenant string, req CreateCustomerReq, userID, ip string) (*Customer, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	cycle := req.BillingCycle
	if cycle == "" {
		cycle = "monthly"
	}

	var id string
	err = conn.QueryRow(ctx, `
		INSERT INTO customers (name, category_id, station_id, contact_person, contact_phone, contact_email, credit_limit, billing_cycle)
		VALUES ($1, $2, $3, NULLIF($4,''), NULLIF($5,''), NULLIF($6,''), $7, $8)
		RETURNING id`,
		req.Name, req.CategoryID, req.StationID,
		req.ContactPerson, req.ContactPhone, req.ContactEmail,
		req.CreditLimit, cycle,
	).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("insert customer: %w", err)
	}
	writeAudit(ctx, conn, auditEntry{EntityType: "customer", EntityID: id, Action: "create", ActorID: userID, IPAddress: ip})
	conn.Release()

	return r.GetCustomer(ctx, tenant, id)
}

func (r *Repository) GetCustomer(ctx context.Context, tenant, id string) (*Customer, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	c, err := scanCustomerRow(conn.QueryRow(ctx, customerSelectSQL+` WHERE c.id = $1`, id))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return c, err
}

func (r *Repository) ListCustomers(ctx context.Context, tenant, stationID, status string) ([]Customer, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	q := customerSelectSQL
	args := []interface{}{}
	where := []string{}

	if stationID != "" {
		where = append(where, fmt.Sprintf("c.station_id = $%d", len(args)+1))
		args = append(args, stationID)
	}
	if status != "" {
		where = append(where, fmt.Sprintf("c.status = $%d", len(args)+1))
		args = append(args, status)
	}
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	q += " ORDER BY c.name"

	rows, err := conn.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []Customer
	for rows.Next() {
		var c Customer
		if err := rows.Scan(
			&c.ID, &c.Name, &c.CategoryID, &c.CategoryName, &c.StationID,
			&c.ContactPerson, &c.ContactPhone, &c.ContactEmail,
			&c.CreditLimit, &c.BillingCycle, &c.IsSuspended, &c.Status,
			&c.CreatedAt, &c.UpdatedAt,
			&c.CurrentBalance, &c.AvailableLimit,
		); err != nil {
			return nil, err
		}
		computeUtilisation(&c)
		customers = append(customers, c)
	}
	return customers, rows.Err()
}

func (r *Repository) UpdateCustomer(ctx context.Context, tenant, id string, req UpdateCustomerReq, userID, ip string) (*Customer, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx, `
		UPDATE customers SET
			name           = COALESCE($2, name),
			category_id    = COALESCE($3, category_id),
			contact_person = COALESCE($4, contact_person),
			contact_phone  = COALESCE($5, contact_phone),
			contact_email  = COALESCE($6, contact_email),
			credit_limit   = COALESCE($7, credit_limit),
			billing_cycle  = COALESCE($8, billing_cycle),
			status         = COALESCE($9, status),
			updated_at     = NOW()
		WHERE id = $1`,
		id, req.Name, req.CategoryID, req.ContactPerson, req.ContactPhone,
		req.ContactEmail, req.CreditLimit, req.BillingCycle, req.Status,
	)
	if err != nil {
		return nil, fmt.Errorf("update customer: %w", err)
	}
	writeAudit(ctx, conn, auditEntry{EntityType: "customer", EntityID: id, Action: "update", ActorID: userID, IPAddress: ip})
	conn.Release()

	return r.GetCustomer(ctx, tenant, id)
}

func (r *Repository) SetSuspended(ctx context.Context, tenant, id string, suspend bool, userID, ip string) (*Customer, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	newStatus := "Active"
	if suspend {
		newStatus = "Suspended"
	}
	action := "unsuspend"
	if suspend {
		action = "suspend"
	}

	_, err = conn.Exec(ctx,
		`UPDATE customers SET is_suspended = $2, status = $3, updated_at = NOW() WHERE id = $1`,
		id, suspend, newStatus,
	)
	if err != nil {
		return nil, err
	}
	writeAudit(ctx, conn, auditEntry{EntityType: "customer", EntityID: id, Action: action, ActorID: userID, IPAddress: ip})
	conn.Release()

	return r.GetCustomer(ctx, tenant, id)
}

// ─── Customer vehicles ────────────────────────────────────────────────────────

func (r *Repository) CreateVehicle(ctx context.Context, tenant, customerID string, req CreateVehicleReq, userID, ip string) (*CustomerVehicle, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	fuelType := req.FuelType
	if fuelType == "" {
		fuelType = "any"
	}
	authCode := req.AuthCode
	if authCode == "" {
		var generated string
		_ = conn.QueryRow(ctx, `SELECT UPPER(REPLACE(gen_random_uuid()::text, '-', ''))`).Scan(&generated)
		if len(generated) >= 8 {
			authCode = generated[:8]
		}
	}

	var v CustomerVehicle
	err = conn.QueryRow(ctx, `
		INSERT INTO customer_vehicles
			(customer_id, registration, make, model, fuel_type, driver_name, auth_code, tx_limit_litres, daily_limit_litres)
		VALUES ($1, $2, NULLIF($3,''), NULLIF($4,''), $5, NULLIF($6,''), NULLIF($7,''), $8, $9)
		RETURNING id, customer_id, registration, make, model, fuel_type, driver_name,
		          auth_code, tx_limit_litres, daily_limit_litres, is_active, created_at, updated_at`,
		customerID, req.Registration, req.Make, req.Model, fuelType, req.DriverName,
		authCode, req.TxLimitLitres, req.DailyLimitLitres,
	).Scan(
		&v.ID, &v.CustomerID, &v.Registration, &v.Make, &v.Model, &v.FuelType, &v.DriverName,
		&v.AuthCode, &v.TxLimitLitres, &v.DailyLimitLitres, &v.IsActive, &v.CreatedAt, &v.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert customer vehicle: %w", err)
	}
	writeAudit(ctx, conn, auditEntry{EntityType: "customer_vehicle", EntityID: v.ID, Action: "create", ActorID: userID, IPAddress: ip})
	return &v, nil
}

func (r *Repository) ListVehicles(ctx context.Context, tenant, customerID string) ([]CustomerVehicle, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT id, customer_id, registration, make, model, fuel_type, driver_name,
		       auth_code, tx_limit_litres, daily_limit_litres, is_active, created_at, updated_at
		FROM customer_vehicles WHERE customer_id = $1 ORDER BY registration`, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vehicles []CustomerVehicle
	for rows.Next() {
		var v CustomerVehicle
		if err := rows.Scan(
			&v.ID, &v.CustomerID, &v.Registration, &v.Make, &v.Model, &v.FuelType, &v.DriverName,
			&v.AuthCode, &v.TxLimitLitres, &v.DailyLimitLitres, &v.IsActive, &v.CreatedAt, &v.UpdatedAt,
		); err != nil {
			return nil, err
		}
		vehicles = append(vehicles, v)
	}
	return vehicles, rows.Err()
}

func (r *Repository) UpdateVehicle(ctx context.Context, tenant, vehicleID string, req UpdateVehicleReq, userID, ip string) (*CustomerVehicle, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var v CustomerVehicle
	err = conn.QueryRow(ctx, `
		UPDATE customer_vehicles SET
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
		RETURNING id, customer_id, registration, make, model, fuel_type, driver_name,
		          auth_code, tx_limit_litres, daily_limit_litres, is_active, created_at, updated_at`,
		vehicleID, req.Registration, req.Make, req.Model, req.FuelType, req.DriverName,
		req.TxLimitLitres, req.DailyLimitLitres, req.IsActive,
	).Scan(
		&v.ID, &v.CustomerID, &v.Registration, &v.Make, &v.Model, &v.FuelType, &v.DriverName,
		&v.AuthCode, &v.TxLimitLitres, &v.DailyLimitLitres, &v.IsActive, &v.CreatedAt, &v.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	writeAudit(ctx, conn, auditEntry{EntityType: "customer_vehicle", EntityID: vehicleID, Action: "update", ActorID: userID, IPAddress: ip})
	return &v, nil
}

func (r *Repository) GetVehicleByAuthCode(ctx context.Context, tenant, authCode string) (*CustomerVehicle, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var v CustomerVehicle
	err = conn.QueryRow(ctx, `
		SELECT id, customer_id, registration, make, model, fuel_type, driver_name,
		       auth_code, tx_limit_litres, daily_limit_litres, is_active, created_at, updated_at
		FROM customer_vehicles WHERE auth_code = $1 AND is_active = true`, authCode,
	).Scan(
		&v.ID, &v.CustomerID, &v.Registration, &v.Make, &v.Model, &v.FuelType, &v.DriverName,
		&v.AuthCode, &v.TxLimitLitres, &v.DailyLimitLitres, &v.IsActive, &v.CreatedAt, &v.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &v, err
}

// ─── Transaction ledger ───────────────────────────────────────────────────────

// RecordTransaction inserts one row into customer_transactions.
// For credit customers (customer_id set): validates limits, computes balance snapshot.
// For cash/walk-in (customer_id nil): running_balance and available_limit stay 0.
// This is the public entry point called by POS/shop when creating any sale.
func (r *Repository) RecordTransaction(ctx context.Context, tenant string, req RecordTransactionReq) (*CustomerTransaction, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	tx, err := conn.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	result, err := recordTxEntry(ctx, tx, req)
	if err != nil {
		return nil, err
	}
	return result, tx.Commit(ctx)
}

// recordTxEntry is the internal helper that inserts a customer_transactions row
// within an existing pgx.Tx. Used by RecordTransaction, RecordPayment, VoidTransaction.
func recordTxEntry(ctx context.Context, tx pgx.Tx, req RecordTransactionReq) (*CustomerTransaction, error) {
	var prevBalance, creditLimit float64
	var isSuspended bool

	if req.CustomerID != nil {
		// Lock the customer row to prevent concurrent balance races
		err := tx.QueryRow(ctx,
			`SELECT credit_limit, is_suspended FROM customers WHERE id = $1 FOR UPDATE`,
			*req.CustomerID,
		).Scan(&creditLimit, &isSuspended)
		if err == pgx.ErrNoRows {
			return nil, ErrCustomerNotFound
		}
		if err != nil {
			return nil, err
		}
		if isSuspended {
			return nil, ErrCustomerSuspended
		}

		// Get balance from last transaction row (0 if no prior transactions)
		_ = tx.QueryRow(ctx,
			`SELECT running_balance FROM customer_transactions
			 WHERE customer_id = $1 ORDER BY created_at DESC LIMIT 1`,
			*req.CustomerID,
		).Scan(&prevBalance)
	}

	// Amount of this transaction (net of discount)
	amount := 0.0
	if req.TotalSellingPrice != nil {
		amount = *req.TotalSellingPrice
	}
	amount -= req.DiscountAmount

	// Compute new balance snapshot
	newBalance := prevBalance
	if req.TransactionType == "Debit" {
		newBalance = prevBalance + amount
		if req.CustomerID != nil && creditLimit > 0 && newBalance > creditLimit {
			return nil, ErrCreditLimitExceeded
		}
	} else {
		newBalance = prevBalance - amount
		if newBalance < 0 {
			newBalance = 0
		}
	}

	newAvailable := 0.0
	if req.CustomerID != nil && creditLimit > 0 {
		newAvailable = creditLimit - newBalance
		if newAvailable < 0 {
			newAvailable = 0
		}
	}

	var t CustomerTransaction
	err := tx.QueryRow(ctx, `
		INSERT INTO customer_transactions (
			customer_id, vehicle_id, shift_id, cashier_id,
			entry_type, transaction_type, payment_method,
			total_selling_price, total_cost_price, discount_amount,
			running_balance, available_limit,
			receipt_number, lpo_number, pump_id, centre_id,
			reference_id, reference_type, notes, recorded_by
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7,
			$8, $9, $10,
			$11, $12,
			$13, $14, $15, $16,
			$17, $18, $19, $20
		)
		RETURNING id, customer_id, vehicle_id, shift_id, cashier_id,
		          entry_type, transaction_type, payment_method,
		          total_selling_price, total_cost_price, discount_amount,
		          running_balance, available_limit,
		          status, void_reason,
		          receipt_number, lpo_number, pump_id, centre_id,
		          reference_id, reference_type, notes, recorded_by, created_at`,
		req.CustomerID, req.VehicleID, req.ShiftID, req.CashierID,
		req.EntryType, req.TransactionType, req.PaymentMethod,
		req.TotalSellingPrice, req.TotalCostPrice, req.DiscountAmount,
		newBalance, newAvailable,
		req.ReceiptNumber, req.LPONumber, req.PumpID, req.CentreID,
		req.ReferenceID, req.ReferenceType, req.Notes, req.CashierID,
	).Scan(
		&t.ID, &t.CustomerID, &t.VehicleID, &t.ShiftID, &t.CashierID,
		&t.EntryType, &t.TransactionType, &t.PaymentMethod,
		&t.TotalSellingPrice, &t.TotalCostPrice, &t.DiscountAmount,
		&t.RunningBalance, &t.AvailableLimit,
		&t.Status, &t.VoidReason,
		&t.ReceiptNumber, &t.LPONumber, &t.PumpID, &t.CentreID,
		&t.ReferenceID, &t.ReferenceType, &t.Notes, &t.RecordedBy, &t.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert customer transaction: %w", err)
	}
	return &t, nil
}

// RecordTransactionInTx inserts a customer_transactions row within a caller-supplied
// database transaction. Used by modules (e.g. shop) that need an atomic multi-table
// checkout: the caller begins a pgx.Tx, passes it here, then continues inserting
// sale_items and inventory_ledger rows in the same transaction.
func (r *Repository) RecordTransactionInTx(ctx context.Context, tx pgx.Tx, req RecordTransactionReq) (*CustomerTransaction, error) {
	return recordTxEntry(ctx, tx, req)
}

// RecordPayment records a customer payment:
// inserts customer_payments row + ledger credit entry in one DB transaction.
func (r *Repository) RecordPayment(ctx context.Context, tenant, customerID string, req RecordPaymentReq, userID, ip string) (*CustomerPayment, error) {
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

	tx, err := conn.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Ledger credit entry — reduces running_balance
	txEntry, err := recordTxEntry(ctx, tx, RecordTransactionReq{
		CustomerID:        &customerID,
		CashierID:         userID,
		EntryType:         "payment",
		TransactionType:   "Credit",
		PaymentMethod:     method,
		TotalSellingPrice: &req.Amount,
		Notes:             nullableString(req.Notes),
	})
	if err != nil {
		return nil, err
	}

	// Payment record
	var p CustomerPayment
	err = tx.QueryRow(ctx, `
		INSERT INTO customer_payments (customer_id, amount, payment_method, reference, notes, recorded_by, paid_at)
		VALUES ($1, $2, $3, NULLIF($4,''), NULLIF($5,''), $6, $7)
		RETURNING id, customer_id, amount, payment_method, reference, notes, recorded_by, paid_at, created_at`,
		customerID, req.Amount, method, req.Reference, req.Notes, userID, paidAt,
	).Scan(
		&p.ID, &p.CustomerID, &p.Amount, &p.PaymentMethod,
		&p.Reference, &p.Notes, &p.RecordedBy, &p.PaidAt, &p.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert customer payment: %w", err)
	}
	p.TransactionID = txEntry.ID

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	writeAudit(ctx, conn, auditEntry{
		EntityType: "customer_payment", EntityID: p.ID, Action: "payment",
		Payload:   map[string]interface{}{"amount": req.Amount, "method": method},
		ActorID:   userID, IPAddress: ip,
	})
	return &p, nil
}

// RecordAdjustment inserts a manual debit or credit adjustment into the ledger.
func (r *Repository) RecordAdjustment(ctx context.Context, tenant, customerID string, req RecordAdjustmentReq, userID, ip string) (*CustomerTransaction, error) {
	txType := "Debit"
	if strings.ToLower(req.Direction) == "credit" {
		txType = "Credit"
	}
	reason := req.Reason
	return r.RecordTransaction(ctx, tenant, RecordTransactionReq{
		CustomerID:        &customerID,
		CashierID:         userID,
		EntryType:         "adjustment",
		TransactionType:   txType,
		PaymentMethod:     "cash",
		TotalSellingPrice: &req.Amount,
		Notes:             &reason,
	})
}

// VoidTransaction marks a transaction void and appends a reversal ledger entry.
// For credit customers: reversal row adjusts running_balance automatically.
func (r *Repository) VoidTransaction(ctx context.Context, tenant, txID string, req VoidTransactionReq, userID, ip string) (*CustomerTransaction, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// Fetch original
	var orig CustomerTransaction
	err = conn.QueryRow(ctx, `
		SELECT id, customer_id, total_selling_price, discount_amount,
		       payment_method, entry_type, status
		FROM customer_transactions WHERE id = $1`, txID,
	).Scan(
		&orig.ID, &orig.CustomerID, &orig.TotalSellingPrice, &orig.DiscountAmount,
		&orig.PaymentMethod, &orig.EntryType, &orig.Status,
	)
	if err == pgx.ErrNoRows {
		return nil, ErrTransactionNotFound
	}
	if err != nil {
		return nil, err
	}
	if orig.Status == "void" {
		return nil, ErrAlreadyVoided
	}

	pgxTx, err := conn.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer pgxTx.Rollback(ctx)

	// Mark original void
	_, err = pgxTx.Exec(ctx,
		`UPDATE customer_transactions SET status = 'void', void_reason = $2 WHERE id = $1`,
		txID, req.Reason,
	)
	if err != nil {
		return nil, err
	}

	// Reversal direction: flip the original transaction type
	reverseType := "Credit" // default: reversing a Debit sale
	if orig.EntryType == "payment" {
		reverseType = "Debit" // reversing a Credit payment
	}
	reason := req.Reason
	refType := "reversal"
	reversal, err := recordTxEntry(ctx, pgxTx, RecordTransactionReq{
		CustomerID:        orig.CustomerID,
		CashierID:         userID,
		EntryType:         "reversal",
		TransactionType:   reverseType,
		PaymentMethod:     orig.PaymentMethod,
		TotalSellingPrice: orig.TotalSellingPrice,
		ReferenceID:       &orig.ID,
		ReferenceType:     &refType,
		Notes:             &reason,
	})
	if err != nil {
		return nil, err
	}

	if err := pgxTx.Commit(ctx); err != nil {
		return nil, err
	}
	writeAudit(ctx, conn, auditEntry{
		EntityType: "customer_transaction", EntityID: txID, Action: "void",
		Payload: map[string]interface{}{"reason": req.Reason, "reversal_id": reversal.ID},
		ActorID: userID, IPAddress: ip,
	})
	return reversal, nil
}

// ListTransactions returns all transactions for a customer with optional filters.
func (r *Repository) ListTransactions(ctx context.Context, tenant, customerID, from, to, entryType string) ([]CustomerTransaction, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	q := `
		SELECT id, customer_id, vehicle_id, shift_id, cashier_id,
		       entry_type, transaction_type, payment_method,
		       total_selling_price, total_cost_price, discount_amount,
		       running_balance, available_limit,
		       status, void_reason,
		       receipt_number, lpo_number, pump_id, centre_id,
		       reference_id, reference_type, notes, recorded_by, created_at
		FROM customer_transactions WHERE customer_id = $1`
	args := []interface{}{customerID}

	if from != "" {
		args = append(args, from)
		q += fmt.Sprintf(` AND created_at >= $%d`, len(args))
	}
	if to != "" {
		args = append(args, to)
		q += fmt.Sprintf(` AND created_at < $%d`, len(args))
	}
	if entryType != "" {
		args = append(args, entryType)
		q += fmt.Sprintf(` AND entry_type = $%d`, len(args))
	}
	q += ` ORDER BY created_at DESC`

	rows, err := conn.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []CustomerTransaction
	for rows.Next() {
		var t CustomerTransaction
		if err := rows.Scan(
			&t.ID, &t.CustomerID, &t.VehicleID, &t.ShiftID, &t.CashierID,
			&t.EntryType, &t.TransactionType, &t.PaymentMethod,
			&t.TotalSellingPrice, &t.TotalCostPrice, &t.DiscountAmount,
			&t.RunningBalance, &t.AvailableLimit,
			&t.Status, &t.VoidReason,
			&t.ReceiptNumber, &t.LPONumber, &t.PumpID, &t.CentreID,
			&t.ReferenceID, &t.ReferenceType, &t.Notes, &t.RecordedBy, &t.CreatedAt,
		); err != nil {
			return nil, err
		}
		txs = append(txs, t)
	}
	return txs, rows.Err()
}

// ─── Statement ────────────────────────────────────────────────────────────────

func (r *Repository) GetStatement(ctx context.Context, tenant, customerID, from, to string) (*StatementResponse, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var customerName string
	err = conn.QueryRow(ctx, `SELECT name FROM customers WHERE id = $1`, customerID).Scan(&customerName)
	if err == pgx.ErrNoRows {
		return nil, ErrCustomerNotFound
	}
	if err != nil {
		return nil, err
	}

	// Opening balance: last running_balance BEFORE from date
	var openingBalance float64
	if from != "" {
		_ = conn.QueryRow(ctx, `
			SELECT running_balance FROM customer_transactions
			WHERE customer_id = $1 AND created_at < $2
			ORDER BY created_at DESC LIMIT 1`,
			customerID, from,
		).Scan(&openingBalance)
	}

	// Entries in period
	q := `
		SELECT ct.id, ct.created_at,
		       ct.entry_type, ct.transaction_type, ct.payment_method,
		       ct.total_selling_price, ct.discount_amount,
		       ct.running_balance, ct.receipt_number, ct.lpo_number,
		       cv.registration, ct.notes
		FROM customer_transactions ct
		LEFT JOIN customer_vehicles cv ON cv.id = ct.vehicle_id
		WHERE ct.customer_id = $1 AND ct.status = 'completed'`
	args := []interface{}{customerID}

	if from != "" {
		args = append(args, from)
		q += fmt.Sprintf(` AND ct.created_at >= $%d`, len(args))
	}
	if to != "" {
		args = append(args, to)
		q += fmt.Sprintf(` AND ct.created_at < $%d`, len(args))
	}
	q += ` ORDER BY ct.created_at ASC`

	rows, err := conn.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []StatementEntry
	var totalDebits, totalCredits, closingBalance float64

	for rows.Next() {
		var e StatementEntry
		if err := rows.Scan(
			&e.ID, &e.Date,
			&e.EntryType, &e.TransactionType, &e.PaymentMethod,
			&e.TotalSellingPrice, &e.DiscountAmount,
			&e.RunningBalance, &e.ReceiptNumber, &e.LPONumber,
			&e.VehicleReg, &e.Notes,
		); err != nil {
			return nil, err
		}
		amt := 0.0
		if e.TotalSellingPrice != nil {
			amt = *e.TotalSellingPrice - e.DiscountAmount
		}
		if e.TransactionType == "Debit" {
			totalDebits += amt
		} else {
			totalCredits += amt
		}
		closingBalance = e.RunningBalance
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if entries == nil {
		entries = []StatementEntry{}
		closingBalance = openingBalance
	}

	return &StatementResponse{
		CustomerID:     customerID,
		CustomerName:   customerName,
		OpeningBalance: openingBalance,
		ClosingBalance: closingBalance,
		TotalDebits:    totalDebits,
		TotalCredits:   totalCredits,
		Entries:        entries,
	}, nil
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func computeUtilisation(c *Customer) {
	if c.CreditLimit > 0 {
		c.CreditUtilisationPct = (c.CurrentBalance / c.CreditLimit) * 100
		c.AvailableLimit = c.CreditLimit - c.CurrentBalance
		if c.AvailableLimit < 0 {
			c.AvailableLimit = 0
		}
	}
}

func nullableString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
