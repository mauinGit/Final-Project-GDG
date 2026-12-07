package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"FinalProjectBE/models"
	"FinalProjectBE/repository"
	"FinalProjectBE/utils"
)

type mockUserRepo struct {
	user *models.User
	err  error

	updatedID   int64
	updatedHash string
}

func (m *mockUserRepo) FindByUsername(ctx context.Context, username string) (*models.User, error) {
	return m.user, m.err
}

func (m *mockUserRepo) FindByID(ctx context.Context, id int64) (*models.User, error) {
	return m.user, m.err
}

func (m *mockUserRepo) ListByRole(ctx context.Context, role string) ([]models.User, error) {
	if m.user == nil {
		return []models.User{}, m.err
	}
	return []models.User{*m.user}, m.err
}

func (m *mockUserRepo) UpdatePassword(ctx context.Context, id int64, hash string) error {
	m.updatedID = id
	m.updatedHash = hash
	return nil
}

type mockRefreshRepo struct {
	stored    *repository.RefreshToken
	findErr   error
	createErr error

	markedUsedID  int64
	markLost      bool // simulasi: permintaan lain lebih dulu menukar token
	revokedID     int64
	revokedAllFor int64

	createdRemember bool
	createdExpires  time.Time
}

func (m *mockRefreshRepo) Create(ctx context.Context, userID int64, hash string, exp time.Time, remember bool) error {
	m.createdRemember = remember
	m.createdExpires = exp
	return m.createErr
}

func (m *mockRefreshRepo) DeleteExpired(ctx context.Context) (int64, error) {
	return 0, nil
}

func (m *mockRefreshRepo) FindByHash(ctx context.Context, hash string) (*repository.RefreshToken, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	return m.stored, nil
}

func (m *mockRefreshRepo) MarkUsed(ctx context.Context, id int64) (bool, error) {
	m.markedUsedID = id
	return !m.markLost, nil
}

func (m *mockRefreshRepo) Revoke(ctx context.Context, id int64) error {
	m.revokedID = id
	return nil
}

func (m *mockRefreshRepo) RevokeAllForUser(ctx context.Context, userID int64) error {
	m.revokedAllFor = userID
	return nil
}

// buatUserAsli membantu menyiapkan user dengan password yang sudah di-hash.
func buatUserAsli(t *testing.T, password string) *models.User {
	hash, err := utils.HashPassword(password)
	if err != nil {
		t.Fatalf("gagal hash password untuk setup test: %v", err)
	}
	return &models.User{
		ID:           1,
		Username:     "kasir",
		Name:         "Kasir",
		PasswordHash: hash,
		Role:         "kasir",
	}
}

// Login

func TestLogin_Berhasil(t *testing.T) {
	user := buatUserAsli(t, "password123")
	svc := NewAuthService(&mockUserRepo{user: user}, &mockRefreshRepo{}, "rahasia-test")

	result, err := svc.Login(context.Background(), "kasir", "password123", false)

	if err != nil {
		t.Fatalf("harusnya berhasil, tapi dapat error: %v", err)
	}
	if result.Token == "" {
		t.Error("token tidak boleh kosong")
	}
	if result.RefreshToken == "" {
		t.Error("refresh token tidak boleh kosong")
	}
	if result.Role != "kasir" {
		t.Errorf("role salah: mau 'kasir', dapat '%s'", result.Role)
	}
}

func TestLogin_PasswordSalah(t *testing.T) {
	user := buatUserAsli(t, "password123")
	svc := NewAuthService(&mockUserRepo{user: user}, &mockRefreshRepo{}, "rahasia-test")

	_, err := svc.Login(context.Background(), "kasir", "password-salah", false)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("harusnya ErrInvalidCredentials, dapat: %v", err)
	}
}

func TestLogin_UserTidakDitemukan(t *testing.T) {
	repo := &mockUserRepo{err: repository.ErrUserNotFound}
	svc := NewAuthService(repo, &mockRefreshRepo{}, "rahasia-test")

	_, err := svc.Login(context.Background(), "tidakada", "password123", false)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("harusnya ErrInvalidCredentials, dapat: %v", err)
	}
}

