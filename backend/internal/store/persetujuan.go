package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// ---------- Alur persetujuan (template) ----------

type TahapAlur struct {
	Urutan        int    `json:"urutan"`
	Nama          string `json:"nama"`
	PenyetujuID   int    `json:"penyetuju_id"`
	NamaPenyetuju string `json:"nama_penyetuju"`
	Jabatan       string `json:"jabatan"`
}

type Alur struct {
	ID        int         `json:"id"`
	Nama      string      `json:"nama"`
	Deskripsi string      `json:"deskripsi"`
	Aktif     bool        `json:"aktif"`
	Tahap     []TahapAlur `json:"tahap"`
}

func (s *Store) ListAlur(ctx context.Context, hanyaAktif bool) ([]Alur, error) {
	rows, err := s.DB.Query(ctx, `SELECT id, nama, deskripsi, aktif FROM alur WHERE aktif OR NOT $1 ORDER BY nama`, hanyaAktif)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Alur, error) {
		var a Alur
		err := r.Scan(&a.ID, &a.Nama, &a.Deskripsi, &a.Aktif)
		a.Tahap = []TahapAlur{}
		return a, err
	})
	if err != nil || len(out) == 0 {
		return out, err
	}
	idx := map[int]int{}
	for i, a := range out {
		idx[a.ID] = i
	}
	rows, err = s.DB.Query(ctx, `SELECT t.alur_id, t.urutan, t.nama, t.penyetuju_id, p.nama, p.jabatan
		FROM alur_tahap t JOIN pengguna p ON p.id=t.penyetuju_id ORDER BY t.alur_id, t.urutan`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var aid int
		var t TahapAlur
		if err := rows.Scan(&aid, &t.Urutan, &t.Nama, &t.PenyetujuID, &t.NamaPenyetuju, &t.Jabatan); err != nil {
			return nil, err
		}
		if i, ok := idx[aid]; ok {
			out[i].Tahap = append(out[i].Tahap, t)
		}
	}
	return out, rows.Err()
}

// SimpanAlur membuat (id=0) atau mengganti alur beserta seluruh tahapnya.
func (s *Store) SimpanAlur(ctx context.Context, a Alur) (int, error) {
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if a.ID == 0 {
			if err := tx.QueryRow(ctx, `INSERT INTO alur (nama, deskripsi, aktif) VALUES ($1,$2,$3) RETURNING id`,
				a.Nama, a.Deskripsi, a.Aktif).Scan(&a.ID); err != nil {
				return err
			}
		} else {
			tag, err := tx.Exec(ctx, `UPDATE alur SET nama=$2, deskripsi=$3, aktif=$4 WHERE id=$1`, a.ID, a.Nama, a.Deskripsi, a.Aktif)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return ErrNotFound
			}
			if _, err := tx.Exec(ctx, `DELETE FROM alur_tahap WHERE alur_id=$1`, a.ID); err != nil {
				return err
			}
		}
		for i, t := range a.Tahap {
			if _, err := tx.Exec(ctx, `INSERT INTO alur_tahap (alur_id, urutan, nama, penyetuju_id) VALUES ($1,$2,$3,$4)`,
				a.ID, i+1, t.Nama, t.PenyetujuID); err != nil {
				return err
			}
		}
		return nil
	})
	if isUnique(err) {
		return 0, ErrConflict
	}
	return a.ID, err
}

