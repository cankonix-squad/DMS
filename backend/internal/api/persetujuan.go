package api

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"dms/backend/internal/auth"
	"dms/backend/internal/pengesahan"
	"dms/backend/internal/store"
)

// ---------- Alur (template) ----------

func (s *Server) listAlur(w http.ResponseWriter, r *http.Request) {
	out, err := s.Store.ListAlur(r.Context(), r.URL.Query().Get("semua") != "1" || claims(r).Peran != Admin)
	if err != nil {
		internalErr(w, err)
		return
	}
	writeJSON(w, 200, out)
}

func (s *Server) simpanAlur(w http.ResponseWriter, r *http.Request) {
	var in store.Alur
	if decode(r, &in) != nil {
		writeErr(w, 400, "format permintaan tidak valid")
		return
	}
	if id, ok := pathInt(r, "id"); ok {
		in.ID = int(id)
	} else if r.PathValue("id") != "" {
		writeErr(w, 400, "id tidak valid")
		return
	}
	in.Nama = strings.TrimSpace(in.Nama)
	if in.Nama == "" || len(in.Nama) > 120 {
		writeErr(w, 400, "nama alur wajib diisi")
		return
	}
	if len(in.Tahap) == 0 || len(in.Tahap) > 10 {
		writeErr(w, 400, "alur harus memiliki 1–10 tahap")
		return
	}
	seen := map[int]bool{}
	for i := range in.Tahap {
		t := &in.Tahap[i]
		t.Nama = strings.TrimSpace(t.Nama)
		if t.Nama == "" {
			writeErr(w, 400, fmt.Sprintf("nama tahap %d wajib diisi", i+1))
			return
		}
		if !s.Store.PenyetujuValid(r.Context(), t.PenyetujuID) {
			writeErr(w, 400, fmt.Sprintf("penyetuju tahap %d harus pengguna aktif berperan reviewer/admin", i+1))
			return
		}
		if seen[t.PenyetujuID] {
			writeErr(w, 400, "satu pengguna tidak boleh menjadi penyetuju di dua tahap")
			return
		}
		seen[t.PenyetujuID] = true
	}
	id, err := s.Store.SimpanAlur(r.Context(), in)
	if err != nil {
		storeErr(w, err, "nama alur sudah dipakai")
		return
	}
	s.Store.Audit(r.Context(), claims(r).UserID, "simpan_alur", "alur", strconv.Itoa(id), in.Nama, s.clientIP(r))
	writeJSON(w, 200, map[string]int{"id": id})
}

// ---------- Pengajuan ----------

// ajukan: pemilik (atau admin/reviewer) mengajukan versi terkini melalui alur yang dipilih.
// Tanpa alur_id, pengajuan memakai satu tahap "Review" yang bisa diputuskan reviewer/admin mana pun.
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
	var in struct {
		Catatan string `json:"catatan"`
		AlurID  int    `json:"alur_id"`
	}
	_ = decode(r, &in)

	alurNama := "Review"
	tahap := []store.TahapBaru{{Nama: "Review"}}
	if in.AlurID > 0 {
		list, err := s.Store.ListAlur(r.Context(), true)
		if err != nil {
			internalErr(w, err)
			return
		}
		var alur *store.Alur
		for i := range list {
			if list[i].ID == in.AlurID {
				alur = &list[i]
			}
		}
		if alur == nil || len(alur.Tahap) == 0 {
			writeErr(w, 400, "alur persetujuan tidak ditemukan")
			return
		}
		alurNama, tahap = alur.Nama, nil
		for _, t := range alur.Tahap {
			if t.PenyetujuID == c.UserID {
				writeErr(w, 400, "Anda tercantum sebagai penyetuju di alur ini; pilih alur lain")
				return
			}
			id := t.PenyetujuID
			tahap = append(tahap, store.TahapBaru{Nama: t.Nama, PenyetujuID: &id})
		}
	}
	id, err := s.Store.Ajukan(r.Context(), d.ID, c.UserID, strings.TrimSpace(in.Catatan), alurNama, tahap)
	if err != nil {
		storeErr(w, err, "dokumen sudah dalam proses review")
		return
	}
	s.Store.Audit(r.Context(), c.UserID, "ajukan_review", "dokumen", strconv.FormatInt(d.ID, 10),
		fmt.Sprintf("v%d via %s", d.VersiTerkini, alurNama), s.clientIP(r))
	if m, err := s.Store.PengajuanMenunggu(r.Context(), id); err == nil {
		s.kabariPenyetuju(r.Context(), m, c.Nama)
	}
	writeJSON(w, 201, map[string]any{"id": id})
}

