package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"FinalProjectBE/models"
	"FinalProjectBE/repository"
	"FinalProjectBE/utils"
)

var (
	ErrInvalidCredentials = errors.New("Username atau kata sandi salah")
	ErrInvalidRefresh     = errors.New("sesi tidak valid, silakan masuk lagi")
	ErrRefreshExpired     = errors.New("sesi sudah berakhir, silakan masuk lagi")
	ErrRefreshReused      = errors.New("sesi dicabut karena terdeteksi penggunaan token berulang")
	ErrWrongPassword      = errors.New("Kata sandi lama salah")
	ErrPasswordTooShort   = errors.New("Kata sandi baru minimal 6 karakter")
	ErrPasswordTooLong    = errors.New("Kata sandi baru maksimal 72 karakter")
	ErrResetNotAllowed    = errors.New("Hanya kata sandi akun Koki yang bisa diatur ulang di sini")
)

const (
	minPasswordLength = 6
	maxPasswordLength = 72 // batas bcrypt

	// refreshGrace: token yang baru saja ditukar oleh permintaan lain (misalnya
	// dua tab memperbarui sesi bersamaan) tidak dianggap pencurian.
	refreshGrace = 30 * time.Second
)

type UserStore interface {
	FindByUsername(ctx context.Context, username string) (*models.User, error)
	FindByID(ctx context.Context, id int64) (*models.User, error)
	ListByRole(ctx context.Context, role string) ([]models.User, error)
	UpdatePassword(ctx context.Context, id int64, passwordHash string) error
}

type RefreshTokenStore interface {
	Create(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time, remember bool) error
	FindByHash(ctx context.Context, tokenHash string) (*repository.RefreshToken, error)
	MarkUsed(ctx context.Context, id int64) (bool, error)
	Revoke(ctx context.Context, id int64) error
	RevokeAllForUser(ctx context.Context, userID int64) error
	DeleteExpired(ctx context.Context) (int64, error)
}

type AuthService struct {
	users     UserStore
	refresh   RefreshTokenStore
	jwtSecret string
}

func NewAuthService(users UserStore, refresh RefreshTokenStore, jwtSecret string) *AuthService {
	return &AuthService{users: users, refresh: refresh, jwtSecret: jwtSecret}
}

type LoginResult struct {
	Token            string
	RefreshToken     string
	Role             string
	ExpiresIn        int // detik, umur access token
	Remember         bool
	RefreshExpiresAt time.Time
}

// Login memeriksa username dan kata sandi. remember=true membuat sesi bertahan
// lama di perangkat itu (dipakai tablet dapur, FR-05).
func (s *AuthService) Login(ctx context.Context, username, password string, remember bool) (*LoginResult, error) {
	user, err := s.users.FindByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if !utils.CheckPassword(password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	// Kesempatan membersihkan token kedaluwarsa; di serverless tidak ada proses latar.
	_, _ = s.refresh.DeleteExpired(ctx)

	return s.issueTokens(ctx, user, remember)
}

func (s *AuthService) issueTokens(ctx context.Context, user *models.User, remember bool) (*LoginResult, error) {
	accessToken, err := utils.GenerateToken(user.ID, user.Role, s.jwtSecret)
	if err != nil {
		return nil, err
	}
	refreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().Add(utils.RefreshTTL(remember))
	if err := s.refresh.Create(ctx, user.ID, utils.HashToken(refreshToken), expiresAt, remember); err != nil {
		return nil, err
	}

	return &LoginResult{
		Token:            accessToken,
		RefreshToken:     refreshToken,
		Role:             user.Role,
		ExpiresIn:        int(utils.AccessTokenTTL.Seconds()),
		Remember:         remember,
		RefreshExpiresAt: expiresAt,
	}, nil
}

// Refresh menukar refresh token dengan pasangan token baru. Token yang
// dipakai ulang setelah masa tenggang dianggap bocor: seluruh sesi dicabut.
func (s *AuthService) Refresh(ctx context.Context, token string) (*LoginResult, error) {
	if token == "" {
		return nil, ErrInvalidRefresh
	}
	stored, err := s.refresh.FindByHash(ctx, utils.HashToken(token))
	if err != nil {
		if errors.Is(err, repository.ErrRefreshTokenNotFound) {
			return nil, ErrInvalidRefresh
		}
		return nil, err
	}

	if stored.RevokedAt == nil && stored.UsedAt != nil && time.Since(*stored.UsedAt) < refreshGrace {
		return nil, ErrInvalidRefresh
	}
	if stored.UsedAt != nil || stored.RevokedAt != nil {
		if err := s.refresh.RevokeAllForUser(ctx, stored.UserID); err != nil {
			return nil, err
		}
		return nil, ErrRefreshReused
	}
	if time.Now().After(stored.ExpiresAt) {
		return nil, ErrRefreshExpired
	}

	user, err := s.users.FindByID(ctx, stored.UserID)
	if err != nil {
		return nil, ErrInvalidRefresh
	}

	marked, err := s.refresh.MarkUsed(ctx, stored.ID)
	if err != nil {
		return nil, err
	}
	if !marked {
		// Kalah balapan dengan permintaan lain yang menukar token yang sama.
		return nil, ErrInvalidRefresh
	}

	return s.issueTokens(ctx, user, stored.Remember)
}

// Logout mencabut satu refresh token.
func (s *AuthService) Logout(ctx context.Context, token string) error {
	stored, err := s.refresh.FindByHash(ctx, utils.HashToken(token))
	if err != nil {
		if errors.Is(err, repository.ErrRefreshTokenNotFound) {
			return ErrInvalidRefresh
		}
		return err
	}
	return s.refresh.Revoke(ctx, stored.ID)
}

func (s *AuthService) Me(ctx context.Context, userID int64) (*models.User, error) {
	return s.users.FindByID(ctx, userID)
}

// ChangePassword mengganti kata sandi sendiri (FR-06). Semua sesi pengguna itu
// dicabut, sehingga perangkat lain yang memakai kata sandi lama ikut keluar.
func (s *AuthService) ChangePassword(ctx context.Context, userID int64, current, next string) error {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if !utils.CheckPassword(current, user.PasswordHash) {
		return ErrWrongPassword
	}
	return s.setPassword(ctx, user.ID, next)
}

// ResetPassword dipakai Kasir untuk mengatur ulang kata sandi akun Koki (FR-06).
func (s *AuthService) ResetPassword(ctx context.Context, targetID int64, next string) error {
	user, err := s.users.FindByID(ctx, targetID)
	if err != nil {
		return err
	}
	if user.Role != models.RoleKoki {
		return ErrResetNotAllowed
	}
	return s.setPassword(ctx, user.ID, next)
}

// ListKoki mengembalikan akun Koki untuk halaman Akun milik Kasir.
func (s *AuthService) ListKoki(ctx context.Context) ([]models.User, error) {
	return s.users.ListByRole(ctx, models.RoleKoki)
}

func (s *AuthService) setPassword(ctx context.Context, userID int64, next string) error {
	if err := validatePassword(next); err != nil {
		return err
	}
	hash, err := utils.HashPassword(next)
	if err != nil {
		return err
	}
	if err := s.users.UpdatePassword(ctx, userID, hash); err != nil {
		return err
	}
	return s.refresh.RevokeAllForUser(ctx, userID)
}

func validatePassword(p string) error {
	if utf8.RuneCountInString(p) < minPasswordLength {
		return ErrPasswordTooShort
	}
	if len(p) > maxPasswordLength {
		return ErrPasswordTooLong
	}
	return nil
}
