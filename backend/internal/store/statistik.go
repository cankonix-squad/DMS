package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// ---------- Teks untuk pencarian isi ----------

type VersiTanpaTeks struct {
	ID   int64
	Mime string
	Path string
}

// VersiBelumDiekstrak mengembalikan versi yang teksnya belum diekstrak.
func (s *Store) VersiBelumDiekstrak(ctx context.Context, limit int) ([]VersiTanpaTeks, error) {
	rows, err := s.DB.Query(ctx, `SELECT id, mime, path FROM dokumen_versi WHERE teks IS NULL ORDER BY id LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[VersiTanpaTeks])
}

func (s *Store) SimpanTeks(ctx context.Context, versiID int64, teks string) error {
	_, err := s.DB.Exec(ctx, `UPDATE dokumen_versi SET teks=$2 WHERE id=$1`, versiID, teks)
	return err
}

// ---------- Statistik dashboard ----------

type Titik struct {
	Label string `json:"label"`
	Nilai int    `json:"nilai"`
}

type Bulanan struct {
	Bulan     string `json:"bulan"` // YYYY-MM
	Diunggah  int    `json:"diunggah"`
	Disetujui int    `json:"disetujui"`
}

type Aktivitas struct {
	Waktu time.Time `json:"waktu"`
	Nama  string    `json:"nama"`
	Aksi  string    `json:"aksi"`
	Judul string    `json:"judul"`
	DokID int64     `json:"dokumen_id"`
	Ket   string    `json:"keterangan"`
}

type Statistik struct {
	PerBulan      []Bulanan   `json:"per_bulan"`
	PerKategori   []Titik     `json:"per_kategori"`
	RataJamSetuju *float64    `json:"rata_jam_setuju"` // rata-rata durasi pengajuan s.d. disetujui (90 hari terakhir)
	Aktivitas     []Aktivitas `json:"aktivitas"`
}

func (s *Store) Statistik(ctx context.Context, denganAktivitas bool) (*Statistik, error) {
	st := &Statistik{}
	rows, err := s.DB.Query(ctx, `WITH bln AS (
			SELECT to_char(g, 'YYYY-MM') b FROM generate_series(date_trunc('month', now()) - interval '11 months', date_trunc('month', now()), interval '1 month') g)
		SELECT bln.b,
			(SELECT count(*)::int FROM dokumen_versi v JOIN dokumen d ON d.id=v.dokumen_id AND d.dihapus_pada IS NULL WHERE to_char(v.diunggah_pada, 'YYYY-MM')=bln.b),
			(SELECT count(*)::int FROM persetujuan p WHERE p.status='disetujui' AND to_char(p.diputuskan_pada, 'YYYY-MM')=bln.b)
		FROM bln ORDER BY bln.b`)
	if err != nil {
		return nil, err
	}
	if st.PerBulan, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Bulanan]); err != nil {
		return nil, err
	}
	rows, err = s.DB.Query(ctx, `SELECT COALESCE(NULLIF(kategori,''), 'Tanpa kategori'), count(*)::int FROM dokumen
		WHERE dihapus_pada IS NULL GROUP BY 1 ORDER BY 2 DESC, 1 LIMIT 8`)
	if err != nil {
		return nil, err
	}
	if st.PerKategori, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Titik]); err != nil {
		return nil, err
	}
	if err := s.DB.QueryRow(ctx, `SELECT avg(extract(epoch FROM diputuskan_pada - diajukan_pada) / 3600)
		FROM persetujuan WHERE status='disetujui' AND diputuskan_pada > now() - interval '90 days'`).Scan(&st.RataJamSetuju); err != nil {
		return nil, err
	}
	st.Aktivitas = []Aktivitas{}
	if denganAktivitas {
		rows, err = s.DB.Query(ctx, `SELECT a.waktu, p.nama, a.aksi, d.judul, d.id, COALESCE(a.keterangan,'')
			FROM audit_log a JOIN pengguna p ON p.id=a.pengguna_id
			JOIN dokumen d ON a.objek='dokumen' AND d.id::text=a.objek_id AND d.dihapus_pada IS NULL
			WHERE a.aksi IN ('unggah_dokumen','unggah_versi','ajukan_review','review_disetujui','review_ditolak','tahap_disetujui')
			ORDER BY a.waktu DESC LIMIT 10`)
		if err != nil {
			return nil, err
		}
		if st.Aktivitas, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Aktivitas]); err != nil {
			return nil, err
		}
	}
	return st, nil
}

// ---------- Pengesahan tertunda ----------

type BelumDicap struct {
	DokumenID int64
	Versi     int
	Kode      string
	Penyetuju int
}

// VersiBelumDicap: versi PDF yang sudah disetujui (punya kode) tetapi belum memiliki file bercap,
// mis. disetujui sebelum fitur pengesahan ada.
func (s *Store) VersiBelumDicap(ctx context.Context) ([]BelumDicap, error) {
	rows, err := s.DB.Query(ctx, `SELECT v.dokumen_id, v.versi, v.kode_verifikasi,
			COALESCE((SELECT reviewer_id FROM persetujuan p WHERE p.dokumen_id=v.dokumen_id AND p.versi=v.versi AND p.status='disetujui'
				ORDER BY p.id DESC LIMIT 1), 0)
		FROM dokumen_versi v JOIN dokumen d ON d.id=v.dokumen_id AND d.dihapus_pada IS NULL
		WHERE v.kode_verifikasi IS NOT NULL AND v.path_sah IS NULL AND v.mime='application/pdf' LIMIT 500`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[BelumDicap])
}

// WaktuSah mengembalikan waktu pengesahan tercatat suatu versi (atau sekarang bila belum ada),
// sehingga cap yang dibuat ulang tetap memuat waktu persetujuan yang sebenarnya.
func (s *Store) WaktuSah(ctx context.Context, dokID int64, versi int) time.Time {
	var t *time.Time
	_ = s.DB.QueryRow(ctx, `SELECT disahkan_pada FROM dokumen_versi WHERE dokumen_id=$1 AND versi=$2`, dokID, versi).Scan(&t)
	if t == nil {
		return time.Now()
	}
	return t.Local()
}
