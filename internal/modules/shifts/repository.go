package shifts

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"fuel-erp/internal/db"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// ─── Scan helpers ─────────────────────────────────────────────────────────────

type scannable interface {
	Scan(dest ...any) error
}

func scanShift(row scannable) (*Shift, error) {
	var s Shift
	err := row.Scan(
		&s.ID, &s.StationID, &s.CashierID, &s.TemplateID, &s.TemplateName,
		&s.Status, &s.OpenedAt, &s.ClosedAt,
		&s.OpeningCash, &s.ClosingCash,
		&s.Notes, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// shiftSelectCols is the column list for reading shifts joined with template name.
// Use with: FROM shifts s LEFT JOIN shift_templates st ON st.id = s.template_id
const shiftSelectCols = `
	s.id, s.station_id, s.cashier_id, s.template_id,
	COALESCE(st.name, ''), s.status,
	s.opened_at, s.closed_at,
	s.opening_cash, s.closing_cash,
	COALESCE(s.notes, ''), s.created_at, s.updated_at`

// shiftReturnCTE appends to a CTE named "s" to produce the same columns.
const shiftReturnCTE = `
	SELECT ` + shiftSelectCols + `
	FROM s
	LEFT JOIN shift_templates st ON st.id = s.template_id`

// ─── Sentinel errors ──────────────────────────────────────────────────────────

var ErrShiftAlreadyOpen = errors.New("shift already open for this station")

// ─── Open shift ───────────────────────────────────────────────────────────────

func (r *Repository) OpenShift(ctx context.Context, tenant, stationID, cashierID string, req OpenShiftReq) (*Shift, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	s, err := scanShift(conn.QueryRow(ctx, `
		WITH s AS (
			INSERT INTO shifts (station_id, cashier_id, opening_cash, notes, template_id)
			VALUES ($1, $2, $3, NULLIF($4, ''), $5)
			RETURNING *
		)`+shiftReturnCTE,
		stationID, cashierID, req.OpeningCash, req.Notes, req.TemplateID,
	))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrShiftAlreadyOpen
		}
		return nil, fmt.Errorf("open shift: %w", err)
	}
	return s, nil
}

// ─── Get shift ────────────────────────────────────────────────────────────────

func (r *Repository) GetShift(ctx context.Context, tenant, id string) (*Shift, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	s, err := scanShift(conn.QueryRow(ctx, `
		SELECT`+shiftSelectCols+`
		FROM shifts s
		LEFT JOIN shift_templates st ON st.id = s.template_id
		WHERE s.id = $1`, id,
	))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

// ─── List shifts ──────────────────────────────────────────────────────────────

func (r *Repository) ListShifts(ctx context.Context, tenant string, f ListFilter) ([]Shift, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT`+shiftSelectCols+`
		FROM shifts s
		LEFT JOIN shift_templates st ON st.id = s.template_id
		WHERE ($1::UUID IS NULL OR s.station_id = $1)
		  AND ($2::TEXT IS NULL OR s.status     = $2)
		ORDER BY s.opened_at DESC`,
		nullIfEmpty(string(f.StationID)),
		nullIfEmpty(string(f.Status)),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]Shift, 0)
	for rows.Next() {
		s, err := scanShift(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *s)
	}
	return list, rows.Err()
}

// ─── Close shift ──────────────────────────────────────────────────────────────

func (r *Repository) CloseShift(ctx context.Context, tenant, id string, req CloseShiftReq) (*Shift, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	s, err := scanShift(conn.QueryRow(ctx, `
		WITH s AS (
			UPDATE shifts SET
				status       = 'closed',
				closed_at    = NOW(),
				closing_cash = $2,
				notes        = CASE WHEN $3 = '' THEN notes ELSE $3 END,
				updated_at   = NOW()
			WHERE id = $1 AND status = 'open'
			RETURNING *
		)`+shiftReturnCTE,
		id, req.ClosingCash, req.Notes,
	))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("close shift: %w", err)
	}
	return s, nil
}

// ─── Reopen shift ─────────────────────────────────────────────────────────────

func (r *Repository) ReopenShift(ctx context.Context, tenant, id string) (*Shift, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	s, err := scanShift(conn.QueryRow(ctx, `
		WITH s AS (
			UPDATE shifts SET
				status     = 'open',
				closed_at  = NULL,
				updated_at = NOW()
			WHERE id = $1 AND status = 'closed'
			RETURNING *
		)`+shiftReturnCTE,
		id,
	))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrShiftAlreadyOpen
		}
		return nil, fmt.Errorf("reopen shift: %w", err)
	}
	return s, nil
}

// ─── Shift Templates ──────────────────────────────────────────────────────────

func scanTemplate(row scannable) (*ShiftTemplate, error) {
	var t ShiftTemplate
	err := row.Scan(
		&t.ID, &t.StationID, &t.Name,
		&t.StartTime, &t.EndTime,
		&t.OrderIndex, &t.IsActive,
		&t.CreatedBy, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

const templateCols = `
	id, station_id, name,
	to_char(start_time, 'HH24:MI'), to_char(end_time, 'HH24:MI'),
	order_index, is_active,
	COALESCE(created_by::TEXT, ''), created_at, updated_at`

func (r *Repository) CreateTemplate(ctx context.Context, tenant, createdBy string, req CreateTemplateReq) (*ShiftTemplate, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	t, err := scanTemplate(conn.QueryRow(ctx, `
		INSERT INTO shift_templates (station_id, name, start_time, end_time, order_index, created_by)
		VALUES ($1, $2, $3::TIME, $4::TIME, $5, $6::UUID)
		RETURNING`+templateCols,
		req.StationID, req.Name, req.StartTime, req.EndTime, req.OrderIndex, nullIfEmpty(createdBy),
	))
	if err != nil {
		return nil, fmt.Errorf("create template: %w", err)
	}
	return t, nil
}

func (r *Repository) ListTemplates(ctx context.Context, tenant, stationID string) ([]ShiftTemplate, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT`+templateCols+`
		FROM shift_templates
		WHERE ($1::UUID IS NULL OR station_id = $1)
		ORDER BY station_id, order_index, name`,
		nullIfEmpty(stationID),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]ShiftTemplate, 0)
	for rows.Next() {
		t, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *t)
	}
	return list, rows.Err()
}

