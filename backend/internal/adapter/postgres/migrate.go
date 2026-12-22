package postgres

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nuttapong111/resume/backend/internal/domain"
)

//go:embed migrations/*.sql
var migrations embed.FS

//go:embed seed/*
var seedFiles embed.FS

// Migrate brings the database up to date. Each step runs once, in its own
// transaction, and a lock keeps two starting servers from racing.
func Migrate(ctx context.Context, pool *pgxpool.Pool, newID func() string) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	const lock = 727401
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, lock); err != nil {
		return err
	}
	defer conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock($1)`, lock)
	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	once := func(name string, step func(pgx.Tx) error) error {
		return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			tag, err := tx.Exec(ctx, `INSERT INTO schema_migrations (name) VALUES ($1) ON CONFLICT DO NOTHING`, name)
			if err != nil || tag.RowsAffected() == 0 {
				return err
			}
			if err := step(tx); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			return nil
		})
	}
	names, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	for _, name := range names {
		sql, err := migrations.ReadFile(name)
		if err != nil {
			return err
		}
		if err := once(name, func(tx pgx.Tx) error { _, err := tx.Exec(ctx, string(sql)); return err }); err != nil {
			return err
		}
	}
	return once("seed/projects.json", func(tx pgx.Tx) error { return seed(ctx, tx, newID) })
}

// seed adds the first projects. It is recorded like a migration, so projects
// the owner deletes later do not come back.
func seed(ctx context.Context, tx pgx.Tx, newID func() string) error {
	raw, err := seedFiles.ReadFile("seed/projects.json")
	if err != nil {
		return err
	}
	var items []struct {
		domain.Project
		Cover, CoverType string
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		return err
	}
	for i, it := range items {
		data, err := seedFiles.ReadFile("seed/" + it.Cover)
		if err != nil {
			return err
		}
		p := it.Project
		p.ID, p.CoverImageID, p.Position, p.Status = newID(), newID(), i, domain.StatusPublished
		if err := p.Validate(); err != nil {
			return fmt.Errorf("%s: %w", p.Slug, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO images (id, content_type, data) VALUES ($1, $2, $3)`, p.CoverImageID, it.CoverType, data); err != nil {
			return err
		}
		if err := insertProject(ctx, tx, p); err != nil {
			return err
		}
	}
	return nil
}