// PenyetujuValid: pengguna aktif dengan peran admin/reviewer.
func (s *Store) PenyetujuValid(ctx context.Context, id int) bool {
	var ok bool
	_ = s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pengguna WHERE id=$1 AND aktif AND peran IN ('admin','reviewer'))`, id).Scan(&ok)
	return ok
}

// ---------- Pengajuan ----------

type TahapPengajuan struct {
	Urutan         int        `json:"urutan"`
	Nama           string     `json:"nama"`
	PenyetujuID    *int       `json:"penyetuju_id"`
	NamaPenyetuju  *string    `json:"nama_penyetuju"`
	Jabatan        *string    `json:"jabatan"`
	Status         string     `json:"status"`
	Catatan        string     `json:"catatan"`
	NamaPemutus    *string    `json:"nama_pemutus"`
	DiputuskanPada *time.Time `json:"diputuskan_pada"`
}

type Persetujuan struct {
	ID                int64            `json:"id"`
	DokumenID         int64            `json:"dokumen_id"`
	JudulDokumen      string           `json:"judul_dokumen"`
	Versi             int              `json:"versi"`
	PengajuID         int              `json:"pengaju_id"`
	NamaPengaju       string           `json:"nama_pengaju"`
	ReviewerID        *int             `json:"reviewer_id"`
	NamaReviewer      *string          `json:"nama_reviewer"`
	Status            string           `json:"status"`
	CatatanPengaju    string           `json:"catatan_pengaju"`
	CatatanReviewer   string           `json:"catatan_reviewer"`
	DiajukanPada      time.Time        `json:"diajukan_pada"`
	DiputuskanPada    *time.Time       `json:"diputuskan_pada"`
	AlurNama          string           `json:"alur_nama"`
	TahapKini         int              `json:"tahap_kini"`
	JumlahTahap       int              `json:"jumlah_tahap"`
	NamaTahapKini     *string          `json:"nama_tahap_kini"`
	PenyetujuKini     *int             `json:"penyetuju_kini_id"`
	NamaPenyetujuKini *string          `json:"nama_penyetuju_kini"`
	Tahap             []TahapPengajuan `json:"tahap,omitempty"`
}

// TahapBaru = satu tahap yang akan dibuat untuk pengajuan.
type TahapBaru struct {
	Nama        string
	PenyetujuID *int
}

// Ajukan mengajukan versi terkini untuk disetujui melalui tahap-tahap yang diberikan.
func (s *Store) Ajukan(ctx context.Context, dokID int64, uid int, catatan, alurNama string, tahap []TahapBaru) (int64, error) {
	if len(tahap) == 0 {
		return 0, errors.New("alur tanpa tahap")
	}
	var id int64
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		status, versi, err := lockDok(ctx, tx, dokID)
		if err != nil {
			return err
		}
		if status != "draf" && status != "ditolak" {
			return ErrStatus
		}
		if err := tx.QueryRow(ctx, `INSERT INTO persetujuan (dokumen_id, versi, pengaju_id, catatan_pengaju, alur_nama)
			VALUES ($1,$2,$3,$4,$5) RETURNING id`, dokID, versi, uid, catatan, alurNama).Scan(&id); err != nil {
			return err
		}
		for i, t := range tahap {
			if _, err := tx.Exec(ctx, `INSERT INTO persetujuan_tahap (persetujuan_id, urutan, nama, penyetuju_id) VALUES ($1,$2,$3,$4)`,
				id, i+1, t.Nama, t.PenyetujuID); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `UPDATE dokumen SET status='review', diperbarui_pada=now() WHERE id=$1`, dokID)
		return err
	})
	return id, err
}

// Menunggu = keadaan pengajuan yang sedang menunggu keputusan.
type Menunggu struct {
	ID          int64
	DokumenID   int64
	Judul       string
	Versi       int
	PengajuID   int
	TahapKini   int
	JumlahTahap int
	NamaTahap   string
	PenyetujuID *int // nil = reviewer/admin mana pun
}

func (s *Store) PengajuanMenunggu(ctx context.Context, id int64) (*Menunggu, error) {
	m := &Menunggu{}
	err := s.DB.QueryRow(ctx, `SELECT ps.id, ps.dokumen_id, d.judul, ps.versi, ps.pengaju_id, ps.tahap_kini,
			(SELECT count(*) FROM persetujuan_tahap WHERE persetujuan_id=ps.id), t.nama, t.penyetuju_id
		FROM persetujuan ps JOIN dokumen d ON d.id=ps.dokumen_id
		JOIN persetujuan_tahap t ON t.persetujuan_id=ps.id AND t.urutan=ps.tahap_kini
		WHERE ps.id=$1 AND ps.status='menunggu'`, id).
		Scan(&m.ID, &m.DokumenID, &m.Judul, &m.Versi, &m.PengajuID, &m.TahapKini, &m.JumlahTahap, &m.NamaTahap, &m.PenyetujuID)
	return m, notFound(err)
}

// HasilPutusan menjelaskan apa yang terjadi setelah sebuah keputusan.
type HasilPutusan struct {
	Selesai        bool // pengajuan selesai (disetujui akhir / ditolak)
	TahapBerikut   *Menunggu
	KodeVerifikasi string // diisi bila disetujui akhir
}

// Putuskan memutuskan tahap `tahap` dari pengajuan id. Bila disetujui dan masih ada tahap berikutnya,
// pengajuan maju ke tahap itu; bila tahap terakhir, dokumen disetujui dan versi mendapat kode verifikasi.
func (s *Store) Putuskan(ctx context.Context, id int64, tahap, uid int, keputusan, catatan, kodeBaru string) (*HasilPutusan, error) {
	if keputusan != "disetujui" && keputusan != "ditolak" {
		return nil, ErrStatus
	}
	h := &HasilPutusan{}
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var dokID int64
		var versi, kini, jumlah int
		err := tx.QueryRow(ctx, `SELECT dokumen_id, versi, tahap_kini, (SELECT count(*) FROM persetujuan_tahap WHERE persetujuan_id=$1)
			FROM persetujuan WHERE id=$1 AND status='menunggu' FOR UPDATE`, id).Scan(&dokID, &versi, &kini, &jumlah)
		if err != nil {
			return notFound(err)
		}
		if kini != tahap {
			return ErrConflict // tahap sudah berubah sejak diperiksa
		}
		if _, err := tx.Exec(ctx, `UPDATE persetujuan_tahap SET status=$3, catatan=$4, diputuskan_oleh=$5, diputuskan_pada=now()
			WHERE persetujuan_id=$1 AND urutan=$2`, id, kini, keputusan, catatan, uid); err != nil {
			return err
		}
		if keputusan == "disetujui" && kini < jumlah {
			_, err := tx.Exec(ctx, `UPDATE persetujuan SET tahap_kini=tahap_kini+1 WHERE id=$1`, id)
			return err
		}
		h.Selesai = true
		if _, err := tx.Exec(ctx, `UPDATE persetujuan_tahap SET status='dibatalkan' WHERE persetujuan_id=$1 AND status='menunggu'`, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE persetujuan SET status=$2, reviewer_id=$3, catatan_reviewer=$4, diputuskan_pada=now() WHERE id=$1`,
			id, keputusan, uid, catatan); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE dokumen SET status=$2, diperbarui_pada=now() WHERE id=$1`, dokID, keputusan); err != nil {
			return err
		}
		if keputusan == "disetujui" {
			h.KodeVerifikasi = kodeBaru
			_, err := tx.Exec(ctx, `UPDATE dokumen_versi SET kode_verifikasi=$3, disahkan_pada=now() WHERE dokumen_id=$1 AND versi=$2`,
				dokID, versi, kodeBaru)
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if !h.Selesai {
		h.TahapBerikut, err = s.PengajuanMenunggu(ctx, id)
	}
	return h, err
}

// Batalkan menarik pengajuan; dokumen kembali menjadi draf.
func (s *Store) Batalkan(ctx context.Context, id int64, uid int) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var dokID int64
		err := tx.QueryRow(ctx, `UPDATE persetujuan SET status='dibatalkan', reviewer_id=$2, diputuskan_pada=now()
			WHERE id=$1 AND status='menunggu' RETURNING dokumen_id`, id, uid).Scan(&dokID)
		if err != nil {
			return notFound(err)
		}
		if _, err := tx.Exec(ctx, `UPDATE persetujuan_tahap SET status='dibatalkan' WHERE persetujuan_id=$1 AND status='menunggu'`, id); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE dokumen SET status='draf', diperbarui_pada=now() WHERE id=$1`, dokID)
		return err
	})
}

