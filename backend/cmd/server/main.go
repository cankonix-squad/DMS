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

	"dms/backend/internal/api"
	"dms/backend/internal/auth"
	"dms/backend/internal/config"
	"dms/backend/internal/db"
	"dms/backend/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("konfigurasi: %v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		log.Fatalf("migrasi: %v", err)
	}

	st := &store.Store{DB: pool}
	if err := seedAdmin(ctx, st, cfg); err != nil {
		log.Fatalf("admin awal: %v", err)
	}
	if err := os.MkdirAll(cfg.StorageDir, 0o750); err != nil {
		log.Fatal(err)
	}

	proxies, err := api.ParseTrustedProxies(cfg.TrustedProxies)
	if err != nil {
		log.Fatal(err)
	}
	srv := &api.Server{Store: st, Auth: auth.NewManager(cfg.JWTSecret), StorageDir: cfg.StorageDir,
		MaxUpload: cfg.MaxUploadMB << 20, CORSOrigin: cfg.CORSOrigin, PublicURL: cfg.PublicURL, TrustedProxies: proxies}
	httpSrv := &http.Server{Addr: cfg.Addr, Handler: srv.Routes(), ReadHeaderTimeout: 10 * time.Second}
	go srv.PekerjaEkstraksi(ctx)
	go srv.SahkanTertunda(ctx)

	go func() {
		log.Printf("server berjalan di %s", cfg.Addr)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}

// seedAdmin membuat akun admin pertama bila tabel pengguna masih kosong.
func seedAdmin(ctx context.Context, st *store.Store, cfg *config.Config) error {
	n, err := st.CountPengguna(ctx)
	if err != nil || n > 0 {
		return err
	}
	if cfg.AdminPassword == "" {
		return errors.New("belum ada pengguna; isi ADMIN_PASSWORD untuk membuat akun admin awal")
	}
	hash, err := auth.HashPassword(cfg.AdminPassword)
	if err != nil {
		return err
	}
	log.Printf("membuat akun admin awal: %s", cfg.AdminUsername)
	return st.CreatePengguna(ctx, cfg.AdminUsername, "Administrator", hash, "admin")
}
