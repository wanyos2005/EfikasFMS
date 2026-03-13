package pos

import (
	"context"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fuel-erp/internal/db"
	"fuel-erp/internal/modules/customers"
)

type Repository struct {
	pool          *pgxpool.Pool
	customersRepo *customers.Repository
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool, customersRepo: customers.NewRepository(pool)}
}

// ─── Scan helpers ─────────────────────────────────────────────────────────────

type scannable interface {
	Scan(dest ...any) error
}

func scanSale(row scannable) (*Sale, error) {
	var s Sale
	err := row.Scan(
		&s.ID, &s.ReceiptNumber, &s.ShiftID, &s.NozzleID, &s.CashierID,
		&s.FuelProduct, &s.QuantityLitres, &s.UnitPrice, &s.TotalAmount,
		&s.PaymentMethod, &s.Status,
		&s.CustomerID, &s.CustomerVehicleID,
		&s.VoidedBy, &s.VoidedAt, &s.VoidReason,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

const saleColumns = `
	id, receipt_number, shift_id, nozzle_id, cashier_id,
	fuel_product, quantity_litres, unit_price, total_amount,
	payment_method, status,
	customer_id, customer_vehicle_id,
	voided_by, voided_at, COALESCE(void_reason,''),
	created_at, updated_at
`

// ─── Create sale ──────────────────────────────────────────────────────────────

func (r *Repository) CreateSale(ctx context.Context, tenant, cashierID string, req CreateSaleReq) (*Sale, error) {
	// For credit sales, validate credit limits and record in customer_transactions ledger first
	if req.PaymentMethod == PaymentCredit {
		if req.CustomerID == nil {
			return nil, fmt.Errorf("customer_id is required for credit sales")
		}
		totalAmount := req.QuantityLitres * req.UnitPrice
		txReq := customers.RecordTransactionReq{
			CustomerID:        req.CustomerID,
			VehicleID:         req.CustomerVehicleID,
			CashierID:         cashierID,
			EntryType:         "sale",
			TransactionType:   "Debit",
			PaymentMethod:     "credit",
			TotalSellingPrice: &totalAmount,
		}
		if _, err := r.customersRepo.RecordTransaction(ctx, tenant, txReq); err != nil {
			return nil, err
		}
	}

	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// Generate receipt number using the sequence
	var receiptNum string
	err = conn.QueryRow(ctx, `SELECT 'RCP-' || LPAD(nextval('receipt_seq')::TEXT, 6, '0')`).Scan(&receiptNum)
	if err != nil {
		return nil, fmt.Errorf("generate receipt number: %w", err)
	}

	if req.PaymentMethod == "" {
		req.PaymentMethod = PaymentCash
	}

	sale, err := scanSale(conn.QueryRow(ctx, `
		INSERT INTO sales
			(receipt_number, shift_id, nozzle_id, cashier_id,
			 fuel_product, quantity_litres, unit_price, payment_method,
			 customer_id, customer_vehicle_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING`+saleColumns,
		receiptNum, req.ShiftID, req.NozzleID, cashierID,
		req.FuelProduct, req.QuantityLitres, req.UnitPrice, req.PaymentMethod,
		req.CustomerID, req.CustomerVehicleID,
	))
	if err != nil {
		return nil, fmt.Errorf("create sale: %w", err)
	}
	return sale, nil
}

// ─── List sales by shift ──────────────────────────────────────────────────────

func (r *Repository) ListSales(ctx context.Context, tenant, shiftID string) ([]Sale, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx,
		`SELECT`+saleColumns+`FROM sales WHERE shift_id = $1 ORDER BY created_at`, shiftID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Sale
	for rows.Next() {
		s, err := scanSale(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *s)
	}
	return list, rows.Err()
}

// ─── Get sale ─────────────────────────────────────────────────────────────────

func (r *Repository) GetSale(ctx context.Context, tenant, id string) (*Sale, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	sale, err := scanSale(conn.QueryRow(ctx,
		`SELECT`+saleColumns+`FROM sales WHERE id = $1`, id,
	))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return sale, nil
}

// ─── Void sale ────────────────────────────────────────────────────────────────

func (r *Repository) VoidSale(ctx context.Context, tenant, id, voidedByID string, req VoidSaleReq) (*Sale, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	sale, err := scanSale(conn.QueryRow(ctx, `
		UPDATE sales SET
			status      = 'void',
			voided_by   = $2,
			voided_at   = NOW(),
			void_reason = NULLIF($3,''),
			updated_at  = NOW()
		WHERE id = $1 AND status = 'completed'
		RETURNING`+saleColumns,
		id, voidedByID, req.Reason,
	))
	if err == pgx.ErrNoRows {
		return nil, nil // not found or already voided
	}
	if err != nil {
		return nil, fmt.Errorf("void sale: %w", err)
	}
	return sale, nil
}

// ─── Drive-off ────────────────────────────────────────────────────────────────

func (r *Repository) CreateDriveOff(ctx context.Context, tenant, cashierID string, req CreateDriveOffReq) (*DriveOff, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var d DriveOff
	err = conn.QueryRow(ctx, `
		INSERT INTO drive_offs
			(shift_id, nozzle_id, cashier_id, fuel_product,
			 quantity_litres, unit_price, vehicle_reg, description)
		VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7,''),NULLIF($8,''))
		RETURNING id, shift_id, nozzle_id, cashier_id,
		          fuel_product, quantity_litres, unit_price, estimated_amount,
		          COALESCE(vehicle_reg,''), COALESCE(description,''), created_at
	`,
		req.ShiftID, req.NozzleID, cashierID, req.FuelProduct,
		req.QuantityLitres, req.UnitPrice, req.VehicleReg, req.Description,
	).Scan(
		&d.ID, &d.ShiftID, &d.NozzleID, &d.CashierID,
		&d.FuelProduct, &d.QuantityLitres, &d.UnitPrice, &d.EstimatedAmount,
		&d.VehicleReg, &d.Description, &d.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create drive-off: %w", err)
	}
	return &d, nil
}

// ─── Checkout (multi-product receipt) ─────────────────────────────────────────

// Checkout creates a customer_transactions row, N sale_items rows, and inventory_ledger
// consumption rows in a single atomic transaction. FIFO batches are decremented per item.
func (r *Repository) Checkout(ctx context.Context, tenant, cashierID string, req CheckoutReq) (*Receipt, error) {
	if len(req.Items) == 0 {
		return nil, ErrEmptyCart
	}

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

	// Resolve station_id from the shift
	var stationID string
	if err := tx.QueryRow(ctx, `SELECT station_id FROM shifts WHERE id = $1`, req.ShiftID).Scan(&stationID); err != nil {
		return nil, fmt.Errorf("lookup shift: %w", err)
	}

	// Generate receipt number
	var receiptNum string
	if err := tx.QueryRow(ctx, `SELECT 'RCPT-' || LPAD(nextval('shop_receipt_seq')::TEXT, 6, '0')`).Scan(&receiptNum); err != nil {
		return nil, fmt.Errorf("generate receipt number: %w", err)
	}

	if req.PaymentMethod == "" {
		req.PaymentMethod = "cash"
	}

	// Compute total selling price
	var totalSelling float64
	for _, item := range req.Items {
		totalSelling += (item.UnitPrice * item.Quantity) - item.DiscountAmount
	}
	totalSelling -= req.DiscountAmount

	shiftID := req.ShiftID
	txReq := customers.RecordTransactionReq{
		CustomerID:        req.CustomerID,
		VehicleID:         req.VehicleID,
		ShiftID:           &shiftID,
		CashierID:         cashierID,
		EntryType:         "sale",
		TransactionType:   "Debit",
		PaymentMethod:     req.PaymentMethod,
		TotalSellingPrice: &totalSelling,
		DiscountAmount:    req.DiscountAmount,
		ReceiptNumber:     &receiptNum,
		LPONumber:         req.LPONumber,
		Notes:             req.Notes,
	}
	ct, err := r.customersRepo.RecordTransactionInTx(ctx, tx, txReq)
	if err != nil {
		return nil, err
	}

	// Process each item: consume FIFO → get exact total cost → insert sale_item
	var totalCost float64
	var items []ReceiptItem

	for _, item := range req.Items {
		itemTotal := (item.UnitPrice * item.Quantity) - item.DiscountAmount

		// Insert sale_item first to obtain its ID (required by consumeFIFO as saleItemID)
		var si ReceiptItem
		err = tx.QueryRow(ctx, `
			INSERT INTO sale_items
				(transaction_id, product_id, collection_centre_id, cashier_id,
				 quantity, unit_price, discount_amount, total_selling_price)
			VALUES ($1, $2, NULLIF($3,'')::uuid, NULLIF($4,'')::uuid, $5, $6, $7, $8)
			RETURNING id, transaction_id, product_id,
			          collection_centre_id, cashier_id,
			          quantity, unit_price, discount_amount,
			          COALESCE(cogs_amount,0), total_selling_price, created_at`,
			ct.ID, item.ProductID, item.CollectionCentreID, item.CashierID,
			item.Quantity, item.UnitPrice, item.DiscountAmount, itemTotal,
		).Scan(
			&si.ID, &si.TransactionID, &si.ProductID,
			&si.CollectionCentreID, &si.CashierID,
			&si.Quantity, &si.UnitPrice, &si.DiscountAmount,
			&si.COGSAmount, &si.TotalSellingPrice, &si.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("insert sale item: %w", err)
		}

		// consumeFIFO depletes batches and returns exact FIFO total cost (not WAC)
		cogsAmount, err := consumeFIFO(ctx, tx, item.ProductID, item.Quantity, stationID, si.ID, shiftID, cashierID)
		if err != nil {
			return nil, fmt.Errorf("product %s: %w", item.ProductID, err)
		}

		// Back-fill cogs_amount now that exact FIFO cost is known
		if _, err := tx.Exec(ctx,
			`UPDATE sale_items SET cogs_amount = $1 WHERE id = $2`, cogsAmount, si.ID,
		); err != nil {
			return nil, fmt.Errorf("update sale item cogs: %w", err)
		}
		si.COGSAmount = cogsAmount

		totalCost += cogsAmount
		items = append(items, si)
	}

	// Back-fill total_cost_price now that FIFO costs are known
	if _, err := tx.Exec(ctx,
		`UPDATE customer_transactions SET total_cost_price = $1 WHERE id = $2`,
		totalCost, ct.ID,
	); err != nil {
		return nil, fmt.Errorf("update total cost: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &Receipt{
		ID:                ct.ID,
		ReceiptNumber:     ct.ReceiptNumber,
		ShiftID:           ct.ShiftID,
		CashierID:         ct.CashierID,
		CustomerID:        ct.CustomerID,
		VehicleID:         ct.VehicleID,
		PaymentMethod:     ct.PaymentMethod,
		TotalSellingPrice: totalSelling,
		TotalCostPrice:    totalCost,
		DiscountAmount:    req.DiscountAmount,
		Status:            ct.Status,
		Notes:             ct.Notes,
		Items:             items,
		CreatedAt:         ct.CreatedAt,
	}, nil
}

// consumeFIFO depletes FIFO batch rows (delivery/opening) and records sale ledger rows.
// Each sale ledger row stores source_batch_id so VoidReceipt can restore the exact batch.
// Returns the exact FIFO total cost: SUM(batch_qty × batch.unit_cost) — NOT a per-unit average.
func consumeFIFO(ctx context.Context, tx pgx.Tx, productID string, qty float64, stationID, saleItemID, shiftID, recordedBy string) (float64, error) {
	// Current running_qty snapshot (0 if no rows yet)
	var currentRunning float64
	_ = tx.QueryRow(ctx,
		`SELECT running_qty FROM inventory_ledger WHERE product_id = $1 ORDER BY created_at DESC LIMIT 1`,
		productID,
	).Scan(&currentRunning)

	// Lock FIFO batches and collect — rows must be closed before executing updates
	type batchRow struct {
		id       string
		remQty   float64
		unitCost float64
	}
	rows, err := tx.Query(ctx, `
		SELECT id, remaining_qty, COALESCE(unit_cost, 0)
		FROM inventory_ledger
		WHERE product_id = $1
		  AND movement_type IN ('delivery', 'opening')
		  AND NOT is_exhausted
		ORDER BY created_at ASC
		FOR UPDATE`, productID)
	if err != nil {
		return 0, err
	}
	var batches []batchRow
	for rows.Next() {
		var b batchRow
		if err := rows.Scan(&b.id, &b.remQty, &b.unitCost); err != nil {
			rows.Close()
			return 0, err
		}
		batches = append(batches, b)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	// Build consumption plan (includes unit cost for COGS accumulation)
	type consumePlan struct {
		batchID  string
		consume  float64
		unitCost float64
	}
	var plan []consumePlan
	remaining := qty
	for _, b := range batches {
		consume := math.Min(b.remQty, remaining)
		plan = append(plan, consumePlan{b.id, consume, b.unitCost})
		remaining -= consume
		if remaining <= 0 {
			break
		}
	}
	if remaining > 0.001 {
		return 0, ErrInsufficientStock
	}

	// Execute: deplete each batch + insert a sale ledger row with source_batch_id
	runningQty := currentRunning
	var totalCOGS float64
	for _, p := range plan {
		totalCOGS += p.consume * p.unitCost

		if _, err := tx.Exec(ctx, `
			UPDATE inventory_ledger
			SET remaining_qty = remaining_qty - $1,
			    is_exhausted   = (remaining_qty - $1 <= 0)
			WHERE id = $2`, p.consume, p.batchID); err != nil {
			return 0, fmt.Errorf("deplete batch %s: %w", p.batchID, err)
		}

		runningQty -= p.consume
		if _, err := tx.Exec(ctx, `
			INSERT INTO inventory_ledger
				(product_id, station_id, movement_type, quantity, running_qty,
				 source_batch_id, shift_id, reference_id, reference_type, recorded_by)
			VALUES ($1, $2, 'sale', $3, $4,
			        $5::uuid, NULLIF($6,'')::uuid, $7::uuid, 'sale_item', NULLIF($8,'')::uuid)`,
			productID, stationID, -p.consume, runningQty,
			p.batchID, shiftID, saleItemID, recordedBy,
		); err != nil {
			return 0, fmt.Errorf("insert sale ledger row: %w", err)
		}
	}
	return totalCOGS, nil
}

// ─── List receipts ────────────────────────────────────────────────────────────

const receiptCols = `
	id, receipt_number, shift_id, cashier_id,
	customer_id, vehicle_id, payment_method,
	COALESCE(total_selling_price,0), COALESCE(total_cost_price,0), discount_amount,
	status, void_reason, notes, created_at
`

func (r *Repository) ListReceipts(ctx context.Context, tenant, shiftID, customerID string) ([]Receipt, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	where := "entry_type = 'sale'"
	args := []any{}
	n := 1
	if shiftID != "" {
		where += fmt.Sprintf(" AND shift_id = $%d", n)
		args = append(args, shiftID)
		n++
	}
	if customerID != "" {
		where += fmt.Sprintf(" AND customer_id = $%d", n)
		args = append(args, customerID)
	}

	rows, err := conn.Query(ctx,
		`SELECT `+receiptCols+` FROM customer_transactions WHERE `+where+` ORDER BY created_at DESC`,
		args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Receipt
	for rows.Next() {
		var rec Receipt
		if err := rows.Scan(
			&rec.ID, &rec.ReceiptNumber, &rec.ShiftID, &rec.CashierID,
			&rec.CustomerID, &rec.VehicleID, &rec.PaymentMethod,
			&rec.TotalSellingPrice, &rec.TotalCostPrice, &rec.DiscountAmount,
			&rec.Status, &rec.VoidReason, &rec.Notes, &rec.CreatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, rec)
	}
	return list, rows.Err()
}

func (r *Repository) GetReceipt(ctx context.Context, tenant, id string) (*Receipt, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var rec Receipt
	err = conn.QueryRow(ctx,
		`SELECT `+receiptCols+` FROM customer_transactions WHERE id = $1 AND entry_type = 'sale'`, id,
	).Scan(
		&rec.ID, &rec.ReceiptNumber, &rec.ShiftID, &rec.CashierID,
		&rec.CustomerID, &rec.VehicleID, &rec.PaymentMethod,
		&rec.TotalSellingPrice, &rec.TotalCostPrice, &rec.DiscountAmount,
		&rec.Status, &rec.VoidReason, &rec.Notes, &rec.CreatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// Load items
	rows, err := conn.Query(ctx, `
		SELECT si.id, si.transaction_id, si.product_id, COALESCE(p.name,''),
		       si.collection_centre_id, si.cashier_id,
		       si.quantity, si.unit_price, si.discount_amount,
		       COALESCE(si.cogs_amount,0), si.total_selling_price, si.created_at
		FROM sale_items si
		LEFT JOIN products p ON p.id = si.product_id
		WHERE si.transaction_id = $1
		ORDER BY si.created_at`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item ReceiptItem
		if err := rows.Scan(
			&item.ID, &item.TransactionID, &item.ProductID, &item.ProductName,
			&item.CollectionCentreID, &item.CashierID,
			&item.Quantity, &item.UnitPrice, &item.DiscountAmount,
			&item.COGSAmount, &item.TotalSellingPrice, &item.CreatedAt,
		); err != nil {
			return nil, err
		}
		rec.Items = append(rec.Items, item)
	}
	return &rec, rows.Err()
}

// ─── Void receipt ─────────────────────────────────────────────────────────────

// VoidReceipt voids a checkout receipt. For each sale item:
//   - inserts a void_reversal ledger row (audit + running_qty restored)
//   - increments remaining_qty on the original FIFO batch (via source_batch_id)
//     so voided stock re-enters FIFO and can be resold
//
// For credit sales, appends a reversal credit to customer_transactions.
func (r *Repository) VoidReceipt(ctx context.Context, tenant, id, voidedBy string, req VoidReceiptReq) (*Receipt, error) {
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

	// Lock and load the transaction
	var txStatus, payMethod, txStationID string
	var txCustomerID, txShiftID *string
	var txTotalSelling float64
	err = tx.QueryRow(ctx, `
		SELECT ct.status, ct.payment_method, ct.customer_id, ct.shift_id,
		       s.station_id, COALESCE(ct.total_selling_price, 0)
		FROM customer_transactions ct
		JOIN shifts s ON s.id = ct.shift_id
		WHERE ct.id = $1 AND ct.entry_type = 'sale'
		FOR UPDATE`, id,
	).Scan(&txStatus, &payMethod, &txCustomerID, &txShiftID, &txStationID, &txTotalSelling)
	if err == pgx.ErrNoRows {
		return nil, ErrReceiptNotFound
	}
	if err != nil {
		return nil, err
	}
	if txStatus == "void" {
		return nil, ErrAlreadyVoided
	}

	// Load sale items and their sale ledger rows (grouped by source_batch_id)
	type itemRow struct {
		id        string
		productID string
		qty       float64
	}
	saleItemRows, err := tx.Query(ctx,
		`SELECT id, product_id, quantity FROM sale_items WHERE transaction_id = $1`, id)
	if err != nil {
		return nil, err
	}
	var saleItems []itemRow
	for saleItemRows.Next() {
		var si itemRow
		saleItemRows.Scan(&si.id, &si.productID, &si.qty)
		saleItems = append(saleItems, si)
	}
	saleItemRows.Close()

	var shiftStr string
	if txShiftID != nil {
		shiftStr = *txShiftID
	}

	for _, si := range saleItems {
		// Get current running_qty for this product
		var currentRunning float64
		_ = tx.QueryRow(ctx,
			`SELECT running_qty FROM inventory_ledger WHERE product_id = $1 ORDER BY created_at DESC LIMIT 1`,
			si.productID,
		).Scan(&currentRunning)

		// Insert void_reversal audit row
		if _, err := tx.Exec(ctx, `
			INSERT INTO inventory_ledger
				(product_id, station_id, movement_type, quantity, running_qty,
				 shift_id, reference_id, reference_type, recorded_by)
			VALUES ($1, $2, 'void_reversal', $3, $4,
			        NULLIF($5,'')::uuid, $6::uuid, 'sale_item', NULLIF($7,'')::uuid)`,
			si.productID, txStationID, si.qty, currentRunning+si.qty,
			shiftStr, si.id, voidedBy,
		); err != nil {
			return nil, fmt.Errorf("insert void_reversal row: %w", err)
		}

		// Restore each original FIFO batch using source_batch_id on the sale ledger rows
		// This keeps FIFO batches in sync with running_qty so voided stock can be resold.
		batchRows, err := tx.Query(ctx, `
			SELECT source_batch_id, ABS(quantity)
			FROM inventory_ledger
			WHERE reference_id = $1 AND movement_type = 'sale' AND source_batch_id IS NOT NULL`,
			si.id)
		if err != nil {
			return nil, err
		}
		type batchRestore struct {
			batchID string
			qty     float64
		}
		var restores []batchRestore
		for batchRows.Next() {
			var br batchRestore
			batchRows.Scan(&br.batchID, &br.qty)
			restores = append(restores, br)
		}
		batchRows.Close()

		for _, br := range restores {
			if _, err := tx.Exec(ctx, `
				UPDATE inventory_ledger
				SET remaining_qty = remaining_qty + $1,
				    is_exhausted   = false
				WHERE id = $2`, br.qty, br.batchID); err != nil {
				return nil, fmt.Errorf("restore batch %s: %w", br.batchID, err)
			}
		}
	}

	// If credit sale, append a reversal credit entry to the customer ledger
	if payMethod == "credit" && txCustomerID != nil {
		reason := req.Reason
		refType := "void"
		voidReq := customers.RecordTransactionReq{
			CustomerID:        txCustomerID,
			ShiftID:           txShiftID,
			CashierID:         voidedBy,
			EntryType:         "reversal",
			TransactionType:   "Credit",
			PaymentMethod:     payMethod,
			TotalSellingPrice: &txTotalSelling,
			ReferenceID:       &id,
			ReferenceType:     &refType,
			Notes:             &reason,
		}
		if _, err := r.customersRepo.RecordTransactionInTx(ctx, tx, voidReq); err != nil {
			return nil, fmt.Errorf("reversal credit: %w", err)
		}
	}

	// Mark transaction void
	var rec Receipt
	if err := tx.QueryRow(ctx, `
		UPDATE customer_transactions SET status = 'void', void_reason = $2 WHERE id = $1
		RETURNING `+receiptCols, id, req.Reason,
	).Scan(
		&rec.ID, &rec.ReceiptNumber, &rec.ShiftID, &rec.CashierID,
		&rec.CustomerID, &rec.VehicleID, &rec.PaymentMethod,
		&rec.TotalSellingPrice, &rec.TotalCostPrice, &rec.DiscountAmount,
		&rec.Status, &rec.VoidReason, &rec.Notes, &rec.CreatedAt,
	); err != nil {
		return nil, fmt.Errorf("void receipt: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &rec, nil
}
