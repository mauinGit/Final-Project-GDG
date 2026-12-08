package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"FinalProjectBE/app"
)

// @title           Kasir Kedai Mang Robin API
// @version         1.0
// @description     REST API sistem kasir dan antrean dapur Kedai Mang Robin Indralaya.
// @description     Autentikasi memakai cookie sesi; permintaan yang mengubah data wajib menyertakan header X-CSRF-Token.

// @BasePath  /api

// main menjalankan server HTTP. Vercel juga menjalankan file ini sebagai server
// dan mengisi PORT; api/index.go tetap ada sebagai entrypoint fungsi.
func main() {
	a, err := app.New(context.Background())
	if err != nil {
		log.Fatalf("%v", err)
	}
	defer a.Pool.Close()

	srv := &http.Server{
		Addr:              ":" + a.Config.AppPort,
		Handler:           a.Router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		a.Log.Info("server berjalan", "alamat", "http://localhost:"+a.Config.AppPort, "env", a.Config.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("gagal menjalankan server: %v", err)
		}
	}()

	<-ctx.Done()
	a.Log.Info("sinyal shutdown diterima, menutup server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		a.Log.Error("shutdown paksa", "error", err)
	}
	a.Log.Info("server berhenti dengan rapi")
}
