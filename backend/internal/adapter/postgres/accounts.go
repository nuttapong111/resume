package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nuttapong111/resume/backend/internal/domain"
)

type Accounts struct{ Pool *pgxpool.Pool }

func (r Accounts) Admin(ctx context.Context) (domain.Admin, error) {
	var a domain.Admin
	err := r.Pool.QueryRow(ctx, `SELECT email, password_hash FROM admin`).Scan(&a.Email, &a.PasswordHash)
	return a, notFound(err)
}

func (r Accounts) ReplaceAdmin(ctx context.Context, a domain.Admin) error {
	return pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO admin (email, password_hash) VALUES ($1, $2)
			ON CONFLICT (only_row) DO UPDATE SET email = $1, password_hash = $2, updated_at = now()`, a.Email, a.PasswordHash); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM sessions`)
		return err
	})
}

func (r Accounts) SaveSession(ctx context.Context, s domain.Session) error {
	return pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE expires_at < now()`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO sessions (token_hash, expires_at) VALUES ($1, $2)`, s.TokenHash, s.ExpiresAt)
		return err
	})
}

func (r Accounts) SessionValid(ctx context.Context, hash string, now time.Time) (bool, error) {
	var ok bool
	err := r.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM sessions WHERE token_hash = $1 AND expires_at > $2)`, hash, now).Scan(&ok)
	return ok, err
}

func (r Accounts) DeleteSession(ctx context.Context, hash string) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, hash)
	return err
}