func TestLogin_ErrorDatabase(t *testing.T) {
	repo := &mockUserRepo{err: errors.New("koneksi database putus")}
	svc := NewAuthService(repo, &mockRefreshRepo{}, "rahasia-test")

	_, err := svc.Login(context.Background(), "kasir", "password123", false)

	if err == nil {
		t.Error("harusnya error database diteruskan, bukan nil")
	}
	if errors.Is(err, ErrInvalidCredentials) {
		t.Error("error database jangan disamarkan jadi ErrInvalidCredentials")
	}
}

// Refresh

func TestRefresh_Berhasil(t *testing.T) {
	user := buatUserAsli(t, "password123")
	refreshRepo := &mockRefreshRepo{
		stored: &repository.RefreshToken{
			ID:        7,
			UserID:    1,
			ExpiresAt: time.Now().Add(time.Hour),
		},
	}
	svc := NewAuthService(&mockUserRepo{user: user}, refreshRepo, "rahasia-test")

	result, err := svc.Refresh(context.Background(), "token-apa-saja")
	if err != nil {
		t.Fatalf("harusnya berhasil, dapat: %v", err)
	}
	if result.Token == "" || result.RefreshToken == "" {
		t.Error("harusnya menerbitkan pasangan token baru")
	}
	if refreshRepo.markedUsedID != 7 {
		t.Errorf("token lama harus ditandai terpakai, dapat id %d", refreshRepo.markedUsedID)
	}
}

func TestRefresh_TokenTidakDikenal(t *testing.T) {
	refreshRepo := &mockRefreshRepo{findErr: repository.ErrRefreshTokenNotFound}
	svc := NewAuthService(&mockUserRepo{}, refreshRepo, "rahasia-test")

	_, err := svc.Refresh(context.Background(), "token-palsu")
	if !errors.Is(err, ErrInvalidRefresh) {
		t.Errorf("harusnya ErrInvalidRefresh, dapat: %v", err)
	}
}

func TestRefresh_TokenSudahDipakai_CabutSemuaSesi(t *testing.T) {
	used := time.Now().Add(-time.Minute)
	refreshRepo := &mockRefreshRepo{
		stored: &repository.RefreshToken{
			ID:        7,
			UserID:    42,
			ExpiresAt: time.Now().Add(time.Hour),
			UsedAt:    &used,
		},
	}
	svc := NewAuthService(&mockUserRepo{}, refreshRepo, "rahasia-test")

	_, err := svc.Refresh(context.Background(), "token-bocor")
	if !errors.Is(err, ErrRefreshReused) {
		t.Errorf("harusnya ErrRefreshReused, dapat: %v", err)
	}
	if refreshRepo.revokedAllFor != 42 {
		t.Errorf("seluruh sesi user harus dicabut, dapat userID %d", refreshRepo.revokedAllFor)
	}
}

func TestRefresh_TokenSudahDicabut_CabutSemuaSesi(t *testing.T) {
	revoked := time.Now().Add(-time.Minute)
	refreshRepo := &mockRefreshRepo{
		stored: &repository.RefreshToken{
			ID:        8,
			UserID:    42,
			ExpiresAt: time.Now().Add(time.Hour),
			RevokedAt: &revoked,
		},
	}
	svc := NewAuthService(&mockUserRepo{}, refreshRepo, "rahasia-test")

	_, err := svc.Refresh(context.Background(), "token-dicabut")
	if !errors.Is(err, ErrRefreshReused) {
		t.Errorf("harusnya ErrRefreshReused, dapat: %v", err)
	}
	if refreshRepo.revokedAllFor != 42 {
		t.Errorf("seluruh sesi user harus dicabut, dapat userID %d", refreshRepo.revokedAllFor)
	}
}

func TestRefresh_TokenKedaluwarsa(t *testing.T) {
	refreshRepo := &mockRefreshRepo{
		stored: &repository.RefreshToken{
			ID:        9,
			UserID:    1,
			ExpiresAt: time.Now().Add(-time.Hour),
		},
	}
	svc := NewAuthService(&mockUserRepo{}, refreshRepo, "rahasia-test")

	_, err := svc.Refresh(context.Background(), "token-lama")
	if !errors.Is(err, ErrRefreshExpired) {
		t.Errorf("harusnya ErrRefreshExpired, dapat: %v", err)
	}
}

