// Package handler adalah entrypoint fungsi serverless Vercel.
// vercel.json mengarahkan semua alamat ke fungsi ini, lalu Gin yang memilih rutenya.
package handler

import (
	"context"
	"log"
	"net/http"
	"sync"

	"FinalProjectBE/app"
)

var (
	mu      sync.Mutex
	current *app.App
)

// instance menyiapkan aplikasi sekali per instance fungsi. Jika gagal (misalnya
// database belum bisa dihubungi), permintaan berikutnya akan mencoba lagi.
func instance(ctx context.Context) (*app.App, error) {
	mu.Lock()
	defer mu.Unlock()
	if current != nil {
		return current, nil
	}
	a, err := app.New(ctx)
	if err != nil {
		return nil, err
	}
	current = a
	return current, nil
}

func Handler(w http.ResponseWriter, r *http.Request) {
	a, err := instance(r.Context())
	if err != nil {
		log.Printf("gagal menyiapkan aplikasi: %v", err)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("Server sedang tidak bisa dihubungi. Coba muat ulang beberapa saat lagi."))
		return
	}
	a.Router.ServeHTTP(w, r)
}
