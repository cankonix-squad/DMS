// Package api berisi HTTP handler REST untuk DMS.
package api

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"

	"dms/backend/internal/auth"
	"dms/backend/internal/store"
)

type Server struct {
	Store      *store.Store
	Auth       *auth.Manager
	StorageDir string
	MaxUpload  int64 // byte
	CORSOrigin string
	PublicURL  string // alamat aplikasi untuk tautan QR verifikasi
	// TrustedProxies: alamat reverse proxy yang boleh mengisi X-Forwarded-For.
	TrustedProxies []*net.IPNet

	loginIP   *loginLimiter
	loginUser *loginLimiter
	verifIP   *loginLimiter // pembatas tebakan kode verifikasi
	ekstrak   chan struct{}
}

// Peran pengguna:
//   - admin    : semua akses, kelola pengguna, audit, hapus
//   - reviewer : seperti editor + memutuskan persetujuan
//   - editor   : unggah, kelola dokumen miliknya, ajukan review
//   - viewer   : hanya melihat & mengunduh dokumen yang sudah disetujui
const (
	Admin    = "admin"
	Reviewer = "reviewer"
	Editor   = "editor"
	Viewer   = "viewer"
)

var semuaPeran = []string{Admin, Reviewer, Editor, Viewer}

func validPeran(p string) bool {
	for _, x := range semuaPeran {
		if x == p {
			return true
		}
	}
	return false
}

func (s *Server) Routes() http.Handler {
	s.loginIP = newLoginLimiter(20, 15*time.Minute)
	s.loginUser = newLoginLimiter(5, 15*time.Minute)
	s.verifIP = newLoginLimiter(30, 15*time.Minute)
	s.ekstrak = make(chan struct{}, 1)
	if s.Auth.Check == nil {
		s.Auth.Check = s.cekSesi
	}

	mux := http.NewServeMux()
	semua := s.Auth.Require(semuaPeran...)
	penulis := s.Auth.Require(Admin, Reviewer, Editor)
	reviewer := s.Auth.Require(Admin, Reviewer)
	admin := s.Auth.Require(Admin)
	h := func(f http.HandlerFunc) http.Handler { return f }

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/auth/login", s.login)
	mux.HandleFunc("GET /api/verifikasi/{kode}", s.verifikasi) // publik, untuk QR
	mux.Handle("POST /api/auth/logout", semua(h(s.logout)))
	mux.Handle("GET /api/me", semua(h(s.me)))

	mux.Handle("GET /api/ringkasan", semua(h(s.ringkasan)))
	mux.Handle("GET /api/statistik", semua(h(s.statistik)))
	mux.Handle("GET /api/notifikasi", semua(h(s.listNotifikasi)))
	mux.Handle("POST /api/notifikasi/{id}/baca", semua(h(s.bacaNotifikasi)))
	mux.Handle("GET /api/alur", penulis(h(s.listAlur)))
	mux.Handle("POST /api/alur", admin(h(s.simpanAlur)))
	mux.Handle("PUT /api/alur/{id}", admin(h(s.simpanAlur)))
	mux.Handle("GET /api/kategori", semua(h(s.listKategori)))
	mux.Handle("GET /api/tag", semua(h(s.listTag)))

	mux.Handle("GET /api/folder", semua(h(s.listFolder)))
	mux.Handle("POST /api/folder", penulis(h(s.createFolder)))
	mux.Handle("PUT /api/folder/{id}", admin(h(s.updateFolder)))
	mux.Handle("DELETE /api/folder/{id}", admin(h(s.deleteFolder)))

	mux.Handle("GET /api/dokumen", semua(h(s.listDokumen)))
	mux.Handle("POST /api/dokumen", penulis(h(s.createDokumen)))
	mux.Handle("GET /api/dokumen/{id}", semua(h(s.getDokumen)))
	mux.Handle("PUT /api/dokumen/{id}", penulis(h(s.updateDokumen)))
	mux.Handle("DELETE /api/dokumen/{id}", penulis(h(s.deleteDokumen)))
	mux.Handle("POST /api/dokumen/{id}/versi", penulis(h(s.addVersi)))
	mux.Handle("GET /api/dokumen/{id}/versi/{v}/file", semua(h(s.fileVersi)))
	mux.Handle("POST /api/dokumen/{id}/ajukan", penulis(h(s.ajukan)))

	mux.Handle("GET /api/persetujuan", penulis(h(s.listPersetujuan)))
	mux.Handle("POST /api/persetujuan/{id}/putuskan", reviewer(h(s.putuskan)))
	mux.Handle("POST /api/persetujuan/{id}/batal", penulis(h(s.batalkan)))

	mux.Handle("GET /api/pengguna", admin(h(s.listPengguna)))
	mux.Handle("POST /api/pengguna", admin(h(s.createPengguna)))
	mux.Handle("PUT /api/pengguna/{id}", admin(h(s.updatePengguna)))
	mux.Handle("POST /api/pengguna/{id}/password", admin(h(s.resetPassword)))
	mux.Handle("GET /api/audit", admin(h(s.listAudit)))
	mux.Handle("GET /api/audit/aksi", admin(h(s.listAksiAudit)))

	return s.cors(securityHeaders(mux))
}

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.CORSOrigin != "" {
			w.Header().Set("Access-Control-Allow-Origin", s.CORSOrigin)
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Expose-Headers", "Content-Disposition")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func internalErr(w http.ResponseWriter, err error) {
	log.Printf("internal error: %v", err)
	writeErr(w, 500, "terjadi kesalahan pada server")
}

// storeErr memetakan error store ke respons HTTP yang sesuai.
func storeErr(w http.ResponseWriter, err error, conflictMsg string) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeErr(w, 404, "data tidak ditemukan")
	case errors.Is(err, store.ErrConflict):
		writeErr(w, 409, conflictMsg)
	case errors.Is(err, store.ErrStatus):
		writeErr(w, 409, "status dokumen tidak mengizinkan aksi ini")
	default:
		internalErr(w, err)
	}
}

func claims(r *http.Request) *auth.Claims {
	c, _ := auth.FromContext(r.Context())
	if c == nil {
		return &auth.Claims{}
	}
	return c
}

func pathInt(r *http.Request, name string) (int64, bool) {
	n, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	return n, err == nil && n > 0
}

func decode(r *http.Request, v any) error {
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(v)
}
