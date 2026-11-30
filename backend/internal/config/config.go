package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Addr        string
	DatabaseURL string
	JWTSecret   []byte
	StorageDir  string // folder penyimpanan file dokumen
	MaxUploadMB int64
	CORSOrigin  string
	PublicURL   string // alamat aplikasi yang dibuka pengguna (dipakai di QR verifikasi)
	// TrustedProxies: IP/CIDR reverse proxy yang boleh mengisi X-Forwarded-For (pisahkan dengan koma).
	TrustedProxies string

	AdminUsername string // akun admin awal, dibuat jika belum ada pengguna
	AdminPassword string
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func Load() (*Config, error) {
	c := &Config{
		Addr:           env("ADDR", ":8080"),
		DatabaseURL:    env("DATABASE_URL", "postgres://dms:dms@localhost:5432/dms?sslmode=disable"),
		JWTSecret:      []byte(os.Getenv("JWT_SECRET")),
		StorageDir:     env("STORAGE_DIR", "./data/files"),
		CORSOrigin:     env("CORS_ORIGIN", "http://localhost:5173"),
		PublicURL:      env("PUBLIC_URL", "http://localhost:5173"),
		TrustedProxies: env("TRUSTED_PROXIES", "127.0.0.1,::1"),
		AdminUsername:  env("ADMIN_USERNAME", "admin"),
		AdminPassword:  os.Getenv("ADMIN_PASSWORD"),
	}
	var err error
	if c.MaxUploadMB, err = strconv.ParseInt(env("MAX_UPLOAD_MB", "50"), 10, 64); err != nil || c.MaxUploadMB <= 0 {
		return nil, fmt.Errorf("MAX_UPLOAD_MB harus angka positif")
	}
	if len(c.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET wajib diisi, minimal 32 karakter")
	}
	return c, nil
}
