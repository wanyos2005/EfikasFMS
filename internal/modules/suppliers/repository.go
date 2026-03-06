package suppliers

import (
	"context"
	"fmt"
	"math"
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

func writeAudit(ctx context.Context, conn *pgxpool.Conn, entityType, entityID, action, actorID, ip string) {
	_, _ = conn.Exec(ctx,
		`INSERT INTO audit_log (entity_type, entity_id, action, actor_id, ip_address)
		 VALUES ($1, $2, $3, $4, $5)`,
		entityType, entityID, action, actorID, ip,
	)
}

// ─── Suppliers ────────────────────────────────────────────────────────────────

const supplierColumns = `id, name, COALESCE(email,''), COALESCE(phone,''), COALESCE(address,''), COALESCE(tax_id,''), is_active, created_by, created_at, updated_at`

func scanSupplier(row pgx.Row) (*Supplier, error) {
	var s Supplier
	err := row.Scan(
		&s.ID, &s.Name, &s.Email, &s.Phone, &s.Address,
		&s.TaxID, &s.IsActive, &s.CreatedBy, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *Repository) CreateSupplier(ctx context.Context, tenant string, req CreateSupplierReq, userID string) (*Supplier, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	s, err := scanSupplier(conn.QueryRow(ctx, `
		INSERT INTO suppliers (name, email, phone, address, tax_id, created_by)
		VALUES ($1, NULLIF($2,''), NULLIF($3,''), NULLIF($4,''), NULLIF($5,''), $6)
		RETURNING `+supplierColumns,
		req.Name, req.Email, req.Phone, req.Address, req.TaxID, userID,
	))
	if err != nil {
		return nil, fmt.Errorf("create supplier: %w", err)
	}
	return s, nil
}

func (r *Repository) ListSuppliers(ctx context.Context, tenant string, activeOnly bool) ([]Supplier, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	q := `SELECT ` + supplierColumns + ` FROM suppliers`
	if activeOnly {
		q += ` WHERE is_active = true`
	}
	q += ` ORDER BY name`

	rows, err := conn.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list suppliers: %w", err)
	}
	defer rows.Close()

	var suppliers []Supplier
	for rows.Next() {
		s, err := scanSupplier(rows)
		if err != nil {
			return nil, err
		}
		suppliers = append(suppliers, *s)
	}
	if suppliers == nil {
		suppliers = []Supplier{}
	}
	return suppliers, rows.Err()
}

func (r *Repository) GetSupplier(ctx context.Context, tenant, id string) (*Supplier, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	s, err := scanSupplier(conn.QueryRow(ctx,
		`SELECT `+supplierColumns+` FROM suppliers WHERE id = $1`, id,
	))
	if err != nil {
		return nil, fmt.Errorf("get supplier: %w", err)
	}
	return s, nil
}

func (r *Repository) UpdateSupplier(ctx context.Context, tenant, id string, req UpdateSupplierReq, userID, ip string) (*Supplier, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var isActive bool
	if err := conn.QueryRow(ctx, `SELECT is_active FROM suppliers WHERE id=$1`, id).Scan(&isActive); err != nil {
		return nil, fmt.Errorf("get supplier: %w", err)
	}
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	s, err := scanSupplier(conn.QueryRow(ctx, `
		UPDATE suppliers
		SET name=$2, email=NULLIF($3,''), phone=NULLIF($4,''), address=NULLIF($5,''),
		    tax_id=NULLIF($6,''), is_active=$7, updated_at=NOW()
		WHERE id=$1
		RETURNING `+supplierColumns,
		id, req.Name, req.Email, req.Phone, req.Address, req.TaxID, isActive,
	))
	if err != nil {
		return nil, fmt.Errorf("update supplier: %w", err)
	}
	writeAudit(ctx, conn, "supplier", id, "update", userID, ip)
	return s, nil
}

// ─── Purchase Orders ──────────────────────────────────────────────────────────

const poColumns = `
	po.id, po.station_id, po.supplier_id, s.name,
	po.po_number, po.po_date, po.expected_delivery_date, po.total_amount, po.status,
	po.submitted_by, po.submitted_at, po.approved_by, po.approved_at,
	COALESCE(po.review_notes,''), po.created_by, po.created_at, po.updated_at`

func scanPO(row pgx.Row) (*PurchaseOrder, error) {
	var po PurchaseOrder
	err := row.Scan(
		&po.ID, &po.StationID, &po.SupplierID, &po.SupplierName,
		&po.PONumber, &po.PODate, &po.ExpectedDeliveryDate, &po.TotalAmount, &po.Status,
		&po.SubmittedBy, &po.SubmittedAt, &po.ApprovedBy, &po.ApprovedAt,
		&po.ReviewNotes, &po.CreatedBy, &po.CreatedAt, &po.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &po, nil
}

func (r *Repository) loadLineItems(ctx context.Context, conn *pgxpool.Conn, poID string) ([]POLineItem, error) {
	rows, err := conn.Query(ctx, `
		SELECT id, po_id, tank_id, fuel_product, quantity_litres, unit_price, total_price, received_litres
		FROM po_line_items
		WHERE po_id = $1
		ORDER BY created_at`, poID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []POLineItem
	for rows.Next() {
		var li POLineItem
		if err := rows.Scan(
			&li.ID, &li.POID, &li.TankID, &li.FuelProduct,
			&li.QuantityLitres, &li.UnitPrice, &li.TotalPrice, &li.ReceivedLitres,
		); err != nil {
			return nil, err
		}
		li.RemainingLitres = math.Max(0, li.QuantityLitres-li.ReceivedLitres)
		items = append(items, li)
	}
	if items == nil {
		items = []POLineItem{}
	}
	return items, rows.Err()
}

func (r *Repository) CreatePO(ctx context.Context, tenant, stationID, userID, ip string, req CreatePOReq) (*PurchaseOrder, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// Generate PO number: PO-YYYY-NNNNN
	var seq int
	_ = conn.QueryRow(ctx,
		`SELECT COUNT(*)+1 FROM purchase_orders WHERE EXTRACT(year FROM created_at) = EXTRACT(year FROM NOW())`,
	).Scan(&seq)
	poNumber := fmt.Sprintf("PO-%d-%05d", time.Now().Year(), seq)

	// Parse optional expected delivery date
	var expDel *time.Time
	if req.ExpectedDeliveryDate != "" {
		if t, err2 := time.Parse(time.RFC3339, req.ExpectedDeliveryDate); err2 == nil {
			expDel = &t
		} else if t, err2 := time.Parse("2006-01-02", req.ExpectedDeliveryDate); err2 == nil {
			expDel = &t
		}
	}

	// 1. Insert PO header
	var poID string
	err = conn.QueryRow(ctx, `
		INSERT INTO purchase_orders
			(station_id, supplier_id, po_number, expected_delivery_date, created_by)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		stationID, req.SupplierID, poNumber, expDel, userID,
	).Scan(&poID)
	if err != nil {
		return nil, fmt.Errorf("create purchase order: %w", err)
	}

	// 2. Insert line items and compute total
	var total float64
	for _, li := range req.LineItems {
		_, err = conn.Exec(ctx, `
			INSERT INTO po_line_items (po_id, tank_id, fuel_product, quantity_litres, unit_price)
			VALUES ($1, $2, $3, $4, $5)`,
			poID, li.TankID, li.FuelProduct, li.QuantityLitres, li.UnitPrice,
		)
		if err != nil {
			return nil, fmt.Errorf("create po line item: %w", err)
		}
		total += li.QuantityLitres * li.UnitPrice
	}

	// 3. Update total_amount
	_, _ = conn.Exec(ctx, `UPDATE purchase_orders SET total_amount=$2, updated_at=NOW() WHERE id=$1`, poID, total)

	writeAudit(ctx, conn, "purchase_order", poID, "create", userID, ip)
	return r.getPOConn(ctx, conn, poID)
}

// getPOConn fetches a PO with line items using an existing connection.
func (r *Repository) getPOConn(ctx context.Context, conn *pgxpool.Conn, id string) (*PurchaseOrder, error) {
	po, err := scanPO(conn.QueryRow(ctx, `
		SELECT `+poColumns+`
		FROM purchase_orders po
		JOIN suppliers s ON s.id = po.supplier_id
		WHERE po.id = $1`, id,
	))
	if err != nil {
		return nil, fmt.Errorf("get po: %w", err)
	}

	items, err := r.loadLineItems(ctx, conn, id)
	if err != nil {
		return nil, err
	}
	po.LineItems = items
	return po, nil
}

func (r *Repository) GetPO(ctx context.Context, tenant, id string) (*PurchaseOrder, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()
	return r.getPOConn(ctx, conn, id)
}

func (r *Repository) ListPOs(ctx context.Context, tenant, stationID, supplierID, status, from, to string) ([]PurchaseOrder, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT `+poColumns+`
		FROM purchase_orders po
		JOIN suppliers s ON s.id = po.supplier_id
		WHERE ($1::uuid IS NULL OR po.station_id  = $1::uuid)
		  AND ($2::uuid IS NULL OR po.supplier_id = $2::uuid)
		  AND ($3::text IS NULL OR po.status = $3::text)
		  AND ($4::timestamptz IS NULL OR po.po_date >= $4::timestamptz)
		  AND ($5::timestamptz IS NULL OR po.po_date <= $5::timestamptz)
		ORDER BY po.expected_delivery_date ASC NULLS LAST, po.created_at DESC`,
		nullableUUID(stationID), nullableUUID(supplierID), nullableText(status),
		nullableTimestamp(from), nullableTimestamp(to),
	)
	if err != nil {
		return nil, fmt.Errorf("list purchase orders: %w", err)
	}
	defer rows.Close()

	// Collect POs without line items first (rows must be closed before reusing conn)
	var pos []PurchaseOrder
	for rows.Next() {
		po, err := scanPO(rows)
		if err != nil {
			return nil, err
		}
		pos = append(pos, *po)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	// Now load line items for each PO (conn is free)
	for i := range pos {
		items, err := r.loadLineItems(ctx, conn, pos[i].ID)
		if err != nil {
			return nil, err
		}
		pos[i].LineItems = items
	}
	if pos == nil {
		pos = []PurchaseOrder{}
	}
	return pos, nil
}

func (r *Repository) SubmitPO(ctx context.Context, tenant, id, userID, ip string) (*PurchaseOrder, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var currentStatus string
	if err := conn.QueryRow(ctx, `SELECT status FROM purchase_orders WHERE id = $1`, id).Scan(&currentStatus); err != nil {
		return nil, fmt.Errorf("get po status: %w", err)
	}
	if currentStatus != "draft" {
		return nil, ErrPONotDraft
	}

	_, err = conn.Exec(ctx, `
		UPDATE purchase_orders
		SET status='submitted', submitted_by=$2, submitted_at=NOW(), updated_at=NOW()
		WHERE id=$1`, id, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("submit po: %w", err)
	}
	writeAudit(ctx, conn, "purchase_order", id, "submit", userID, ip)
	return r.getPOConn(ctx, conn, id)
}

func (r *Repository) ApprovePO(ctx context.Context, tenant, id, userID, ip, notes string) (*PurchaseOrder, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var currentStatus string
	if err := conn.QueryRow(ctx, `SELECT status FROM purchase_orders WHERE id = $1`, id).Scan(&currentStatus); err != nil {
		return nil, fmt.Errorf("get po status: %w", err)
	}
	if currentStatus != "submitted" {
		return nil, ErrPONotSubmitted
	}

	_, err = conn.Exec(ctx, `
		UPDATE purchase_orders
		SET status='approved', approved_by=$2, approved_at=NOW(), review_notes=NULLIF($3,''), updated_at=NOW()
		WHERE id=$1`, id, userID, notes,
	)
	if err != nil {
		return nil, fmt.Errorf("approve po: %w", err)
	}
	writeAudit(ctx, conn, "purchase_order", id, "approve", userID, ip)
	return r.getPOConn(ctx, conn, id)
}

func (r *Repository) RejectPO(ctx context.Context, tenant, id, userID, ip, notes string) (*PurchaseOrder, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var currentStatus string
	if err := conn.QueryRow(ctx, `SELECT status FROM purchase_orders WHERE id = $1`, id).Scan(&currentStatus); err != nil {
		return nil, fmt.Errorf("get po status: %w", err)
	}
	if currentStatus != "submitted" {
		return nil, ErrPONotSubmitted
	}

	_, err = conn.Exec(ctx, `
		UPDATE purchase_orders
		SET status='rejected', review_notes=NULLIF($2,''), updated_at=NOW()
		WHERE id=$1`, id, notes,
	)
	if err != nil {
		return nil, fmt.Errorf("reject po: %w", err)
	}
	writeAudit(ctx, conn, "purchase_order", id, "reject", userID, ip)
	return r.getPOConn(ctx, conn, id)
}

func (r *Repository) CancelPO(ctx context.Context, tenant, id, userID, ip string) (*PurchaseOrder, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var currentStatus string
	if err := conn.QueryRow(ctx, `SELECT status FROM purchase_orders WHERE id = $1`, id).Scan(&currentStatus); err != nil {
		return nil, fmt.Errorf("get po status: %w", err)
	}
	if currentStatus == "cancelled" {
		return nil, ErrPOCancelled
	}
	if currentStatus != "draft" && currentStatus != "submitted" {
		return nil, fmt.Errorf("can only cancel draft or submitted purchase orders")
	}

	_, err = conn.Exec(ctx,
		`UPDATE purchase_orders SET status='cancelled', updated_at=NOW() WHERE id=$1`, id,
	)
	if err != nil {
		return nil, fmt.Errorf("cancel po: %w", err)
	}
	writeAudit(ctx, conn, "purchase_order", id, "cancel", userID, ip)
	return r.getPOConn(ctx, conn, id)
}

// ─── Supplier Invoices ────────────────────────────────────────────────────────

const invoiceColumns = `
	si.id, si.supplier_id, s.name,
	si.purchase_order_id, si.invoice_number, si.invoice_date, si.due_date,
	si.total_amount, si.paid_amount, si.balance_due, si.status,
	COALESCE(si.notes,''), si.created_at, si.updated_at`

func scanInvoice(row pgx.Row) (*SupplierInvoice, error) {
	var inv SupplierInvoice
	err := row.Scan(
		&inv.ID, &inv.SupplierID, &inv.SupplierName,
		&inv.PurchaseOrderID, &inv.InvoiceNumber, &inv.InvoiceDate, &inv.DueDate,
		&inv.TotalAmount, &inv.PaidAmount, &inv.BalanceDue, &inv.Status,
		&inv.Notes, &inv.CreatedAt, &inv.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *Repository) CreateInvoice(ctx context.Context, tenant, userID, ip string, req CreateInvoiceReq) (*SupplierInvoice, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	invoiceDate := time.Now()
	if req.InvoiceDate != "" {
		if t, err2 := time.Parse(time.RFC3339, req.InvoiceDate); err2 == nil {
			invoiceDate = t
		} else if t, err2 := time.Parse("2006-01-02", req.InvoiceDate); err2 == nil {
			invoiceDate = t
		}
	}

	var dueDate time.Time
	if t, err2 := time.Parse(time.RFC3339, req.DueDate); err2 == nil {
		dueDate = t
	} else if t, err2 := time.Parse("2006-01-02", req.DueDate); err2 == nil {
		dueDate = t
	} else {
		return nil, fmt.Errorf("invalid due_date format")
	}

	var poID *string
	if req.PurchaseOrderID != "" {
		poID = &req.PurchaseOrderID
	}

	var invID string
	err = conn.QueryRow(ctx, `
		INSERT INTO supplier_invoices
			(supplier_id, purchase_order_id, invoice_number, invoice_date, due_date, total_amount, notes)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7,''))
		RETURNING id`,
		req.SupplierID, poID, req.InvoiceNumber, invoiceDate, dueDate, req.TotalAmount, req.Notes,
	).Scan(&invID)
	if err != nil {
		return nil, fmt.Errorf("create invoice: %w", err)
	}

	writeAudit(ctx, conn, "supplier_invoice", invID, "create", userID, ip)
	return r.getInvoiceConn(ctx, conn, invID)
}

func (r *Repository) getInvoiceConn(ctx context.Context, conn *pgxpool.Conn, id string) (*SupplierInvoice, error) {
	inv, err := scanInvoice(conn.QueryRow(ctx, `
		SELECT `+invoiceColumns+`
		FROM supplier_invoices si
		JOIN suppliers s ON s.id = si.supplier_id
		WHERE si.id = $1`, id,
	))
	if err != nil {
		return nil, fmt.Errorf("get invoice: %w", err)
	}
	return inv, nil
}

func (r *Repository) GetInvoice(ctx context.Context, tenant, id string) (*SupplierInvoice, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()
	return r.getInvoiceConn(ctx, conn, id)
}

func (r *Repository) ListInvoices(ctx context.Context, tenant, supplierID, status string) ([]SupplierInvoice, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT `+invoiceColumns+`
		FROM supplier_invoices si
		JOIN suppliers s ON s.id = si.supplier_id
		WHERE ($1::uuid IS NULL OR si.supplier_id = $1::uuid)
		  AND ($2::text IS NULL OR si.status = $2::text)
		ORDER BY si.due_date ASC`,
		nullableUUID(supplierID), nullableText(status),
	)
	if err != nil {
		return nil, fmt.Errorf("list invoices: %w", err)
	}
	defer rows.Close()

	var invoices []SupplierInvoice
	for rows.Next() {
		inv, err := scanInvoice(rows)
		if err != nil {
			return nil, err
		}
		invoices = append(invoices, *inv)
	}
	if invoices == nil {
		invoices = []SupplierInvoice{}
	}
	return invoices, rows.Err()
}

func (r *Repository) RecordPayment(ctx context.Context, tenant, invoiceID, userID, ip string, req RecordPaymentReq) (*SupplierInvoice, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// Check balance
	var balanceDue float64
	if err := conn.QueryRow(ctx, `SELECT balance_due FROM supplier_invoices WHERE id = $1`, invoiceID).Scan(&balanceDue); err != nil {
		return nil, fmt.Errorf("get invoice balance: %w", err)
	}
	if balanceDue <= 0 {
		return nil, ErrInvAlreadyPaid
	}

	paidAt := time.Now()
	if req.PaidAt != "" {
		if t, err2 := time.Parse(time.RFC3339, req.PaidAt); err2 == nil {
			paidAt = t
		}
	}

	pm := req.PaymentMethod
	if pm == "" {
		pm = "bank_transfer"
	}

	_, err = conn.Exec(ctx, `
		INSERT INTO supplier_payments (invoice_id, amount, payment_method, reference, recorded_by, paid_at)
		VALUES ($1, $2, $3, NULLIF($4,''), $5, $6)`,
		invoiceID, req.Amount, pm, req.Reference, userID, paidAt,
	)
	if err != nil {
		return nil, fmt.Errorf("record payment: %w", err)
	}

	_, err = conn.Exec(ctx, `
		UPDATE supplier_invoices
		SET paid_amount = paid_amount + $2,
		    status = CASE WHEN paid_amount + $2 >= total_amount THEN 'paid' ELSE 'partial' END,
		    updated_at = NOW()
		WHERE id = $1`, invoiceID, req.Amount,
	)
	if err != nil {
		return nil, fmt.Errorf("update invoice payment: %w", err)
	}

	writeAudit(ctx, conn, "supplier_invoice", invoiceID, "pay", userID, ip)
	return r.getInvoiceConn(ctx, conn, invoiceID)
}

func (r *Repository) ListPayments(ctx context.Context, tenant, invoiceID string) ([]SupplierPayment, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT id, invoice_id, amount, payment_method,
		       COALESCE(reference,''), recorded_by, paid_at, created_at
		FROM supplier_payments
		WHERE invoice_id = $1
		ORDER BY paid_at DESC`, invoiceID,
	)
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}
	defer rows.Close()

	var payments []SupplierPayment
	for rows.Next() {
		var p SupplierPayment
		if err := rows.Scan(&p.ID, &p.InvoiceID, &p.Amount, &p.PaymentMethod,
			&p.Reference, &p.RecordedBy, &p.PaidAt, &p.CreatedAt); err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}
	if payments == nil {
		payments = []SupplierPayment{}
	}
	return payments, rows.Err()
}

// ─── Reports ──────────────────────────────────────────────────────────────────

func (r *Repository) GetOutstandingPOs(ctx context.Context, tenant, stationID, supplierID string) ([]PurchaseOrder, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT `+poColumns+`
		FROM purchase_orders po
		JOIN suppliers s ON s.id = po.supplier_id
		WHERE po.status IN ('submitted','approved','partially_delivered')
		  AND ($1::uuid IS NULL OR po.station_id  = $1::uuid)
		  AND ($2::uuid IS NULL OR po.supplier_id = $2::uuid)
		ORDER BY po.expected_delivery_date ASC NULLS LAST, po.created_at DESC`,
		nullableUUID(stationID), nullableUUID(supplierID),
	)
	if err != nil {
		return nil, fmt.Errorf("outstanding pos: %w", err)
	}
	defer rows.Close()

	// Collect POs first (rows must be closed before reusing conn for line items)
	var pos []PurchaseOrder
	for rows.Next() {
		po, err := scanPO(rows)
		if err != nil {
			return nil, err
		}
		pos = append(pos, *po)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	for i := range pos {
		items, err := r.loadLineItems(ctx, conn, pos[i].ID)
		if err != nil {
			return nil, err
		}
		pos[i].LineItems = items
	}
	if pos == nil {
		pos = []PurchaseOrder{}
	}
	return pos, nil
}

// InvoiceAgingRow aggregates invoice aging per supplier.
type InvoiceAgingRow struct {
	SupplierID   string  `json:"supplier_id"`
	SupplierName string  `json:"supplier_name"`
	UnpaidCount  int     `json:"unpaid_count"`
	TotalUnpaid  float64 `json:"total_unpaid"`
	OverdueCount int     `json:"overdue_count"`
	TotalOverdue float64 `json:"total_overdue"`
}

func (r *Repository) GetInvoiceAging(ctx context.Context, tenant, supplierID string) ([]InvoiceAgingRow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT
			s.id,
			s.name,
			COUNT(*) FILTER (WHERE si.status IN ('unpaid','partial'))                                     AS unpaid_count,
			COALESCE(SUM(si.balance_due) FILTER (WHERE si.status IN ('unpaid','partial')), 0)            AS total_unpaid,
			COUNT(*) FILTER (WHERE si.due_date < NOW() AND si.status IN ('unpaid','partial'))             AS overdue_count,
			COALESCE(SUM(si.balance_due) FILTER (WHERE si.due_date < NOW() AND si.status IN ('unpaid','partial')), 0) AS total_overdue
		FROM suppliers s
		JOIN supplier_invoices si ON si.supplier_id = s.id
		WHERE ($1::uuid IS NULL OR s.id = $1::uuid)
		GROUP BY s.id, s.name
		ORDER BY total_overdue DESC`,
		nullableUUID(supplierID),
	)
	if err != nil {
		return nil, fmt.Errorf("invoice aging: %w", err)
	}
	defer rows.Close()

	var result []InvoiceAgingRow
	for rows.Next() {
		var row InvoiceAgingRow
		if err := rows.Scan(
			&row.SupplierID, &row.SupplierName,
			&row.UnpaidCount, &row.TotalUnpaid,
			&row.OverdueCount, &row.TotalOverdue,
		); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	if result == nil {
		result = []InvoiceAgingRow{}
	}
	return result, rows.Err()
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func nullableUUID(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func nullableText(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func nullableTimestamp(s string) interface{} {
	if s == "" {
		return nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t
	}
	return nil
}
