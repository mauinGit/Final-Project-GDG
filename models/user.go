package models

import "time"

const (
	RoleKasir = "kasir"
	RoleKoki  = "koki"
)

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	Name         string    `json:"name"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

// HomePath adalah halaman utama untuk setiap peran (FR-02).
func HomePath(role string) string {
	if role == RoleKoki {
		return "/dapur"
	}
	return "/kasir"
}
