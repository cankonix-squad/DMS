package api

import (
	"net/http"
	"strconv"
	"strings"

	"dms/backend/internal/store"
)

// ajukan: pemilik (atau admin/reviewer) mengajukan versi terkini untuk direview.
func (s *Server) ajukan(w http.ResponseWriter, r *http.Request) {
	d, ok := s.ambilDokumen(w, r)
	if !ok {
		return
	}
	c := claims(r)
	if !bolehUbah(c, d) {
		writeErr(w, 403, "Anda tidak berhak mengajukan dokumen ini")
		return
	}
	var in struct{ Catatan string }
	_ = decode(r, &in)
	id, err := s.Store.Ajukan(r.Context(), d.ID, c.UserID, strings.TrimSpace(in.Catatan))
	if err != nil {
		storeErr(w, err, "dokumen sudah dalam proses review")
		return
	}
	s.Store.Audit(r.Context(), c.UserID, "ajukan_review", "dokumen", strconv.FormatInt(d.ID, 10),
		"v"+strconv.Itoa(d.VersiTerkini), s.clientIP(r))
	writeJSON(w, 201, map[string]any{"id": id})
}

// listPersetujuan: reviewer/admin melihat semua; editor hanya pengajuannya sendiri.
func (s *Server) listPersetujuan(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	c := claims(r)
	f := store.FilterPersetujuan{Status: q.Get("status")}
	if c.Peran == Editor || q.Get("saya") == "1" {
		f.PengajuID = c.UserID
	}
	out, err := s.Store.ListPersetujuan(r.Context(), f)
	if err != nil {
		internalErr(w, err)
		return
	}
	writeJSON(w, 200, out)
}

// putuskan: reviewer/admin menyetujui atau menolak. Reviewer tidak boleh memutuskan
// pengajuannya sendiri (pemisahan tugas); admin boleh sebagai pengecualian.
func (s *Server) putuskan(w http.ResponseWriter, r *http.Request) {
	id, ok := pathInt(r, "id")
	var in struct{ Keputusan, Catatan string }
	if !ok || decode(r, &in) != nil || (in.Keputusan != "disetujui" && in.Keputusan != "ditolak") {
		writeErr(w, 400, "keputusan harus disetujui atau ditolak")
		return
	}
	in.Catatan = strings.TrimSpace(in.Catatan)
	if in.Keputusan == "ditolak" && in.Catatan == "" {
		writeErr(w, 400, "alasan penolakan wajib diisi")
		return
	}
	c := claims(r)
	dokID, pengaju, err := s.Store.PengajuanMenunggu(r.Context(), id)
	if err != nil {
		storeErr(w, err, "")
		return
	}
	if pengaju == c.UserID && c.Peran != Admin {
		writeErr(w, 403, "Anda tidak dapat memutuskan pengajuan Anda sendiri")
		return
	}
	if err := s.Store.Putuskan(r.Context(), id, c.UserID, in.Keputusan, in.Catatan); err != nil {
		storeErr(w, err, "")
		return
	}
	s.Store.Audit(r.Context(), c.UserID, "review_"+in.Keputusan, "dokumen", strconv.FormatInt(dokID, 10), in.Catatan, s.clientIP(r))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// batalkan: pengaju atau admin menarik pengajuan; dokumen kembali menjadi draf.
func (s *Server) batalkan(w http.ResponseWriter, r *http.Request) {
	id, ok := pathInt(r, "id")
	if !ok {
		writeErr(w, 400, "id tidak valid")
		return
	}
	c := claims(r)
	dokID, pengaju, err := s.Store.PengajuanMenunggu(r.Context(), id)
	if err != nil {
		storeErr(w, err, "")
		return
	}
	if pengaju != c.UserID && c.Peran != Admin {
		writeErr(w, 403, "hanya pengaju atau admin yang dapat membatalkan")
		return
	}
	if err := s.Store.Putuskan(r.Context(), id, c.UserID, "dibatalkan", ""); err != nil {
		storeErr(w, err, "")
		return
	}
	s.Store.Audit(r.Context(), c.UserID, "batal_review", "dokumen", strconv.FormatInt(dokID, 10), "", s.clientIP(r))
	writeJSON(w, 200, map[string]bool{"ok": true})
}
