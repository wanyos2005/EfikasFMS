package coa

import (
	"context"
	"errors"
	"fmt"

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

const accountCols = `id, code, name, type, is_system, is_active, created_at, updated_at`

func scanAccount(row interface{ Scan(...any) error }) (*Account, error) {
	var a Account
	err := row.Scan(&a.ID, &a.Code, &a.Name, &a.Type, &a.IsSystem, &a.IsActive, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *Repository) List(ctx context.Context, tenant, accountType string) ([]Account, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, `
		SELECT `+accountCols+`
		FROM chart_of_accounts
		WHERE is_active = true
		  AND ($1 = '' OR type = $1)
		ORDER BY code`, accountType,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]Account, 0)
	for rows.Next() {
		a, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *a)
	}
	return list, rows.Err()
}

func (r *Repository) Get(ctx context.Context, tenant, id string) (*Account, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	a, err := scanAccount(conn.QueryRow(ctx,
		`SELECT `+accountCols+` FROM chart_of_accounts WHERE id = $1`, id,
	))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return a, err
}

func (r *Repository) Create(ctx context.Context, tenant string, req CreateAccountReq) (*Account, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	a, err := scanAccount(conn.QueryRow(ctx, `
		INSERT INTO chart_of_accounts (code, name, type)
		VALUES ($1, $2, $3)
		RETURNING `+accountCols,
		req.Code, req.Name, req.Type,
	))
	if err != nil {
		return nil, fmt.Errorf("create account: %w", err)
	}
	return a, nil
}

func (r *Repository) Update(ctx context.Context, tenant, id string, req UpdateAccountReq) (*Account, error) {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	// Block modification of system accounts' type; allow name/code/active changes
	a, err := scanAccount(conn.QueryRow(ctx, `
		UPDATE chart_of_accounts SET
			code       = COALESCE($2, code),
			name       = COALESCE($3, name),
			is_active  = COALESCE($4, is_active),
			updated_at = NOW()
		WHERE id = $1 AND NOT is_system
		RETURNING `+accountCols,
		id, req.Code, req.Name, req.IsActive,
	))
	if err == pgx.ErrNoRows {
		// Could be system account or not found
		return nil, errors.New("account not found or is a system account")
	}
	if err != nil {
		return nil, fmt.Errorf("update account: %w", err)
	}
	return a, nil
}

func (r *Repository) Delete(ctx context.Context, tenant, id string) error {
	conn, err := db.SetSearchPath(ctx, r.pool, tenant)
	if err != nil {
		return err
	}
	defer conn.Release()

	tag, err := conn.Exec(ctx,
		`UPDATE chart_of_accounts SET is_active = false, updated_at = NOW()
		 WHERE id = $1 AND NOT is_system`, id,
	)
	if err != nil {
		return fmt.Errorf("delete account: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("account not found or is a system account")
	}
	return nil
}