// kabariPenyetuju mengirim notifikasi ke penyetuju tahap yang sedang berjalan.
func (s *Server) kabariPenyetuju(ctx context.Context, m *store.Menunggu, dari string) {
	var uids []int
	if m.PenyetujuID != nil {
		uids = []int{*m.PenyetujuID}
	} else {
		all, _ := s.Store.PenyetujuUmum(ctx)
		for _, u := range all {
			if u != m.PengajuID {
				uids = append(uids, u)
			}
		}
	}
	tahap := ""
	if m.JumlahTahap > 1 {
		tahap = fmt.Sprintf(" (tahap %d/%d: %s)", m.TahapKini, m.JumlahTahap, m.NamaTahap)
	}
	s.kirim(ctx, uids, "Menunggu persetujuan Anda",
		fmt.Sprintf("%s v%d dari %s%s", m.Judul, m.Versi, dari, tahap), fmt.Sprintf("/dokumen/%d", m.DokumenID))
}

func (s *Server) kirim(ctx context.Context, uids []int, judul, pesan, tautan string) {
	if err := s.Store.Kirim(ctx, uids, judul, pesan, tautan); err != nil {
		log.Printf("notifikasi: %v", err)
	}
}

// bolehPutus: penyetuju tahap kini, atau (tahap umum) reviewer/admin; admin selalu boleh.
// Pengaju tidak boleh memutuskan pengajuannya sendiri kecuali admin.
func bolehPutus(c *auth.Claims, m *store.Menunggu) bool {
	if c.Peran == Admin {
		return true
	}
	if m.PengajuID == c.UserID {
		return false
	}
	if m.PenyetujuID == nil {
		return c.Peran == Reviewer
	}
	return *m.PenyetujuID == c.UserID
}

// listPersetujuan: reviewer/admin melihat semua; editor hanya pengajuannya sendiri.
// ?perlu=1 → hanya yang menunggu keputusan pengguna ini.
func (s *Server) listPersetujuan(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	c := claims(r)
	f := store.FilterPersetujuan{Status: q.Get("status")}
	switch {
	case q.Get("perlu") == "1":
		f.PerluTindakan = c.UserID
		f.BisaSemua = c.Peran == Admin || c.Peran == Reviewer
	case c.Peran == Editor || q.Get("saya") == "1":
		f.PengajuID = c.UserID
	}
	out, err := s.Store.ListPersetujuan(r.Context(), f)
	if err != nil {
		internalErr(w, err)
		return
	}
	writeJSON(w, 200, out)
}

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
	m, err := s.Store.PengajuanMenunggu(r.Context(), id)
	if err != nil {
		storeErr(w, err, "")
		return
	}
	if !bolehPutus(c, m) {
		writeErr(w, 403, "tahap ini bukan giliran Anda untuk memutuskan")
		return
	}
	h, err := s.Store.Putuskan(r.Context(), id, m.TahapKini, c.UserID, in.Keputusan, in.Catatan, pengesahan.KodeBaru())
	if err != nil {
		storeErr(w, err, "pengajuan sudah diputuskan pihak lain; muat ulang halaman")
		return
	}
	ctx := r.Context()
	dok := strconv.FormatInt(m.DokumenID, 10)
	tautan := "/dokumen/" + dok
	switch {
	case !h.Selesai:
		s.Store.Audit(ctx, c.UserID, "tahap_disetujui", "dokumen", dok, fmt.Sprintf("tahap %d: %s", m.TahapKini, m.NamaTahap), s.clientIP(r))
		s.kirim(ctx, []int{m.PengajuID}, "Tahap persetujuan selesai",
			fmt.Sprintf("%s: tahap \"%s\" disetujui %s, lanjut ke \"%s\"", m.Judul, m.NamaTahap, c.Nama, h.TahapBerikut.NamaTahap), tautan)
		s.kabariPenyetuju(ctx, h.TahapBerikut, c.Nama)
	case in.Keputusan == "disetujui":
		s.Store.Audit(ctx, c.UserID, "review_disetujui", "dokumen", dok, in.Catatan, s.clientIP(r))
		s.kirim(ctx, []int{m.PengajuID}, "Dokumen disetujui", fmt.Sprintf("%s v%d disetujui oleh %s", m.Judul, m.Versi, c.Nama), tautan)
		s.sahkan(ctx, m.DokumenID, m.Versi, h.KodeVerifikasi, c.UserID)
	default:
		s.Store.Audit(ctx, c.UserID, "review_ditolak", "dokumen", dok, in.Catatan, s.clientIP(r))
		s.kirim(ctx, []int{m.PengajuID}, "Dokumen ditolak", fmt.Sprintf("%s ditolak %s: %s", m.Judul, c.Nama, in.Catatan), tautan)
	}
	writeJSON(w, 200, map[string]any{"ok": true, "selesai": h.Selesai, "kode_verifikasi": h.KodeVerifikasi})
}