func (r *Repository) GetTemplate(ctx context.Context, tenant, id string) (*ShiftTemplate, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	t, err := scanTemplate(conn.QueryRow(ctx,
		`SELECT`+templateCols+` FROM shift_templates WHERE id = $1`, id,
	))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *Repository) UpdateTemplate(ctx context.Context, tenant, id string, req UpdateTemplateReq) (*ShiftTemplate, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	t, err := scanTemplate(conn.QueryRow(ctx, `
		UPDATE shift_templates SET
			name        = COALESCE($2,          name),
			start_time  = COALESCE($3::TIME,    start_time),
			end_time    = COALESCE($4::TIME,    end_time),
			order_index = COALESCE($5,          order_index),
			is_active   = COALESCE($6,          is_active),
			updated_at  = NOW()
		WHERE id = $1
		RETURNING`+templateCols,
		id, req.Name, req.StartTime, req.EndTime, req.OrderIndex, req.IsActive,
	))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("update template: %w", err)
	}
	return t, nil
}

func (r *Repository) DeleteTemplate(ctx context.Context, tenant, id string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx,
		`UPDATE shift_templates SET is_active = false, updated_at = NOW() WHERE id = $1`, id,
	)
	return err
}

// ─── Pump Assignments ─────────────────────────────────────────────────────────

func scanAssignment(row scannable) (*PumpAssignment, error) {
	var a PumpAssignment
	err := row.Scan(
		&a.ID, &a.ShiftID, &a.PumpID, &a.CashierID, &a.AssignedAt,
		&a.PumpName, &a.CashierName,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// AssignPump upserts a cashier→pump assignment for the given shift.
// Re-assigning the same pump to a different cashier is allowed.
func (r *Repository) AssignPump(ctx context.Context, tenant, shiftID string, req AssignPumpReq) (*PumpAssignment, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	a, err := scanAssignment(conn.QueryRow(ctx, `
		WITH ins AS (
			INSERT INTO shift_pump_assignments (shift_id, pump_id, cashier_id)
			VALUES ($1, $2, $3)
			ON CONFLICT (shift_id, pump_id) DO UPDATE
				SET cashier_id  = EXCLUDED.cashier_id,
				    assigned_at = NOW()
			RETURNING *
		)
		SELECT ins.id, ins.shift_id, ins.pump_id, ins.cashier_id, ins.assigned_at,
		       p.name, COALESCE(u.name, u.employee_id, '')
		FROM ins
		JOIN pumps p ON p.id = ins.pump_id
		JOIN users u ON u.id = ins.cashier_id`,
		shiftID, req.PumpID, req.CashierID,
	))
	if err != nil {
		return nil, fmt.Errorf("assign pump: %w", err)
	}
	return a, nil
}

func (r *Repository) ListAssignments(ctx context.Context, tenant, shiftID string) ([]PumpAssignment, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT spa.id, spa.shift_id, spa.pump_id, spa.cashier_id, spa.assigned_at,
		       p.name, COALESCE(u.name, u.employee_id, '')
		FROM shift_pump_assignments spa
		JOIN pumps p ON p.id = spa.pump_id
		JOIN users u ON u.id = spa.cashier_id
		WHERE spa.shift_id = $1
		ORDER BY p.name`, shiftID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]PumpAssignment, 0)
	for rows.Next() {
		a, err := scanAssignment(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *a)
	}
	return list, rows.Err()
}

func (r *Repository) RemoveAssignment(ctx context.Context, tenant, id string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx,
		`DELETE FROM shift_pump_assignments WHERE id = $1`, id,
	)
	return err
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