// Logout

func TestLogout_MencabutToken(t *testing.T) {
	refreshRepo := &mockRefreshRepo{
		stored: &repository.RefreshToken{ID: 11, UserID: 1},
	}
	svc := NewAuthService(&mockUserRepo{}, refreshRepo, "rahasia-test")

	if err := svc.Logout(context.Background(), "token"); err != nil {
		t.Fatalf("harusnya berhasil, dapat: %v", err)
	}
	if refreshRepo.revokedID != 11 {
		t.Errorf("token harus dicabut, dapat id %d", refreshRepo.revokedID)
	}
}

func TestLogout_TokenTidakDikenal(t *testing.T) {
	refreshRepo := &mockRefreshRepo{findErr: repository.ErrRefreshTokenNotFound}
	svc := NewAuthService(&mockUserRepo{}, refreshRepo, "rahasia-test")

	err := svc.Logout(context.Background(), "token-palsu")
	if !errors.Is(err, ErrInvalidRefresh) {
		t.Errorf("harusnya ErrInvalidRefresh, dapat: %v", err)
	}
}

// Sesi panjang (FR-05)

func TestLogin_RememberMemberiSesiPanjang(t *testing.T) {
	user := buatUserAsli(t, "password123")
	refreshRepo := &mockRefreshRepo{}
	svc := NewAuthService(&mockUserRepo{user: user}, refreshRepo, "rahasia-test")

	res, err := svc.Login(context.Background(), "kasir", "password123", true)
	if err != nil {
		t.Fatalf("harusnya berhasil, dapat: %v", err)
	}
	if !res.Remember || !refreshRepo.createdRemember {
		t.Error("sesi harus ditandai remember")
	}
	if time.Until(refreshRepo.createdExpires) < 29*24*time.Hour {
		t.Errorf("sesi remember harus ~30 hari, dapat %v", time.Until(refreshRepo.createdExpires))
	}
}

func TestLogin_TanpaRememberSesiPendek(t *testing.T) {
	user := buatUserAsli(t, "password123")
	refreshRepo := &mockRefreshRepo{}
	svc := NewAuthService(&mockUserRepo{user: user}, refreshRepo, "rahasia-test")

	if _, err := svc.Login(context.Background(), "kasir", "password123", false); err != nil {
		t.Fatalf("harusnya berhasil, dapat: %v", err)
	}
	if time.Until(refreshRepo.createdExpires) > 24*time.Hour {
		t.Errorf("sesi biasa harus kurang dari sehari, dapat %v", time.Until(refreshRepo.createdExpires))
	}
}

func TestRefresh_MewarisiRemember(t *testing.T) {
	user := buatUserAsli(t, "password123")
	refreshRepo := &mockRefreshRepo{
		stored: &repository.RefreshToken{ID: 7, UserID: 1, ExpiresAt: time.Now().Add(time.Hour), Remember: true},
	}
	svc := NewAuthService(&mockUserRepo{user: user}, refreshRepo, "rahasia-test")

	res, err := svc.Refresh(context.Background(), "token")
	if err != nil {
		t.Fatalf("harusnya berhasil, dapat: %v", err)
	}
	if !res.Remember || !refreshRepo.createdRemember {
		t.Error("token baru harus tetap bersifat remember")
	}
}

func TestRefresh_BaruSajaDipakaiTidakMencabutSemuaSesi(t *testing.T) {
	used := time.Now().Add(-5 * time.Second)
	refreshRepo := &mockRefreshRepo{
		stored: &repository.RefreshToken{ID: 7, UserID: 42, ExpiresAt: time.Now().Add(time.Hour), UsedAt: &used},
	}
	svc := NewAuthService(&mockUserRepo{}, refreshRepo, "rahasia-test")

	_, err := svc.Refresh(context.Background(), "token")
	if !errors.Is(err, ErrInvalidRefresh) {
		t.Errorf("dalam masa tenggang harusnya ErrInvalidRefresh, dapat: %v", err)
	}
	if refreshRepo.revokedAllFor != 0 {
		t.Error("dua tab yang memperbarui bersamaan tidak boleh mencabut semua sesi")
	}
}

