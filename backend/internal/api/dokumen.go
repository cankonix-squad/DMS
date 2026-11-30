package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"os"
	"strconv"
	"strings"

	"dms/backend/internal/auth"
	"dms/backend/internal/store"
)

// ---------- Aturan akses ----------

// bolehUbah: admin & reviewer boleh mengubah semua dokumen; editor hanya miliknya.
func bolehUbah(c *auth.Claims, d *store.Dokumen) bool {
	switch c.Peran {
	case Admin, Reviewer:
		return true
	case Editor:
		return d.DibuatOleh != nil && *d.DibuatOleh == c.UserID
	}
	return false
}

// bolehLihat: viewer hanya melihat dokumen yang sudah disetujui.
func bolehLihat(c *auth.Claims, d *store.Dokumen) bool {
	return c.Peran != Viewer || d.Status == "disetujui"
}

func (s *Server) ambilDokumen(w http.ResponseWriter, r *http.Request) (*store.Dokumen, bool) {
	id, ok := pathInt(r, "id")
	if !ok {
		writeErr(w, 400, "id tidak valid")
		return nil, false
	}
	d, err := s.Store.GetDokumen(r.Context(), id)
	if err == nil && !bolehLihat(claims(r), d) {
		err = store.ErrNotFound
	}
	if err != nil {
		storeErr(w, err, "")
		return nil, false
	}
	return d, true
}

// ---------- Metadata ----------

type metaIn struct {
	FolderID  *int     `json:"folder_id"`
	Judul     string   `json:"judul"`
	Deskripsi string   `json:"deskripsi"`
	Kategori  string   `json:"kategori"`
	Tags      []string `json:"tags"`
	Catatan   string   `json:"catatan"`
}

func (s *Server) validasiMeta(r *http.Request, in *metaIn) (store.DokumenBaru, error) {
	in.Judul = strings.TrimSpace(in.Judul)
	if in.Judul == "" || len(in.Judul) > 300 {
		return store.DokumenBaru{}, errors.New("judul wajib diisi (maks. 300 karakter)")
	}
	if in.FolderID != nil && (*in.FolderID <= 0 || !s.Store.FolderExists(r.Context(), *in.FolderID)) {
		return store.DokumenBaru{}, errors.New("folder tidak ditemukan")
	}
	tags := []string{}
	seen := map[string]bool{}
	for _, t := range in.Tags {
		t = strings.ToLower(strings.TrimSpace(t))
		if t != "" && len(t) <= 50 && !seen[t] {
			seen[t] = true
			tags = append(tags, t)
		}
	}
	if len(tags) > 20 {
		return store.DokumenBaru{}, errors.New("maksimal 20 tag")
	}
	return store.DokumenBaru{FolderID: in.FolderID, Judul: in.Judul, Deskripsi: strings.TrimSpace(in.Deskripsi),
		Kategori: strings.TrimSpace(in.Kategori), Tags: tags}, nil
}

// ---------- Handler dokumen ----------

func (s *Server) listDokumen(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.FilterDokumen{Q: strings.TrimSpace(q.Get("q")), Status: q.Get("status"), Kategori: q.Get("kategori"),
		Tag: q.Get("tag"), HanyaPublik: claims(r).Peran == Viewer, Limit: 200}
	f.Global = q.Get("global") == "1" || f.Q != "" || f.Kategori != "" || f.Tag != "" || f.Status != ""
	if n, err := strconv.Atoi(q.Get("folder_id")); err == nil && n > 0 {
		f.FolderID = &n
	}
	out, err := s.Store.ListDokumen(r.Context(), f)
	if err != nil {
		internalErr(w, err)
		return
	}
	writeJSON(w, 200, out)
}

