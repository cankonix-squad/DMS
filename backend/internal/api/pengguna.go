package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"dms/backend/internal/auth"
	"dms/backend/internal/store"
)

// ---------- Auth ----------

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Username, Password string }
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "format permintaan tidak valid")
		return
	}
	ip := s.clientIP(r)
	userKey := strings.ToLower(strings.TrimSpace(in.Username))
	if sisa := max(s.loginIP.Blocked(ip), s.loginUser.Blocked(userKey)); sisa > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(sisa.Seconds())+1))
		s.Store.Audit(r.Context(), 0, "login_diblokir", "pengguna", in.Username, "", ip)
		writeErr(w, 429, fmt.Sprintf("terlalu banyak percobaan login gagal, coba lagi dalam %d menit", int(sisa.Minutes())+1))
		return
	}
	p, err := s.Store.PenggunaByUsername(r.Context(), in.Username)
	if err != nil || !auth.CheckPassword(p.PasswordHash, in.Password) {
		s.loginIP.Fail(ip)
		s.loginUser.Fail(userKey)
		s.Store.Audit(r.Context(), 0, "login_gagal", "pengguna", in.Username, "", ip)
		writeErr(w, 401, "username atau password salah")
		return
	}
	s.loginUser.Reset(userKey)
	tok, err := s.Auth.Issue(p.ID, p.Nama, p.Peran, p.TokenVersi)
	if err != nil {
		internalErr(w, err)
		return
	}
	s.Store.Audit(r.Context(), p.ID, "login", "pengguna", p.Username, "", ip)
	writeJSON(w, 200, map[string]any{"token": tok, "id": p.ID, "username": p.Username, "nama": p.Nama, "peran": p.Peran, "jabatan": p.Jabatan})
}

// logout mencabut semua token milik pengguna (semua perangkat ikut keluar).
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	if err := s.Store.CabutSesi(r.Context(), c.UserID); err != nil {
		internalErr(w, err)
		return
	}
	s.Store.Audit(r.Context(), c.UserID, "logout", "pengguna", "", "", s.clientIP(r))
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) cekSesi(ctx context.Context, uid, versi int) (string, error) {
	peran, tv, err := s.Store.SesiPengguna(ctx, uid)
	if err != nil {
		return "", err
	}
	if tv != versi {
		return "", errors.New("token sudah dicabut")
	}
	return peran, nil
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	writeJSON(w, 200, map[string]any{"id": c.UserID, "nama": c.Nama, "peran": c.Peran})
}

// ---------- Kelola pengguna (admin) ----------

func (s *Server) listPengguna(w http.ResponseWriter, r *http.Request) {
	out, err := s.Store.ListPengguna(r.Context())
	if err != nil {
		internalErr(w, err)
		return
	}
	writeJSON(w, 200, out)
}

func (s *Server) createPengguna(w http.ResponseWriter, r *http.Request) {
	var in struct{ Username, Nama, Password, Peran, Jabatan string }
	if decode(r, &in) != nil || strings.TrimSpace(in.Username) == "" || strings.TrimSpace(in.Nama) == "" {
		writeErr(w, 400, "username dan nama wajib diisi")
		return
	}
	if len(in.Password) < 8 {
		writeErr(w, 400, "password minimal 8 karakter")
		return
	}
	if !validPeran(in.Peran) {
		writeErr(w, 400, "peran tidak valid")
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		internalErr(w, err)
		return
	}
	if err := s.Store.CreatePengguna(r.Context(), strings.TrimSpace(in.Username), strings.TrimSpace(in.Nama), hash, in.Peran, strings.TrimSpace(in.Jabatan)); err != nil {
		storeErr(w, err, "username sudah dipakai")
		return
	}
	s.Store.Audit(r.Context(), claims(r).UserID, "tambah_pengguna", "pengguna", in.Username, in.Peran, s.clientIP(r))
	writeJSON(w, 201, map[string]bool{"ok": true})
}

func (s *Server) updatePengguna(w http.ResponseWriter, r *http.Request) {
	id, ok := pathInt(r, "id")
	var in struct {
		Nama, Peran, Jabatan string
		Aktif                bool
	}
	if !ok || decode(r, &in) != nil || strings.TrimSpace(in.Nama) == "" || !validPeran(in.Peran) {
		writeErr(w, 400, "data tidak valid")
		return
	}
	if in.Peran != Admin || !in.Aktif {
		n, err := s.Store.CountAdminAktif(r.Context(), int(id))
		if err != nil {
			internalErr(w, err)
			return
		}
		if n == 0 {
			writeErr(w, 409, "harus ada minimal satu admin aktif")
			return
		}
	}
	if err := s.Store.UpdatePengguna(r.Context(), int(id), strings.TrimSpace(in.Nama), strings.TrimSpace(in.Jabatan), in.Peran, in.Aktif); err != nil {
		storeErr(w, err, "")
		return
	}
	s.Store.Audit(r.Context(), claims(r).UserID, "ubah_pengguna", "pengguna", strconv.FormatInt(id, 10),
		fmt.Sprintf("peran=%s aktif=%t", in.Peran, in.Aktif), s.clientIP(r))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	id, ok := pathInt(r, "id")
	var in struct{ Password string }
	if !ok || decode(r, &in) != nil || len(in.Password) < 8 {
		writeErr(w, 400, "password minimal 8 karakter")
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		internalErr(w, err)
		return
	}
	if err := s.Store.SetPassword(r.Context(), int(id), hash); err != nil {
		storeErr(w, err, "")
		return
	}
	s.Store.Audit(r.Context(), claims(r).UserID, "reset_password", "pengguna", strconv.FormatInt(id, 10), "", s.clientIP(r))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---------- Audit ----------

func (s *Server) listAudit(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.FilterAudit{Aksi: q.Get("aksi"), ObjekID: q.Get("objek_id"), Limit: 50}
	if t, err := time.ParseInLocation("2006-01-02", q.Get("dari"), time.Local); err == nil {
		f.Dari = &t
	}
	if t, err := time.ParseInLocation("2006-01-02", q.Get("sampai"), time.Local); err == nil {
		t = t.AddDate(0, 0, 1)
		f.Sampai = &t
	}
	if n, err := strconv.Atoi(q.Get("limit")); err == nil && n > 0 && n <= 500 {
		f.Limit = n
	}
	if n, err := strconv.Atoi(q.Get("offset")); err == nil && n >= 0 {
		f.Offset = n
	}
	out, total, err := s.Store.ListAudit(r.Context(), f)
	if err != nil {
		internalErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"data": out, "total": total})
}

func (s *Server) listAksiAudit(w http.ResponseWriter, r *http.Request) {
	out, err := s.Store.ListAksiAudit(r.Context())
	if err != nil {
		internalErr(w, err)
		return
	}
	writeJSON(w, 200, out)
}
