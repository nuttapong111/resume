package usecase

import (
	"context"
	"time"

	"github.com/nuttapong111/resume/backend/internal/domain"
)

const MaxImageBytes = 5 << 20

// ImageInspector tells what an uploaded file really is, from its bytes.
type ImageInspector interface {
	// ContentType returns the media type, or false if it is not an accepted image.
	ContentType(data []byte) (string, bool)
}

type Images struct {
	repo    ImageRepository
	inspect ImageInspector
	ids     TokenSource
}

func NewImages(r ImageRepository, i ImageInspector, t TokenSource) *Images {
	return &Images{repo: r, inspect: i, ids: t}
}

func (u *Images) Upload(ctx context.Context, data []byte) (string, error) {
	if len(data) > MaxImageBytes {
		return "", domain.Invalid("image", "รูปต้องมีขนาดไม่เกิน 5 MB")
	}
	ct, ok := u.inspect.ContentType(data)
	if !ok {
		return "", domain.Invalid("image", "ใช้ได้เฉพาะไฟล์ JPG, PNG หรือ WebP")
	}
	// Uploads that were never saved with a project are cleared a day later.
	if err := u.repo.DeleteUnused(ctx, 24*time.Hour); err != nil {
		return "", err
	}
	img := domain.Image{ID: u.ids.NewID(), ContentType: ct, Data: data}
	return img.ID, u.repo.Save(ctx, img)
}

func (u *Images) Get(ctx context.Context, id string) (domain.Image, error) {
	return u.repo.ByID(ctx, id)
}