type FilterPersetujuan struct {
	Status    string
	DokumenID int64
	PengajuID int
	// PerluTindakan: hanya pengajuan menunggu yang tahap kininya bisa diputuskan pengguna ini.
	PerluTindakan int
	BisaSemua     bool // pengguna admin/reviewer: tahap tanpa penyetuju tertentu ikut dihitung
}

func (s *Store) ListPersetujuan(ctx context.Context, f FilterPersetujuan) ([]Persetujuan, error) {
	rows, err := s.DB.Query(ctx, `SELECT ps.id, ps.dokumen_id, d.judul, ps.versi, ps.pengaju_id, pa.nama, ps.reviewer_id, pr.nama,
			ps.status, ps.catatan_pengaju, ps.catatan_reviewer, ps.diajukan_pada, ps.diputuskan_pada,
			ps.alur_nama, ps.tahap_kini, (SELECT count(*)::int FROM persetujuan_tahap x WHERE x.persetujuan_id=ps.id),
			t.nama, t.penyetuju_id, pt.nama
		FROM persetujuan ps JOIN dokumen d ON d.id=ps.dokumen_id AND d.dihapus_pada IS NULL
		JOIN pengguna pa ON pa.id=ps.pengaju_id LEFT JOIN pengguna pr ON pr.id=ps.reviewer_id
		LEFT JOIN persetujuan_tahap t ON t.persetujuan_id=ps.id AND t.urutan=ps.tahap_kini AND ps.status='menunggu'
		LEFT JOIN pengguna pt ON pt.id=t.penyetuju_id
		WHERE ($1 = '' OR ps.status=$1) AND ($2 = 0 OR ps.dokumen_id=$2) AND ($3 = 0 OR ps.pengaju_id=$3)
			AND ($4 = 0 OR (ps.status='menunggu' AND ps.pengaju_id<>$4 AND (t.penyetuju_id=$4 OR (t.penyetuju_id IS NULL AND $5))))
		ORDER BY ps.diajukan_pada DESC LIMIT 200`, f.Status, f.DokumenID, f.PengajuID, f.PerluTindakan, f.BisaSemua)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Persetujuan, error) {
		var p Persetujuan
		err := r.Scan(&p.ID, &p.DokumenID, &p.JudulDokumen, &p.Versi, &p.PengajuID, &p.NamaPengaju, &p.ReviewerID, &p.NamaReviewer,
			&p.Status, &p.CatatanPengaju, &p.CatatanReviewer, &p.DiajukanPada, &p.DiputuskanPada,
			&p.AlurNama, &p.TahapKini, &p.JumlahTahap, &p.NamaTahapKini, &p.PenyetujuKini, &p.NamaPenyetujuKini)
		return p, err
	})
}

