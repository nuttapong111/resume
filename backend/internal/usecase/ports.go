// Package usecase holds what the application does. It depends on the domain
// and on the interfaces below; the adapters implement them.
package usecase

import (
	"context"
	"time"

	"github.com/nuttapong111/resume/backend/internal/domain"
)

type ProjectRepository interface {
	List(ctx context.Context, onlyPublished bool) ([]domain.Project, error)
	ByID(ctx context.Context, id string) (domain.Project, error)
	PublishedBySlug(ctx context.Context, slug string) (domain.Project, error)
	// Create stores p at the end of its section.
	Create(ctx context.Context, p domain.Project) (domain.Project, error)
	// Update stores p, moving it to the end when its section changed.
	Update(ctx context.Context, p domain.Project) (domain.Project, error)
	SetStatus(ctx context.Context, id string, s domain.Status) error
	Reorder(ctx context.Context, section domain.Section, ids []string) error
	Delete(ctx context.Context, id string) error
}

type ImageRepository interface {
	Save(ctx context.Context, img domain.Image) error
	ByID(ctx context.Context, id string) (domain.Image, error)
	Exists(ctx context.Context, id string) (bool, error)
	// DeleteUnused removes images no project uses that are older than age.
	DeleteUnused(ctx context.Context, age time.Duration) error
}

type AccountRepository interface {
	Admin(ctx context.Context) (domain.Admin, error)
	// ReplaceAdmin sets the only account and signs every session out.
	ReplaceAdmin(ctx context.Context, a domain.Admin) error
	SaveSession(ctx context.Context, s domain.Session) error
	SessionValid(ctx context.Context, tokenHash string, now time.Time) (bool, error)
	DeleteSession(ctx context.Context, tokenHash string) error
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Matches(hash, password string) bool
}

type TokenSource interface {
	// NewToken returns a random secret and the hash that is safe to store.
	NewToken() (token, hash string)
	HashToken(token string) string
	NewID() string
}
