package service

import (
	"context"
	"errors"
	"net/http"
	"slices"
)

// Foto menu sudah diperkecil di browser (± 480 px), jadi 1 MB sudah sangat longgar.
const MaxMenuImageBytes = 1 << 20

var (
	ErrImageEmpty    = errors.New("Pilih foto terlebih dahulu")
	ErrImageTooLarge = errors.New("Ukuran foto maksimal 1 MB")
	ErrImageType     = errors.New("Foto harus berformat JPG, PNG, atau WebP")
)

var allowedImageTypes = []string{"image/jpeg", "image/png", "image/webp"}

type MenuImageStore interface {
	SetMenuImage(ctx context.Context, menuID int64, contentType string, data []byte) error
	DeleteMenuImage(ctx context.Context, menuID int64) error
	GetMenuImage(ctx context.Context, menuID int64) (string, []byte, error)
}

type MenuImageService struct {
	repo MenuImageStore
}

func NewMenuImageService(repo MenuImageStore) *MenuImageService {
	return &MenuImageService{repo: repo}
}

// Set menyimpan foto setelah memastikan isinya benar-benar gambar
// (jenis file dibaca dari isinya, bukan dari nama atau header kiriman).
func (s *MenuImageService) Set(ctx context.Context, menuID int64, data []byte) error {
	if len(data) == 0 {
		return ErrImageEmpty
	}
	if len(data) > MaxMenuImageBytes {
		return ErrImageTooLarge
	}
	ct := http.DetectContentType(data)
	if !slices.Contains(allowedImageTypes, ct) {
		return ErrImageType
	}
	return s.repo.SetMenuImage(ctx, menuID, ct, data)
}

func (s *MenuImageService) Delete(ctx context.Context, menuID int64) error {
	return s.repo.DeleteMenuImage(ctx, menuID)
}

func (s *MenuImageService) Get(ctx context.Context, menuID int64) (string, []byte, error) {
	return s.repo.GetMenuImage(ctx, menuID)
}