func TestRefresh_KalahBalapanTidakMenerbitkanToken(t *testing.T) {
	user := buatUserAsli(t, "password123")
	refreshRepo := &mockRefreshRepo{
		stored:   &repository.RefreshToken{ID: 7, UserID: 1, ExpiresAt: time.Now().Add(time.Hour)},
		markLost: true,
	}
	svc := NewAuthService(&mockUserRepo{user: user}, refreshRepo, "rahasia-test")

	_, err := svc.Refresh(context.Background(), "token")
	if !errors.Is(err, ErrInvalidRefresh) {
		t.Errorf("harusnya ErrInvalidRefresh, dapat: %v", err)
	}
}

// Ganti & atur ulang kata sandi (FR-06)

func TestChangePassword_Berhasil(t *testing.T) {
	user := buatUserAsli(t, "lama123")
	users := &mockUserRepo{user: user}
	refreshRepo := &mockRefreshRepo{}
	svc := NewAuthService(users, refreshRepo, "rahasia-test")

	if err := svc.ChangePassword(context.Background(), 1, "lama123", "baru456"); err != nil {
		t.Fatalf("harusnya berhasil, dapat: %v", err)
	}
	if !utils.CheckPassword("baru456", users.updatedHash) {
		t.Error("hash baru harus cocok dengan kata sandi baru")
	}
	if refreshRepo.revokedAllFor != 1 {
		t.Error("semua sesi harus dicabut setelah ganti kata sandi")
	}
}

func TestChangePassword_SandiLamaSalah(t *testing.T) {
	users := &mockUserRepo{user: buatUserAsli(t, "lama123")}
	svc := NewAuthService(users, &mockRefreshRepo{}, "rahasia-test")

	err := svc.ChangePassword(context.Background(), 1, "keliru", "baru456")
	if !errors.Is(err, ErrWrongPassword) {
		t.Errorf("harusnya ErrWrongPassword, dapat: %v", err)
	}
	if users.updatedHash != "" {
		t.Error("kata sandi tidak boleh berubah")
	}
}

func TestChangePassword_TerlaluPendek(t *testing.T) {
	svc := NewAuthService(&mockUserRepo{user: buatUserAsli(t, "lama123")}, &mockRefreshRepo{}, "rahasia-test")

	err := svc.ChangePassword(context.Background(), 1, "lama123", "123")
	if !errors.Is(err, ErrPasswordTooShort) {
		t.Errorf("harusnya ErrPasswordTooShort, dapat: %v", err)
	}
}

func TestResetPassword_AkunKoki(t *testing.T) {
	koki := &models.User{ID: 5, Username: "koki", Role: models.RoleKoki}
	users := &mockUserRepo{user: koki}
	refreshRepo := &mockRefreshRepo{}
	svc := NewAuthService(users, refreshRepo, "rahasia-test")

	if err := svc.ResetPassword(context.Background(), 5, "dapur123"); err != nil {
		t.Fatalf("harusnya berhasil, dapat: %v", err)
	}
	if users.updatedID != 5 || refreshRepo.revokedAllFor != 5 {
		t.Error("kata sandi koki harus diganti dan sesinya dicabut")
	}
}

func TestResetPassword_BukanKokiDitolak(t *testing.T) {
	kasir := &models.User{ID: 1, Username: "kasir", Role: models.RoleKasir}
	users := &mockUserRepo{user: kasir}
	svc := NewAuthService(users, &mockRefreshRepo{}, "rahasia-test")

	err := svc.ResetPassword(context.Background(), 1, "apasaja1")
	if !errors.Is(err, ErrResetNotAllowed) {
		t.Errorf("harusnya ErrResetNotAllowed, dapat: %v", err)
	}
	if users.updatedHash != "" {
		t.Error("kata sandi kasir tidak boleh diatur ulang lewat jalur ini")
	}
}