func (s *Server) getDokumen(w http.ResponseWriter, r *http.Request) {
	d, ok := s.ambilDokumen(w, r)
	if !ok {
		return
	}
	c := claims(r)
	versi, err := s.Store.ListVersi(r.Context(), d.ID)
	if err != nil {
		internalErr(w, err)
		return
	}
	if c.Peran == Viewer { // viewer hanya melihat versi yang disetujui (versi terkini)
		versi = versi[:1]
	}
	var riwayat []store.Persetujuan
	bisaPutus := false
	if c.Peran != Viewer {
		if riwayat, err = s.Store.ListPersetujuan(r.Context(), store.FilterPersetujuan{DokumenID: d.ID}); err == nil {
			err = s.Store.IsiTahap(r.Context(), riwayat)
		}
		if err != nil {
			internalErr(w, err)
			return
		}
		for _, p := range riwayat {
			if p.Status == "menunggu" {
				if m, err := s.Store.PengajuanMenunggu(r.Context(), p.ID); err == nil {
					bisaPutus = bolehPutus(c, m)
				}
			}
		}
	}
	var jejak []store.Jejak
	if d.FolderID != nil {
		jejak, _ = s.Store.Breadcrumb(r.Context(), *d.FolderID)
	}
	s.Store.Audit(r.Context(), c.UserID, "lihat_dokumen", "dokumen", strconv.FormatInt(d.ID, 10), "", s.clientIP(r))
	writeJSON(w, 200, map[string]any{"dokumen": d, "versi": versi, "persetujuan": riwayat, "jejak": jejak,
		"boleh_ubah": bolehUbah(c, d), "boleh_putus": bisaPutus, "pratinjau": bisaPratinjau(d.Mime)})
}

func (s *Server) createDokumen(w http.ResponseWriter, r *http.Request) {
	data, f, err := s.bacaUpload(w, r)
	if err != nil {
		uploadErr(w, err)
		return
	}
	var in metaIn
	if err := json.Unmarshal(data, &in); err != nil {
		s.hapusFile(f.Path)
		writeErr(w, 400, "bagian data harus JSON")
		return
	}
	if strings.TrimSpace(in.Judul) == "" {
		in.Judul = f.NamaFile
	}
	meta, err := s.validasiMeta(r, &in)
	if err != nil {
		s.hapusFile(f.Path)
		writeErr(w, 400, err.Error())
		return
	}
	f.Catatan = strings.TrimSpace(in.Catatan)
	c := claims(r)
	id, err := s.Store.CreateDokumen(r.Context(), meta, f, c.UserID)
	if err != nil {
		s.hapusFile(f.Path)
		internalErr(w, err)
		return
	}
	s.picuEkstraksi()
	s.Store.Audit(r.Context(), c.UserID, "unggah_dokumen", "dokumen", strconv.FormatInt(id, 10), f.NamaFile, s.clientIP(r))
	writeJSON(w, 201, map[string]any{"id": id})
}

