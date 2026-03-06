package users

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

// ─── Internal row (includes credential hashes — never sent to the client) ─────

type userRow struct {
	User
	PasswordHash *string
	PINHash      *string
	FailedLogins int
}

// ─── Bootstrap ────────────────────────────────────────────────────────────────

// HasAnyUser returns true if at least one user exists in the tenant schema.
// Used by the bootstrap endpoint to block it once a super_admin is created.
func (r *Repository) HasAnyUser(ctx context.Context, tenant string) (bool, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return false, err
	}
	defer conn.Release()

	var exists bool
	err = conn.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users LIMIT 1)`).Scan(&exists)
	return exists, err
}

// ─── User CRUD ────────────────────────────────────────────────────────────────

func (r *Repository) CreateUser(ctx context.Context, tenant string, u userRow) (*User, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var created User
	err = conn.QueryRow(ctx, `
		INSERT INTO users (
			employee_id, name, email, phone, role, scope_id,
			password_hash, pin_hash, must_change_credential
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING id, employee_id, name, email, phone, role, scope_id,
		          must_change_credential, is_active, locked_at, last_login_at,
		          created_at, updated_at
	`,
		u.EmployeeID, u.Name, u.Email, u.Phone, u.Role, u.ScopeID,
		u.PasswordHash, u.PINHash, true,
	).Scan(
		&created.ID, &created.EmployeeID, &created.Name, &created.Email,
		&created.Phone, &created.Role, &created.ScopeID,
		&created.MustChangeCredential, &created.IsActive, &created.LockedAt,
		&created.LastLoginAt, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert user: %w", err)
	}
	return &created, nil
}

func (r *Repository) GetUserByID(ctx context.Context, tenant, id string) (*User, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	u, err := scanUser(conn.QueryRow(ctx, `
		SELECT id, employee_id, name, email, phone, role, scope_id,
		       must_change_credential, is_active, locked_at, last_login_at,
		       created_at, updated_at
		FROM users WHERE id = $1
	`, id))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	u.Stations, err = r.getStations(ctx, conn, id)
	return u, err
}

func (r *Repository) ListUsers(ctx context.Context, tenant string) ([]User, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT id, employee_id, name, email, phone, role, scope_id,
		       must_change_credential, is_active, locked_at, last_login_at,
		       created_at, updated_at
		FROM users
		ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *u)
	}
	return list, rows.Err()
}

func (r *Repository) UpdateUser(ctx context.Context, tenant, id string, req UpdateUserReq) (*User, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	u, err := scanUser(conn.QueryRow(ctx, `
		UPDATE users SET
			name      = COALESCE($2, name),
			email     = COALESCE($3, email),
			phone     = COALESCE($4, phone),
			scope_id  = COALESCE($5, scope_id),
			is_active = COALESCE($6, is_active),
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, employee_id, name, email, phone, role, scope_id,
		          must_change_credential, is_active, locked_at, last_login_at,
		          created_at, updated_at
	`, id, req.Name, req.Email, req.Phone, req.ScopeID, req.IsActive))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}

	// Replace station assignments if provided
	if req.Stations != nil {
		if err := r.replaceStations(ctx, conn, id, req.Stations); err != nil {
			return nil, err
		}
		u.Stations = req.Stations
	} else {
		u.Stations, _ = r.getStations(ctx, conn, id)
	}

	return u, nil
}

// ─── Station assignments ──────────────────────────────────────────────────────

func (r *Repository) AssignStations(ctx context.Context, tenant, userID string, stationIDs []string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()
	return r.replaceStations(ctx, conn, userID, stationIDs)
}

// replaceStations deletes existing assignments and inserts the new set.
// Called with an already-scoped connection so the caller controls the transaction.
func (r *Repository) replaceStations(ctx context.Context, conn *pgxpool.Conn, userID string, stationIDs []string) error {
	if _, err := conn.Exec(ctx, `DELETE FROM user_stations WHERE user_id = $1`, userID); err != nil {
		return fmt.Errorf("clear stations: %w", err)
	}
	for _, sid := range stationIDs {
		if _, err := conn.Exec(ctx,
			`INSERT INTO user_stations (user_id, station_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`,
			userID, sid,
		); err != nil {
			return fmt.Errorf("assign station %s: %w", sid, err)
		}
	}
	return nil
}

func (r *Repository) getStations(ctx context.Context, conn *pgxpool.Conn, userID string) ([]string, error) {
	rows, err := conn.Query(ctx,
		`SELECT station_id FROM user_stations WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var sid string
		if err := rows.Scan(&sid); err != nil {
			return nil, err
		}
		ids = append(ids, sid)
	}
	return ids, rows.Err()
}