// IsiTahap melengkapi daftar pengajuan dengan rincian setiap tahapnya.
func (s *Store) IsiTahap(ctx context.Context, list []Persetujuan) error {
	if len(list) == 0 {
		return nil
	}
	ids := make([]int64, len(list))
	idx := map[int64]int{}
	for i, p := range list {
		ids[i] = p.ID
		idx[p.ID] = i
		list[i].Tahap = []TahapPengajuan{}
	}
	rows, err := s.DB.Query(ctx, `SELECT t.persetujuan_id, t.urutan, t.nama, t.penyetuju_id, p.nama, p.jabatan, t.status, t.catatan, q.nama, t.diputuskan_pada
		FROM persetujuan_tahap t LEFT JOIN pengguna p ON p.id=t.penyetuju_id LEFT JOIN pengguna q ON q.id=t.diputuskan_oleh
		WHERE t.persetujuan_id = ANY($1) ORDER BY t.persetujuan_id, t.urutan`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var pid int64
		var t TahapPengajuan
		if err := rows.Scan(&pid, &t.Urutan, &t.Nama, &t.PenyetujuID, &t.NamaPenyetuju, &t.Jabatan, &t.Status, &t.Catatan, &t.NamaPemutus, &t.DiputuskanPada); err != nil {
			return err
		}
		list[idx[pid]].Tahap = append(list[idx[pid]].Tahap, t)
	}
	return rows.Err()
}

