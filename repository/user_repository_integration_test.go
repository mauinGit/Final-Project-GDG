//go:build integration

package repository

import (
	"context"
	"testing"
)

func TestUserRepository_CreateDanFindByUsername(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewUserRepository(pool)
	ctx := context.Background()

	created, err := repo.Create(ctx, "kasir", "Mang Robin", "hash-rahasia", "kasir")
	if err != nil {
		t.Fatalf("gagal menyimpan user: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("id harusnya terisi")
	}

	// Username tidak peduli huruf besar-kecil.
	found, err := repo.FindByUsername(ctx, "KASIR")
	if err != nil {
		t.Fatalf("gagal mengambil user: %v", err)
	}
	if found.Role != "kasir" || found.Name != "Mang Robin" {
		t.Errorf("data salah: %+v", found)
	}
	if found.PasswordHash != "hash-rahasia" {
		t.Error("password hash tidak cocok")
	}
}

func TestUserRepository_FindByID(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewUserRepository(pool)
	ctx := context.Background()

	created, _ := repo.Create(ctx, "koki", "Koki", "hash", "koki")

	found, err := repo.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("gagal mengambil user: %v", err)
	}
	if found.Username != "koki" {
		t.Errorf("username salah: dapat %s", found.Username)
	}
}

func TestUserRepository_TidakDitemukan(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewUserRepository(pool)
	ctx := context.Background()

	if _, err := repo.FindByUsername(ctx, "hantu"); err != ErrUserNotFound {
		t.Errorf("FindByUsername harusnya ErrUserNotFound, dapat: %v", err)
	}
	if _, err := repo.FindByID(ctx, 9999); err != ErrUserNotFound {
		t.Errorf("FindByID harusnya ErrUserNotFound, dapat: %v", err)
	}
	if err := repo.UpdatePassword(ctx, 9999, "x"); err != ErrUserNotFound {
		t.Errorf("UpdatePassword harusnya ErrUserNotFound, dapat: %v", err)
	}
}

func TestUserRepository_UsernameUnikTanpaPeduliHuruf(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewUserRepository(pool)
	ctx := context.Background()

	if _, err := repo.Create(ctx, "kasir", "Kasir", "hash", "kasir"); err != nil {
		t.Fatalf("insert pertama harusnya berhasil: %v", err)
	}
	_, err := repo.Create(ctx, "Kasir", "Kasir 2", "hash-lain", "koki")
	if !isUniqueViolationErr(err) {
		t.Errorf("username kembar harusnya ditolak (23505), dapat: %v", err)
	}
}

// Constraint chk_users_role hanya mengizinkan 'kasir' dan 'koki'.
func TestUserRepository_RoleDibatasiConstraint(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewUserRepository(pool)

	if _, err := repo.Create(context.Background(), "admin", "Admin", "hash", "admin"); err == nil {
		t.Fatal("role di luar kasir/koki harusnya ditolak database")
	}
}

func TestUserRepository_ListByRoleDanUpdatePassword(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewUserRepository(pool)
	ctx := context.Background()

	repo.Create(ctx, "kasir", "Kasir", "hash", "kasir")
	koki, _ := repo.Create(ctx, "koki", "Koki", "hash-lama", "koki")

	list, err := repo.ListByRole(ctx, "koki")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != koki.ID {
		t.Fatalf("harusnya hanya akun koki, dapat %+v", list)
	}

	if err := repo.UpdatePassword(ctx, koki.ID, "hash-baru"); err != nil {
		t.Fatal(err)
	}
	after, _ := repo.FindByID(ctx, koki.ID)
	if after.PasswordHash != "hash-baru" {
		t.Error("hash harus berubah")
	}
}
