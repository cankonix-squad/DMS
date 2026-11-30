package api

import (
	"net/http"
	"strconv"
	"strings"

	"dms/backend/internal/store"
)

func validNamaFolder(n string) (string, bool) {
	n = strings.TrimSpace(n)
	return n, n != "" && len(n) <= 120 && !strings.ContainsAny(n, "/\\")
}

// listFolder mengembalikan subfolder dari parent_id (kosong = akar) beserta jejak (breadcrumb).
func (s *Server) listFolder(w http.ResponseWriter, r *http.Request) {
	var parent *int
	jejak := []store.Jejak{}
	if n, err := strconv.Atoi(r.URL.Query().Get("parent_id")); err == nil && n > 0 {
		parent = &n
		j, err := s.Store.Breadcrumb(r.Context(), n)
		if err != nil {
			storeErr(w, err, "")
			return
		}
		jejak = j
	}
	out, err := s.Store.ListFolder(r.Context(), parent)
	if err != nil {
		internalErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"folder": out, "jejak": jejak})
}

func (s *Server) createFolder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Nama     string `json:"nama"`
		ParentID *int   `json:"parent_id"`
	}
	if decode(r, &in) != nil {
		writeErr(w, 400, "format permintaan tidak valid")
		return
	}
	nama, ok := validNamaFolder(in.Nama)
	if !ok {
		writeErr(w, 400, "nama folder wajib diisi, maks. 120 karakter, tanpa / atau \\")
		return
	}
	if in.ParentID != nil && !s.Store.FolderExists(r.Context(), *in.ParentID) {
		writeErr(w, 400, "folder induk tidak ditemukan")
		return
	}
	c := claims(r)
	id, err := s.Store.CreateFolder(r.Context(), in.ParentID, nama, c.UserID)
	if err != nil {
		storeErr(w, err, "nama folder sudah ada di lokasi ini")
		return
	}
	s.Store.Audit(r.Context(), c.UserID, "buat_folder", "folder", strconv.Itoa(id), nama, s.clientIP(r))
	writeJSON(w, 201, map[string]int{"id": id})
}

// updateFolder mengganti nama dan/atau memindah folder (admin).
func (s *Server) updateFolder(w http.ResponseWriter, r *http.Request) {
	id64, ok := pathInt(r, "id")
	var in struct {
		Nama     string `json:"nama"`
		ParentID *int   `json:"parent_id"`
		Pindah   bool   `json:"pindah"` // true = parent_id ikut diubah
	}
	if !ok || decode(r, &in) != nil {
		writeErr(w, 400, "format permintaan tidak valid")
		return
	}
	id := int(id64)
	nama, ok := validNamaFolder(in.Nama)
	if !ok {
		writeErr(w, 400, "nama folder tidak valid")
		return
	}
	if err := s.Store.RenameFolder(r.Context(), id, nama); err != nil {
		storeErr(w, err, "nama folder sudah ada di lokasi ini")
		return
	}
	if in.Pindah {
		if in.ParentID != nil {
			if !s.Store.FolderExists(r.Context(), *in.ParentID) {
				writeErr(w, 400, "folder tujuan tidak ditemukan")
				return
			}
			if sub, err := s.Store.IsDescendant(r.Context(), id, *in.ParentID); err != nil || sub {
				writeErr(w, 400, "folder tidak bisa dipindah ke dalam dirinya sendiri")
				return
			}
		}
		if err := s.Store.MoveFolder(r.Context(), id, in.ParentID); err != nil {
			storeErr(w, err, "nama folder sudah ada di lokasi tujuan")
			return
		}
	}
	s.Store.Audit(r.Context(), claims(r).UserID, "ubah_folder", "folder", strconv.Itoa(id), nama, s.clientIP(r))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) deleteFolder(w http.ResponseWriter, r *http.Request) {
	id, ok := pathInt(r, "id")
	if !ok {
		writeErr(w, 400, "id tidak valid")
		return
	}
	if err := s.Store.DeleteFolder(r.Context(), int(id)); err != nil {
		storeErr(w, err, "folder tidak kosong; pindahkan atau hapus isinya dulu")
		return
	}
	s.Store.Audit(r.Context(), claims(r).UserID, "hapus_folder", "folder", strconv.FormatInt(id, 10), "", s.clientIP(r))
	w.WriteHeader(http.StatusNoContent)
}