// PenyetujuUmum: semua admin & reviewer aktif (untuk tahap tanpa penyetuju tertentu).
func (s *Store) PenyetujuUmum(ctx context.Context) ([]int, error) {
	rows, err := s.DB.Query(ctx, `SELECT id FROM pengguna WHERE aktif AND peran IN ('admin','reviewer') ORDER BY id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int])
}

// NamaJabatan mengembalikan "Nama, Jabatan" untuk dicetak di cap.
func (s *Store) NamaJabatan(ctx context.Context, uid int) string {
	var nama, jab string
	_ = s.DB.QueryRow(ctx, `SELECT nama, jabatan FROM pengguna WHERE id=$1`, uid).Scan(&nama, &jab)
	if jab != "" {
		return nama + ", " + jab
	}
	return nama
}

// ---------- Pengesahan & verifikasi ----------

// SimpanSah mencatat file PDF bercap untuk sebuah versi.
func (s *Store) SimpanSah(ctx context.Context, dokID int64, versi int, path, sha string, ukuran int64) error {
	_, err := s.DB.Exec(ctx, `UPDATE dokumen_versi SET path_sah=$3, sha256_sah=$4, ukuran_sah=$5 WHERE dokumen_id=$1 AND versi=$2`,
		dokID, versi, path, sha, ukuran)
	return err
}

type Verifikasi struct {
	Kode         string           `json:"kode"`
	Judul        string           `json:"judul"`
	Kategori     string           `json:"kategori"`
	Versi        int              `json:"versi"`
	NamaFile     string           `json:"nama_file"`
	SHA256       string           `json:"sha256"`
	SHA256Sah    *string          `json:"sha256_sah"`
	DisahkanPada *time.Time       `json:"disahkan_pada"`
	AlurNama     string           `json:"alur_nama"`
	Pengaju      string           `json:"pengaju"`
	Tahap        []TahapPengajuan `json:"tahap"`
	Berlaku      bool             `json:"berlaku"`    // dokumen belum dihapus & versi ini masih versi yang disetujui terakhir
	Keterangan   string           `json:"keterangan"` // alasan bila tidak berlaku
}

// CariVerifikasi mencari versi berdasarkan kode verifikasi (untuk halaman publik).
func (s *Store) CariVerifikasi(ctx context.Context, kode string) (*Verifikasi, error) {
	v := &Verifikasi{Kode: kode}
	var dokID int64
	var dihapus *time.Time
	var versiKini int
	err := s.DB.QueryRow(ctx, `SELECT d.id, d.judul, d.kategori, v.versi, v.nama_file, v.sha256, v.sha256_sah, v.disahkan_pada,
			d.dihapus_pada, d.versi_terkini
		FROM dokumen_versi v JOIN dokumen d ON d.id=v.dokumen_id WHERE v.kode_verifikasi=$1`, kode).
		Scan(&dokID, &v.Judul, &v.Kategori, &v.Versi, &v.NamaFile, &v.SHA256, &v.SHA256Sah, &v.DisahkanPada, &dihapus, &versiKini)
	if err != nil {
		return nil, notFound(err)
	}
	switch {
	case dihapus != nil:
		v.Keterangan = "Dokumen ini telah dihapus dari sistem."
	case versiKini != v.Versi:
		v.Berlaku = true
		v.Keterangan = "Sudah ada versi yang lebih baru dari dokumen ini."
	default:
		v.Berlaku = true
	}
	v.Tahap = []TahapPengajuan{}
	var pid int64
	err = s.DB.QueryRow(ctx, `SELECT ps.id, ps.alur_nama, pa.nama FROM persetujuan ps JOIN pengguna pa ON pa.id=ps.pengaju_id
		WHERE ps.dokumen_id=$1 AND ps.versi=$2 AND ps.status='disetujui' ORDER BY ps.id DESC LIMIT 1`, dokID, v.Versi).
		Scan(&pid, &v.AlurNama, &v.Pengaju)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, nil
	}
	if err != nil {
		return nil, err
	}
	list := []Persetujuan{{ID: pid}}
	if err := s.IsiTahap(ctx, list); err != nil {
		return nil, err
	}
	v.Tahap = list[0].Tahap
	return v, nil
}

// ---------- Notifikasi ----------

type Notifikasi struct {
	ID         int64     `json:"id"`
	Judul      string    `json:"judul"`
	Pesan      string    `json:"pesan"`
	Tautan     string    `json:"tautan"`
	Dibaca     bool      `json:"dibaca"`
	DibuatPada time.Time `json:"dibuat_pada"`
}

func (s *Store) Kirim(ctx context.Context, uids []int, judul, pesan, tautan string) error {
	if len(uids) == 0 {
		return nil
	}
	_, err := s.DB.Exec(ctx, `INSERT INTO notifikasi (pengguna_id, judul, pesan, tautan)
		SELECT DISTINCT u, $2, $3, $4 FROM unnest($1::int[]) u`, uids, judul, pesan, tautan)
	return err
}

func (s *Store) ListNotifikasi(ctx context.Context, uid int) ([]Notifikasi, int, error) {
	rows, err := s.DB.Query(ctx, `SELECT id, judul, pesan, tautan, dibaca, dibuat_pada FROM notifikasi
		WHERE pengguna_id=$1 ORDER BY dibuat_pada DESC, id DESC LIMIT 30`, uid)
	if err != nil {
		return nil, 0, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Notifikasi])
	if err != nil {
		return nil, 0, err
	}
	var belum int
	err = s.DB.QueryRow(ctx, `SELECT count(*) FROM notifikasi WHERE pengguna_id=$1 AND NOT dibaca`, uid).Scan(&belum)
	return out, belum, err
}

// TandaiDibaca: id=0 berarti semua notifikasi milik pengguna.
func (s *Store) TandaiDibaca(ctx context.Context, uid int, id int64) error {
	_, err := s.DB.Exec(ctx, `UPDATE notifikasi SET dibaca=TRUE WHERE pengguna_id=$1 AND ($2 = 0 OR id=$2) AND NOT dibaca`, uid, id)
	return err
}
