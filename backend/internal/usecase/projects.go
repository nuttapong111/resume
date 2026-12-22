package usecase

import (
	"context"
	"strings"

	"github.com/nuttapong111/resume/backend/internal/domain"
)

type Projects struct {
	repo   ProjectRepository
	images ImageRepository
	ids    TokenSource
}

func NewProjects(r ProjectRepository, i ImageRepository, t TokenSource) *Projects {
	return &Projects{repo: r, images: i, ids: t}
}

func (u *Projects) ListPublished(ctx context.Context) ([]domain.Project, error) {
	return u.repo.List(ctx, true)
}

func (u *Projects) PublishedBySlug(ctx context.Context, slug string) (domain.Project, error) {
	return u.repo.PublishedBySlug(ctx, slug)
}

func (u *Projects) ListAll(ctx context.Context) ([]domain.Project, error) {
	return u.repo.List(ctx, false)
}

func (u *Projects) Get(ctx context.Context, id string) (domain.Project, error) {
	return u.repo.ByID(ctx, id)
}

func (u *Projects) Create(ctx context.Context, p domain.Project) (domain.Project, error) {
	if err := u.check(ctx, &p); err != nil {
		return domain.Project{}, err
	}
	p.ID = u.ids.NewID()
	p.Slug = slugFor(p.Title, p.ID)
	return u.repo.Create(ctx, p)
}

// Update keeps the slug, so links that were already shared keep working.
func (u *Projects) Update(ctx context.Context, id string, p domain.Project) (domain.Project, error) {
	p.ID = id
	if err := u.check(ctx, &p); err != nil {
		return domain.Project{}, err
	}
	return u.repo.Update(ctx, p)
}

func (u *Projects) SetStatus(ctx context.Context, id string, s domain.Status) error {
	if !s.Valid() {
		return domain.Invalid("status", "สถานะไม่ถูกต้อง")
	}
	return u.repo.SetStatus(ctx, id, s)
}

func (u *Projects) Reorder(ctx context.Context, section domain.Section, ids []string) error {
	if !section.Valid() {
		return domain.Invalid("section", "ไม่พบส่วนนี้")
	}
	return u.repo.Reorder(ctx, section, ids)
}

func (u *Projects) Delete(ctx context.Context, id string) error { return u.repo.Delete(ctx, id) }

func (u *Projects) check(ctx context.Context, p *domain.Project) error {
	p.Normalize()
	if err := p.Validate(); err != nil {
		return err
	}
	if p.CoverImageID != "" {
		ok, err := u.images.Exists(ctx, p.CoverImageID)
		if err != nil {
			return err
		}
		if !ok {
			return domain.Invalid("coverImageId", "ไม่พบรูปหน้าปก กรุณาอัปโหลดใหม่")
		}
	}
	return nil
}

// slugFor builds a readable address from the Latin part of a title. A short
// piece of the id keeps it unique, also for titles that are all Thai.
func slugFor(title, id string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
			if b.Len() >= 50 {
				break
			}
		} else {
			dash = true
		}
	}
	base := b.String()
	if base == "" {
		base = "project"
	}
	return base + "-" + strings.ReplaceAll(id, "-", "")[:6]
}