// IsAssignedToStation returns true if the user has an assignment to the given station.
func (r *Repository) IsAssignedToStation(ctx context.Context, conn *pgxpool.Conn, userID, stationID string) (bool, error) {
	var exists bool
	err := conn.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM user_stations WHERE user_id=$1 AND station_id=$2
		)
	`, userID, stationID).Scan(&exists)
	return exists, err
}

// ─── Credential management ────────────────────────────────────────────────────

func (r *Repository) UpdatePasswordHash(ctx context.Context, tenant, userID, hash string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx, `
		UPDATE users
		SET password_hash = $2, must_change_credential = false, updated_at = NOW()
		WHERE id = $1
	`, userID, hash)
	return err
}

func (r *Repository) UpdatePINHash(ctx context.Context, tenant, userID, hash string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx, `
		UPDATE users
		SET pin_hash = $2, must_change_credential = false, updated_at = NOW()
		WHERE id = $1
	`, userID, hash)
	return err
}

// ─── Login helpers ────────────────────────────────────────────────────────────

// GetUserRowByID fetches the full userRow (including hashes) by UUID.
// Used internally for credential changes.
func (r *Repository) GetUserRowByID(ctx context.Context, tenant, id string) (*userRow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var row userRow
	err = conn.QueryRow(ctx, `
		SELECT id, employee_id, name, email, phone, role, scope_id,
		       password_hash, pin_hash, failed_login_attempts,
		       must_change_credential, is_active, locked_at, last_login_at,
		       created_at, updated_at
		FROM users WHERE id = $1
	`, id).Scan(
		&row.ID, &row.EmployeeID, &row.Name, &row.Email, &row.Phone,
		&row.Role, &row.ScopeID, &row.PasswordHash, &row.PINHash,
		&row.FailedLogins, &row.MustChangeCredential, &row.IsActive,
		&row.LockedAt, &row.LastLoginAt, &row.CreatedAt, &row.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &row, err
}

// GetUserForLogin fetches the full userRow (including hashes) by email.
// Returns nil if not found.
func (r *Repository) GetUserForLogin(ctx context.Context, tenant, email string) (*userRow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var row userRow
	err = conn.QueryRow(ctx, `
		SELECT id, employee_id, name, email, phone, role, scope_id,
		       password_hash, pin_hash, failed_login_attempts,
		       must_change_credential, is_active, locked_at, last_login_at,
		       created_at, updated_at
		FROM users WHERE email = $1
	`, email).Scan(
		&row.ID, &row.EmployeeID, &row.Name, &row.Email, &row.Phone,
		&row.Role, &row.ScopeID, &row.PasswordHash, &row.PINHash,
		&row.FailedLogins, &row.MustChangeCredential, &row.IsActive,
		&row.LockedAt, &row.LastLoginAt, &row.CreatedAt, &row.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &row, err
}

// GetUserForPINLogin fetches the full userRow by employee_id.
func (r *Repository) GetUserForPINLogin(ctx context.Context, tenant, employeeID string) (*userRow, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	var row userRow
	err = conn.QueryRow(ctx, `
		SELECT id, employee_id, name, email, phone, role, scope_id,
		       password_hash, pin_hash, failed_login_attempts,
		       must_change_credential, is_active, locked_at, last_login_at,
		       created_at, updated_at
		FROM users WHERE employee_id = $1
	`, employeeID).Scan(
		&row.ID, &row.EmployeeID, &row.Name, &row.Email, &row.Phone,
		&row.Role, &row.ScopeID, &row.PasswordHash, &row.PINHash,
		&row.FailedLogins, &row.MustChangeCredential, &row.IsActive,
		&row.LockedAt, &row.LastLoginAt, &row.CreatedAt, &row.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}

	// Also fetch station assignments
	stationConn, err2 := db.SetSearchPath(ctx, r.pool, tenant)
	if err2 == nil {
		defer stationConn.Release()
		row.Stations, _ = r.getStations(ctx, stationConn, row.ID)
	}

	return &row, err
}

// RecordFailedLogin increments the failed counter and locks the account
// if the threshold is reached.
func (r *Repository) RecordFailedLogin(ctx context.Context, tenant, userID string, maxAttempts int) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx, `
		UPDATE users SET
			failed_login_attempts = failed_login_attempts + 1,
			locked_at = CASE
				WHEN failed_login_attempts + 1 >= $2 THEN NOW()
				ELSE locked_at
			END,
			updated_at = NOW()
		WHERE id = $1
	`, userID, maxAttempts)
	return err
}

// RecordSuccessfulLogin resets the failed counter and updates last_login_at.
func (r *Repository) RecordSuccessfulLogin(ctx context.Context, tenant, userID string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx, `
		UPDATE users SET
			failed_login_attempts = 0,
			locked_at             = NULL,
			last_login_at         = NOW(),
			updated_at            = NOW()
		WHERE id = $1
	`, userID)
	return err
}

// ─── Activity log ─────────────────────────────────────────────────────────────

type ActivityAction string

const (
	ActionLogin           ActivityAction = "login"
	ActionLoginFailed     ActivityAction = "login_failed"
	ActionLocked          ActivityAction = "locked"
	ActionLogout          ActivityAction = "logout"
	ActionPasswordChanged ActivityAction = "password_changed"
	ActionPINChanged      ActivityAction = "pin_changed"
)

func (r *Repository) WriteActivity(ctx context.Context, tenant, userID string, action ActivityAction, ip, ua string, meta interface{}) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return
	}
	defer conn.Release()

	var metaJSON []byte
	if meta != nil {
		metaJSON, _ = json.Marshal(meta)
	}

	_, _ = conn.Exec(ctx, `
		INSERT INTO user_activity_log (user_id, action, ip_address, user_agent, metadata)
		VALUES ($1, $2, $3, $4, $5)
	`, userID, action, ip, ua, metaJSON)
}

// ─── Role change log ──────────────────────────────────────────────────────────

func (r *Repository) WriteRoleChange(ctx context.Context, tenant, userID, changedByID string, oldRole, newRole Role, reason string) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return
	}
	defer conn.Release()

	_, _ = conn.Exec(ctx, `
		INSERT INTO role_change_log (user_id, old_role, new_role, changed_by, reason)
		VALUES ($1, $2, $3, $4, $5)
	`, userID, string(oldRole), string(newRole), changedByID, reason)
}

// ─── Scan helpers ─────────────────────────────────────────────────────────────

type scannable interface {
	Scan(dest ...any) error
}

func scanUser(row scannable) (*User, error) {
	var u User
	err := row.Scan(
		&u.ID, &u.EmployeeID, &u.Name, &u.Email, &u.Phone,
		&u.Role, &u.ScopeID, &u.MustChangeCredential, &u.IsActive,
		&u.LockedAt, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// isLocked returns true if the user account is currently locked.
func isLocked(u *userRow) bool {
	return u.LockedAt != nil && u.LockedAt.Before(time.Now())
}
