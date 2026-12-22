// Package postgres stores the data in PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nuttapong111/resume/backend/internal/domain"
)

type Projects struct{ Pool *pgxpool.Pool }

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type highlightRow struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

const columns = `id::text, slug, section, status, position, title, summary, organization, period, role, overview,
	highlights, tags, client_name, hide_client, website_url, github_url, coalesce(cover_image_id::text, ''), created_at, updated_at`

func scan(row pgx.CollectableRow) (domain.Project, error) {
	var p domain.Project
	var hs []highlightRow
	err := row.Scan(&p.ID, &p.Slug, &p.Section, &p.Status, &p.Position, &p.Title, &p.Summary, &p.Organization, &p.Period, &p.Role, &p.Overview,
		&hs, &p.Tags, &p.ClientName, &p.HideClient, &p.WebsiteURL, &p.GithubURL, &p.CoverImageID, &p.CreatedAt, &p.UpdatedAt)
	for _, h := range hs {
		p.Highlights = append(p.Highlights, domain.Highlight(h))
	}
	return p, err
}

func highlightRows(p domain.Project) []highlightRow {
	hs := make([]highlightRow, 0, len(p.Highlights))
	for _, h := range p.Highlights {
		hs = append(hs, highlightRow(h))
	}
	return hs
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (r Projects) one(ctx context.Context, where string, args ...any) (domain.Project, error) {
	rows, err := r.Pool.Query(ctx, `SELECT `+columns+` FROM projects WHERE `+where, args...)
	if err != nil {
		return domain.Project{}, err
	}
	p, err := pgx.CollectExactlyOneRow(rows, scan)
	return p, notFound(err)
}

// notFound maps "no such row", and an id that is not a UUID, to the domain error.
func notFound(err error) error {
	var pg *pgconn.PgError
	if errors.Is(err, pgx.ErrNoRows) || errors.As(err, &pg) && pg.Code == "22P02" {
		return domain.ErrNotFound
	}
	return err
}

func (r Projects) List(ctx context.Context, onlyPublished bool) ([]domain.Project, error) {
	rows, err := r.Pool.Query(ctx, `SELECT `+columns+` FROM projects WHERE status = 'published' OR NOT $1 ORDER BY section, position, created_at`, onlyPublished)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scan)
}

func (r Projects) ByID(ctx context.Context, id string) (domain.Project, error) {
	return r.one(ctx, `id = $1`, id)
}

func (r Projects) PublishedBySlug(ctx context.Context, slug string) (domain.Project, error) {
	return r.one(ctx, `slug = $1 AND status = 'published'`, slug)
}

func insertProject(ctx context.Context, db execer, p domain.Project) error {
	_, err := db.Exec(ctx, `INSERT INTO projects (id, slug, section, status, position, title, summary, organization, period, role, overview,
		highlights, tags, client_name, hide_client, website_url, github_url, cover_image_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)`,
		p.ID, p.Slug, p.Section, p.Status, p.Position, p.Title, p.Summary, p.Organization, p.Period, p.Role, p.Overview,
		highlightRows(p), nonNil(p.Tags), p.ClientName, p.HideClient, p.WebsiteURL, p.GithubURL, nullable(p.CoverImageID))
	return err
}

const endOfSection = `SELECT coalesce(max(position), -1) + 1 FROM projects WHERE section = $1`

func (r Projects) Create(ctx context.Context, p domain.Project) (domain.Project, error) {
	err := pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, endOfSection, p.Section).Scan(&p.Position); err != nil {
			return err
		}
		return insertProject(ctx, tx, p)
	})
	if err != nil {
		return domain.Project{}, err
	}
	return r.ByID(ctx, p.ID)
}

func (r Projects) Update(ctx context.Context, p domain.Project) (domain.Project, error) {
	tag, err := r.Pool.Exec(ctx, `UPDATE projects SET
		position = CASE WHEN section = $2 THEN position ELSE (SELECT coalesce(max(o.position), -1) + 1 FROM projects o WHERE o.section = $2) END,
		section = $2, status = $3, title = $4, summary = $5, organization = $6, period = $7, role = $8, overview = $9,
		highlights = $10, tags = $11, client_name = $12, hide_client = $13, website_url = $14, github_url = $15, cover_image_id = $16, updated_at = now()
		WHERE id = $1`,
		p.ID, p.Section, p.Status, p.Title, p.Summary, p.Organization, p.Period, p.Role, p.Overview,
		highlightRows(p), nonNil(p.Tags), p.ClientName, p.HideClient, p.WebsiteURL, p.GithubURL, nullable(p.CoverImageID))
	if err := affected(tag, err); err != nil {
		return domain.Project{}, err
	}
	return r.ByID(ctx, p.ID)
}

func affected(tag pgconn.CommandTag, err error) error {
	if err != nil {
		return notFound(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r Projects) SetStatus(ctx context.Context, id string, s domain.Status) error {
	return affected(r.Pool.Exec(ctx, `UPDATE projects SET status = $2, updated_at = now() WHERE id = $1`, id, s))
}

func (r Projects) Reorder(ctx context.Context, section domain.Section, ids []string) error {
	_, err := r.Pool.Exec(ctx, `UPDATE projects p SET position = o.n - 1
		FROM unnest($2::uuid[]) WITH ORDINALITY AS o (id, n) WHERE p.id = o.id AND p.section = $1`, section, nonNil(ids))
	return notFound(err)
}

func (r Projects) Delete(ctx context.Context, id string) error {
	return affected(r.Pool.Exec(ctx, `DELETE FROM projects WHERE id = $1`, id))
}

type Images struct{ Pool *pgxpool.Pool }

func (r Images) Save(ctx context.Context, img domain.Image) error {
	_, err := r.Pool.Exec(ctx, `INSERT INTO images (id, content_type, data) VALUES ($1, $2, $3)`, img.ID, img.ContentType, img.Data)
	return err
}

func (r Images) ByID(ctx context.Context, id string) (domain.Image, error) {
	img := domain.Image{ID: id}
	err := r.Pool.QueryRow(ctx, `SELECT content_type, data FROM images WHERE id = $1`, id).Scan(&img.ContentType, &img.Data)
	return img, notFound(err)
}

func (r Images) Exists(ctx context.Context, id string) (bool, error) {
	var ok bool
	err := notFound(r.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM images WHERE id = $1)`, id).Scan(&ok))
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	return ok, err
}

func (r Images) DeleteUnused(ctx context.Context, age time.Duration) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM images i WHERE i.created_at < now() - make_interval(secs => $1)
		AND NOT EXISTS (SELECT 1 FROM projects p WHERE p.cover_image_id = i.id)`, age.Seconds())
	return err
}