// batalkan: pengaju atau admin menarik pengajuan; dokumen kembali menjadi draf.
func (s *Server) batalkan(w http.ResponseWriter, r *http.Request) {
	id, ok := pathInt(r, "id")
	if !ok {
		writeErr(w, 400, "id tidak valid")
		return
	}
	c := claims(r)
	m, err := s.Store.PengajuanMenunggu(r.Context(), id)
	if err != nil {
		storeErr(w, err, "")
		return
	}
	if m.PengajuID != c.UserID && c.Peran != Admin {
		writeErr(w, 403, "hanya pengaju atau admin yang dapat membatalkan")
		return
	}
	if err := s.Store.Batalkan(r.Context(), id, c.UserID); err != nil {
		storeErr(w, err, "")
		return
	}
	s.Store.Audit(r.Context(), c.UserID, "batal_review", "dokumen", strconv.FormatInt(m.DokumenID, 10), "", s.clientIP(r))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---------- Notifikasi ----------

func (s *Server) listNotifikasi(w http.ResponseWriter, r *http.Request) {
	out, belum, err := s.Store.ListNotifikasi(r.Context(), claims(r).UserID)
	if err != nil {
		internalErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"data": out, "belum_dibaca": belum})
}

func (s *Server) bacaNotifikasi(w http.ResponseWriter, r *http.Request) {
	var id int64
	if r.PathValue("id") != "semua" {
		n, ok := pathInt(r, "id")
		if !ok {
			writeErr(w, 400, "id tidak valid")
			return
		}
		id = n
	}
	if err := s.Store.TandaiDibaca(r.Context(), claims(r).UserID, id); err != nil {
		internalErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------- Verifikasi publik ----------

// verifikasi (tanpa login) menampilkan keaslian dokumen berdasarkan kode di QR.
func (s *Server) verifikasi(w http.ResponseWriter, r *http.Request) {
	kode := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(r.PathValue("kode")), "-", ""))
	ip := s.clientIP(r)
	if sisa := s.verifIP.Blocked(ip); sisa > 0 {
		writeErr(w, 429, "terlalu banyak percobaan, coba lagi nanti")
		return
	}
	if len(kode) != 16 {
		s.verifIP.Fail(ip)
		writeErr(w, 404, "kode verifikasi tidak terdaftar")
		return
	}
	v, err := s.Store.CariVerifikasi(r.Context(), kode)
	if errors.Is(err, store.ErrNotFound) {
		s.verifIP.Fail(ip)
		s.Store.Audit(r.Context(), 0, "verifikasi_gagal", "verifikasi", kode, "", ip)
		writeErr(w, 404, "kode verifikasi tidak terdaftar")
		return
	}
	if err != nil {
		internalErr(w, err)
		return
	}
	s.Store.Audit(r.Context(), 0, "verifikasi", "verifikasi", kode, v.Judul, ip)
	writeJSON(w, 200, v)
}
