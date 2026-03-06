package pumps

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

// ─── Errors ───────────────────────────────────────────────────────────────────

// ErrNozzleNotOnPump is returned when the nozzle_id does not belong to the pump.
var ErrNozzleNotOnPump = errors.New("nozzle does not belong to this pump")

// ErrDuplicateReading is returned when a reading of this type already exists
// for the nozzle+shift combination.
var ErrDuplicateReading = errors.New("a reading of this type already exists for this nozzle and shift")

// ─── Pump readings ────────────────────────────────────────────────────────────

// CreateReading inserts a new meter reading.
// It verifies via a WHERE EXISTS subquery that the nozzle belongs to the pump.
func (r *Repository) CreateReading(ctx context.Context, tenant, pumpID, userID string, req CreateReadingReq) (*PumpReading, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var reading PumpReading
	err = conn.QueryRow(ctx, `
		INSERT INTO pump_readings (nozzle_id, shift_id, reading_type, meter_value, recorded_by)
		SELECT $1, $2, $3, $4, $5
		WHERE EXISTS (
			SELECT 1 FROM nozzles WHERE id = $1 AND pump_id = $6
		)
		RETURNING id, nozzle_id, shift_id, reading_type, meter_value,
		          recorded_by, recorded_at, created_at
	`,
		req.NozzleID, req.ShiftID, req.ReadingType, req.MeterValue, userID, pumpID,
	).Scan(
		&reading.ID, &reading.NozzleID, &reading.ShiftID,
		&reading.ReadingType, &reading.MeterValue,
		&reading.RecordedBy, &reading.RecordedAt, &reading.CreatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, ErrNozzleNotOnPump
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateReading
		}
		return nil, fmt.Errorf("create reading: %w", err)
	}
	return &reading, nil
}

// ListReadings returns all readings for nozzles that belong to the given pump.
// Optional filter by shift_id via query param.
func (r *Repository) ListReadings(ctx context.Context, tenant, pumpID, shiftID string) ([]PumpReading, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT pr.id, pr.nozzle_id, pr.shift_id, pr.reading_type, pr.meter_value,
		       pr.recorded_by, pr.recorded_at, pr.created_at
		FROM pump_readings pr
		JOIN nozzles n ON n.id = pr.nozzle_id
		WHERE n.pump_id = $1
		  AND ($2::UUID IS NULL OR pr.shift_id = $2)
		ORDER BY pr.recorded_at DESC
	`, pumpID, nullIfEmpty(shiftID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []PumpReading
	for rows.Next() {
		var pr PumpReading
		if err := rows.Scan(
			&pr.ID, &pr.NozzleID, &pr.ShiftID, &pr.ReadingType, &pr.MeterValue,
			&pr.RecordedBy, &pr.RecordedAt, &pr.CreatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, pr)
	}
	return list, rows.Err()
}

// ─── Pump downtime ────────────────────────────────────────────────────────────

func (r *Repository) CreateDowntime(ctx context.Context, tenant, pumpID, userID string, req CreateDowntimeReq) (*PumpDowntime, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var dt PumpDowntime
	err = conn.QueryRow(ctx, `
		INSERT INTO pump_downtime (pump_id, shift_id, reason, recorded_by)
		VALUES ($1, $2, NULLIF($3, ''), $4)
		RETURNING id, pump_id, shift_id, COALESCE(reason, ''),
		          started_at, ended_at, recorded_by, created_at
	`, pumpID, req.ShiftID, req.Reason, userID).Scan(
		&dt.ID, &dt.PumpID, &dt.ShiftID, &dt.Reason,
		&dt.StartedAt, &dt.EndedAt, &dt.RecordedBy, &dt.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create downtime: %w", err)
	}
	return &dt, nil
}

// ─── Helper ───────────────────────────────────────────────────────────────────

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
