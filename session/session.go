// Package session mengatur cookie sesi login.
//
// Access token dan refresh token disimpan di cookie HttpOnly, sehingga tidak
// bisa dibaca JavaScript. Cookie CSRF sengaja bisa dibaca JavaScript: nilainya
// harus dikirim ulang lewat header X-CSRF-Token (pola double-submit).
package session

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"time"

	"FinalProjectBE/utils"
)

const (
	AccessCookie  = "of_access"
	RefreshCookie = "of_refresh"
	CSRFCookie    = "of_csrf"
	CSRFHeader    = "X-CSRF-Token"
)

// Result adalah data yang dibutuhkan untuk menulis cookie setelah login atau refresh.
type Result struct {
	AccessToken      string
	RefreshToken     string
	Remember         bool
	RefreshExpiresAt time.Time
}

// Set menulis ketiga cookie sesi.
func Set(w http.ResponseWriter, r Result, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     AccessCookie,
		Value:    r.AccessToken,
		Path:     "/",
		MaxAge:   int(utils.AccessTokenTTL.Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})

	// Sesi biasa memakai cookie sesi browser (hilang saat browser ditutup).
	// Sesi "tetap masuk" bertahan sampai refresh token kedaluwarsa.
	maxAge := 0
	if r.Remember {
		maxAge = int(time.Until(r.RefreshExpiresAt).Seconds())
	}
	http.SetCookie(w, &http.Cookie{
		Name:     RefreshCookie,
		Value:    r.RefreshToken,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     CSRFCookie,
		Value:    newCSRFToken(),
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: false,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// Clear menghapus semua cookie sesi.
func Clear(w http.ResponseWriter, secure bool) {
	for _, name := range []string{AccessCookie, RefreshCookie, CSRFCookie} {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: name != CSRFCookie,
			Secure:   secure,
			SameSite: http.SameSiteLaxMode,
		})
	}
}

// Read mengambil nilai cookie, atau string kosong bila tidak ada.
func Read(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return c.Value
}

func newCSRFToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