func (s *Server) updateDokumen(w http.ResponseWriter, r *http.Request) {
	d, ok := s.ambilDokumen(w, r)
	if !ok {
		return
	}
	c := claims(r)
	if !bolehUbah(c, d) {
		writeErr(w, 403, "Anda tidak berhak mengubah dokumen ini")
		return
	}
	var in metaIn
	if decode(r, &in) != nil {
		writeErr(w, 400, "format permintaan tidak valid")
		return
	}
	meta, err := s.validasiMeta(r, &in)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := s.Store.UpdateMeta(r.Context(), d.ID, meta); err != nil {
		storeErr(w, err, "")
		return
	}
	s.Store.Audit(r.Context(), c.UserID, "ubah_metadata", "dokumen", strconv.FormatInt(d.ID, 10), "", s.clientIP(r))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// deleteDokumen: admin boleh menghapus kapan saja; pemilik hanya saat draf/ditolak.
func (s *Server) deleteDokumen(w http.ResponseWriter, r *http.Request) {
	d, ok := s.ambilDokumen(w, r)
	if !ok {
		return
	}
	c := claims(r)
	pemilik := d.DibuatOleh != nil && *d.DibuatOleh == c.UserID
	if c.Peran != Admin && !(pemilik && (d.Status == "draf" || d.Status == "ditolak")) {
		writeErr(w, 403, "hanya admin, atau pemilik saat dokumen masih draf/ditolak, yang boleh menghapus")
		return
	}
	if err := s.Store.HapusDokumen(r.Context(), d.ID); err != nil {
		storeErr(w, err, "")
		return
	}
	s.Store.Audit(r.Context(), c.UserID, "hapus_dokumen", "dokumen", strconv.FormatInt(d.ID, 10), d.Judul, s.clientIP(r))
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) addVersi(w http.ResponseWriter, r *http.Request) {
	d, ok := s.ambilDokumen(w, r)
	if !ok {
		return
	}
	c := claims(r)
	if !bolehUbah(c, d) {
		writeErr(w, 403, "Anda tidak berhak mengubah dokumen ini")
		return
	}
	if d.Status == "review" {
		writeErr(w, 409, "dokumen sedang direview; batalkan pengajuan dulu untuk mengunggah versi baru")
		return
	}
	data, f, err := s.bacaUpload(w, r)
	if err != nil {
		uploadErr(w, err)
		return
	}
	var in struct{ Catatan string }
	if len(data) > 0 {
		_ = json.Unmarshal(data, &in)
	}
	f.Catatan = strings.TrimSpace(in.Catatan)
	v, err := s.Store.AddVersi(r.Context(), d.ID, f, c.UserID)
	if err != nil {
		s.hapusFile(f.Path)
		storeErr(w, err, "")
		return
	}
	s.picuEkstraksi()
	s.Store.Audit(r.Context(), c.UserID, "unggah_versi", "dokumen", strconv.FormatInt(d.ID, 10),
		fmt.Sprintf("v%d %s", v, f.NamaFile), s.clientIP(r))
	writeJSON(w, 201, map[string]any{"versi": v})
}

// fileVersi mengirim isi file. ?inline=1 untuk pratinjau (hanya tipe yang aman).
func (s *Server) fileVersi(w http.ResponseWriter, r *http.Request) {
	d, ok := s.ambilDokumen(w, r)
	if !ok {
		return
	}
	c := claims(r)
	nv, err := strconv.Atoi(r.PathValue("v"))
	if err != nil || nv <= 0 || (c.Peran == Viewer && nv != d.VersiTerkini) {
		writeErr(w, 404, "versi tidak ditemukan")
		return
	}
	v, err := s.Store.GetVersi(r.Context(), d.ID, nv)
	if err != nil {
		storeErr(w, err, "")
		return
	}
	path, nama := v.Path, v.NamaFile
	if v.PathSah != nil && r.URL.Query().Get("asli") != "1" {
		path = *v.PathSah
		nama = strings.TrimSuffix(v.NamaFile, ".pdf") + " (disahkan).pdf"
	}
	fh, err := os.Open(s.pathFile(path))
	if err != nil {
		internalErr(w, err)
		return
	}
	defer fh.Close()

	inline := r.URL.Query().Get("inline") == "1" && bisaPratinjau(v.Mime)
	disp, ctype := "attachment", "application/octet-stream"
	if inline {
		disp, ctype = "inline", v.Mime
		if strings.HasPrefix(ctype, "text/") {
			ctype += "; charset=utf-8"
		}
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disp, map[string]string{"filename": nama}))
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self' data:; style-src 'unsafe-inline'; sandbox")
	aksi := "unduh_dokumen"
	if inline {
		aksi = "pratinjau_dokumen"
	}
	s.Store.Audit(r.Context(), c.UserID, aksi, "dokumen", strconv.FormatInt(d.ID, 10), fmt.Sprintf("v%d", nv), s.clientIP(r))
	http.ServeContent(w, r, "", v.DiunggahPada, fh)
}

func uploadErr(w http.ResponseWriter, err error) {
	var mbe *http.MaxBytesError
	switch {
	case errors.As(err, &mbe):
		writeErr(w, 413, "ukuran unggahan melebihi batas")
	case errors.Is(err, errUpload):
		writeErr(w, 400, err.Error())
	default:
		internalErr(w, err)
	}
}

// ---------- Lain-lain ----------

func (s *Server) ringkasan(w http.ResponseWriter, r *http.Request) {
	out, err := s.Store.Ringkasan(r.Context())
	if err != nil {
		internalErr(w, err)
		return
	}
	writeJSON(w, 200, out)
}

func (s *Server) listKategori(w http.ResponseWriter, r *http.Request) {
	out, err := s.Store.ListKategori(r.Context())
	if err != nil {
		internalErr(w, err)
		return
	}
	writeJSON(w, 200, out)
}

func (s *Server) listTag(w http.ResponseWriter, r *http.Request) {
	out, err := s.Store.ListTag(r.Context())
	if err != nil {
		internalErr(w, err)
		return
	}
	writeJSON(w, 200, out)
}
