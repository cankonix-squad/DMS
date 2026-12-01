package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"dms/backend/internal/pengesahan"
	"dms/backend/internal/store"
	"dms/backend/internal/teks"
)

// sahkan membubuhkan cap DISETUJUI + QR pada versi PDF yang baru disetujui.
// Kegagalan hanya dicatat di log: persetujuan tetap sah, hanya file bercapnya yang tidak ada.
func (s *Server) sahkan(ctx context.Context, dokID int64, versi int, kode string, penyetuju int) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 60*time.Second)
	defer cancel()
	v, err := s.Store.GetVersi(ctx, dokID, versi)
	if err != nil || v.Mime != "application/pdf" {
		return
	}
	in, err := os.Open(s.pathFile(v.Path))
	if err != nil {
		log.Printf("pengesahan dok %d: %v", dokID, err)
		return
	}
	defer in.Close()

	rel := filepath.Join(time.Now().Format("2006/01"), uuid.NewString()+"-sah")
	full := s.pathFile(rel)
	out, err := os.OpenFile(full, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		log.Printf("pengesahan dok %d: %v", dokID, err)
		return
	}
	h := sha256.New()
	cw := &hitung{}
	info := pengesahan.Info{Kode: kode, URL: s.urlVerifikasi(kode), Penyetuju: s.Store.NamaJabatan(ctx, penyetuju), Waktu: s.Store.WaktuSah(ctx, dokID, versi)}
	err = pengesahan.Cap(ctx, in, io.MultiWriter(out, h, cw), info)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = s.Store.SimpanSah(ctx, dokID, versi, filepath.ToSlash(rel), hex.EncodeToString(h.Sum(nil)), cw.n)
	}
	if err != nil {
		os.Remove(full)
		log.Printf("pengesahan dok %d v%d gagal: %v", dokID, versi, err)
	}
}

func (s *Server) urlVerifikasi(kode string) string {
	return strings.TrimRight(s.PublicURL, "/") + "/v/" + kode
}

type hitung struct{ n int64 }

func (h *hitung) Write(p []byte) (int, error) { h.n += int64(len(p)); return len(p), nil }

// ---------- Ekstraksi teks (pencarian isi) ----------

// PekerjaEkstraksi mengekstrak teks versi yang belum diproses, di latar belakang.
// Dipicu setiap ada unggahan (s.picuEkstraksi) dan saat server mulai (memproses data lama).
func (s *Server) PekerjaEkstraksi(ctx context.Context) {
	s.picuEkstraksi()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.ekstrak:
		}
		for {
			list, err := s.Store.VersiBelumDiekstrak(ctx, 20)
			if err != nil {
				log.Printf("ekstraksi: %v", err)
				break
			}
			if len(list) == 0 {
				break
			}
			for _, v := range list {
				_ = s.Store.SimpanTeks(ctx, v.ID, s.ekstrakFile(v))
			}
		}
	}
}

func (s *Server) picuEkstraksi() {
	if s.ekstrak == nil {
		return
	}
	select {
	case s.ekstrak <- struct{}{}:
	default:
	}
}

// ekstrakFile mengembalikan "" bila tipe tidak didukung atau gagal (agar tidak dicoba terus).
func (s *Server) ekstrakFile(v store.VersiTanpaTeks) string {
	f, err := os.Open(s.pathFile(v.Path))
	if err != nil {
		return ""
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return ""
	}
	t, err := teks.Ekstrak(v.Mime, f, st.Size())
	if err != nil && err != teks.ErrTidakDidukung {
		log.Printf("ekstraksi versi %d: %v", v.ID, err)
	}
	return t
}

// ---------- Statistik ----------

func (s *Server) statistik(w http.ResponseWriter, r *http.Request) {
	out, err := s.Store.Statistik(r.Context(), claims(r).Peran != Viewer)
	if err != nil {
		internalErr(w, err)
		return
	}
	writeJSON(w, 200, out)
}

// SahkanTertunda membubuhkan cap pada PDF disetujui yang belum bercap (dijalankan saat server mulai).
func (s *Server) SahkanTertunda(ctx context.Context) {
	list, err := s.Store.VersiBelumDicap(ctx)
	if err != nil {
		log.Printf("pengesahan tertunda: %v", err)
		return
	}
	for _, v := range list {
		s.sahkan(ctx, v.DokumenID, v.Versi, v.Kode, v.Penyetuju)
	}
	if len(list) > 0 {
		log.Printf("pengesahan tertunda: %d PDF dicap", len(list))
	}
}
