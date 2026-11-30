package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// ErrStatus dikembalikan bila aksi tidak sesuai status dokumen saat ini.
var ErrStatus = errors.New("status dokumen tidak mengizinkan aksi ini")

// ---------- Folder ----------

type Folder struct {
	ID         int       `json:"id"`
	ParentID   *int      `json:"parent_id"`
	Nama       string    `json:"nama"`
	JmlFolder  int       `json:"jml_folder"`
	JmlDokumen int       `json:"jml_dokumen"`
	DibuatPada time.Time `json:"dibuat_pada"`
}

func (s *Store) ListFolder(ctx context.Context, parent *int) ([]Folder, error) {
	rows, err := s.DB.Query(ctx, `SELECT f.id, f.parent_id, f.nama, f.dibuat_pada,
			(SELECT count(*) FROM folder c WHERE c.parent_id=f.id),
			(SELECT count(*) FROM dokumen d WHERE d.folder_id=f.id AND d.dihapus_pada IS NULL)
		FROM folder f WHERE f.parent_id IS NOT DISTINCT FROM $1 ORDER BY lower(f.nama)`, parent)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Folder, error) {
		var f Folder
		err := r.Scan(&f.ID, &f.ParentID, &f.Nama, &f.DibuatPada, &f.JmlFolder, &f.JmlDokumen)
		return f, err
	})
}

type Jejak struct {
	ID   int    `json:"id"`
	Nama string `json:"nama"`
}

// Breadcrumb mengembalikan jalur dari akar sampai folder id.
func (s *Store) Breadcrumb(ctx context.Context, id int) ([]Jejak, error) {
	rows, err := s.DB.Query(ctx, `WITH RECURSIVE j AS (
			SELECT id, parent_id, nama, 0 AS d FROM folder WHERE id=$1
			UNION ALL SELECT f.id, f.parent_id, f.nama, j.d+1 FROM folder f JOIN j ON f.id=j.parent_id WHERE j.d < 50)
		SELECT id, nama FROM j ORDER BY d DESC`, id)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Jejak])
	if err == nil && len(out) == 0 {
		return nil, ErrNotFound
	}
	return out, err
}

func (s *Store) CreateFolder(ctx context.Context, parent *int, nama string, uid int) (int, error) {
	var id int
	err := s.DB.QueryRow(ctx, `INSERT INTO folder (parent_id, nama, dibuat_oleh) VALUES ($1,$2,$3) RETURNING id`,
		parent, nama, uid).Scan(&id)
	if isUnique(err) {
		return 0, ErrConflict
	}
	return id, err
}

func (s *Store) RenameFolder(ctx context.Context, id int, nama string) error {
	tag, err := s.DB.Exec(ctx, `UPDATE folder SET nama=$2 WHERE id=$1`, id, nama)
	if isUnique(err) {
		return ErrConflict
	}
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// DeleteFolder hanya menghapus folder kosong (tanpa subfolder dan dokumen aktif).
// Dokumen terhapus (soft delete) di dalamnya dipindah ke akar agar referensi tetap valid.
func (s *Store) DeleteFolder(ctx context.Context, id int) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var isi int
		if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM folder WHERE parent_id=$1)
			+ (SELECT count(*) FROM dokumen WHERE folder_id=$1 AND dihapus_pada IS NULL)`, id).Scan(&isi); err != nil {
			return err
		}
		if isi > 0 {
			return ErrConflict
		}
		if _, err := tx.Exec(ctx, `UPDATE dokumen SET folder_id=NULL WHERE folder_id=$1`, id); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM folder WHERE id=$1`, id)
		if err == nil && tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return err
	})
}

func (s *Store) FolderExists(ctx context.Context, id int) bool {
	var ok bool
	_ = s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM folder WHERE id=$1)`, id).Scan(&ok)
	return ok
}

// IsDescendant: apakah kandidat berada di dalam (atau sama dengan) folder id.
func (s *Store) IsDescendant(ctx context.Context, id, kandidat int) (bool, error) {
	j, err := s.Breadcrumb(ctx, kandidat)
	if err != nil {
		return false, err
	}
	for _, x := range j {
		if x.ID == id {
			return true, nil
		}
	}
	return false, nil
}

func (s *Store) MoveFolder(ctx context.Context, id int, parent *int) error {
	tag, err := s.DB.Exec(ctx, `UPDATE folder SET parent_id=$2 WHERE id=$1`, id, parent)
	if isUnique(err) {
		return ErrConflict
	}
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// ---------- Dokumen ----------

type Dokumen struct {
	ID             int64     `json:"id"`
	FolderID       *int      `json:"folder_id"`
	Judul          string    `json:"judul"`
	Deskripsi      string    `json:"deskripsi"`
	Kategori       string    `json:"kategori"`
	Tags           []string  `json:"tags"`
	Status         string    `json:"status"`
	VersiTerkini   int       `json:"versi_terkini"`
	DibuatOleh     *int      `json:"dibuat_oleh"`
	NamaPembuat    *string   `json:"nama_pembuat"`
	DibuatPada     time.Time `json:"dibuat_pada"`
	DiperbaruiPada time.Time `json:"diperbarui_pada"`
	NamaFile       string    `json:"nama_file"`
	Mime           string    `json:"mime"`
	Ukuran         int64     `json:"ukuran"`
	Cuplikan       *string   `json:"cuplikan,omitempty"` // potongan isi yang cocok dengan pencarian
}

// dokSelect: %s = ekspresi cuplikan (NULL bila tidak mencari).
const dokSelect = `SELECT d.id, d.folder_id, d.judul, d.deskripsi, d.kategori, d.tags, d.status, d.versi_terkini,
	d.dibuat_oleh, p.nama, d.dibuat_pada, d.diperbarui_pada, v.nama_file, v.mime, v.ukuran, %s
	FROM dokumen d
	JOIN dokumen_versi v ON v.dokumen_id=d.id AND v.versi=d.versi_terkini
	LEFT JOIN pengguna p ON p.id=d.dibuat_oleh `

func scanDok(r pgx.CollectableRow) (Dokumen, error) {
	var d Dokumen
	err := r.Scan(&d.ID, &d.FolderID, &d.Judul, &d.Deskripsi, &d.Kategori, &d.Tags, &d.Status, &d.VersiTerkini,
		&d.DibuatOleh, &d.NamaPembuat, &d.DibuatPada, &d.DiperbaruiPada, &d.NamaFile, &d.Mime, &d.Ukuran, &d.Cuplikan)
	return d, err
}

type FilterDokumen struct {
	FolderID    *int // nil = folder akar (diabaikan bila Global)
	Global      bool // cari di semua folder
	Q           string
	Status      string
	Kategori    string
	Tag         string
	HanyaPublik bool // viewer hanya melihat dokumen disetujui
	Limit       int
}

func (s *Store) ListDokumen(ctx context.Context, f FilterDokumen) ([]Dokumen, error) {
	// Pencarian isi memakai full-text search Postgres pada teks hasil ekstraksi versi terkini,
	// ditambah ILIKE agar potongan kata (mis. "angg" untuk "anggaran") tetap ketemu.
	cuplikan := `NULL::text`
	if f.Q != "" {
		cuplikan = `CASE WHEN to_tsvector('simple', COALESCE(v.teks,'')) @@ plainto_tsquery('simple', $3)
			OR COALESCE(v.teks,'') ILIKE '%'||$3||'%'
			THEN ts_headline('simple', COALESCE(v.teks,''), plainto_tsquery('simple', $3),
				'StartSel=«, StopSel=», MaxWords=18, MinWords=8, MaxFragments=1') END`
	}
	rows, err := s.DB.Query(ctx, fmt.Sprintf(dokSelect, cuplikan)+`WHERE d.dihapus_pada IS NULL
		AND ($1 OR d.folder_id IS NOT DISTINCT FROM $2)
		AND ($3 = '' OR d.judul ILIKE '%'||$3||'%' OR d.deskripsi ILIKE '%'||$3||'%'
			OR v.nama_file ILIKE '%'||$3||'%' OR array_to_string(d.tags, ' ') ILIKE '%'||$3||'%'
			OR to_tsvector('simple', COALESCE(v.teks,'')) @@ plainto_tsquery('simple', $3)
			OR COALESCE(v.teks,'') ILIKE '%'||$3||'%')
		AND ($4 = '' OR d.status = $4)
		AND ($5 = '' OR d.kategori = $5)
		AND ($6 = '' OR $6 = ANY(d.tags))
		AND (NOT $7 OR d.status = 'disetujui')
		ORDER BY d.diperbarui_pada DESC LIMIT $8`,
		f.Global, f.FolderID, f.Q, f.Status, f.Kategori, f.Tag, f.HanyaPublik, f.Limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanDok)
}

func (s *Store) GetDokumen(ctx context.Context, id int64) (*Dokumen, error) {
	rows, err := s.DB.Query(ctx, fmt.Sprintf(dokSelect, "NULL::text")+`WHERE d.id=$1 AND d.dihapus_pada IS NULL`, id)
	if err != nil {
		return nil, err
	}
	d, err := pgx.CollectExactlyOneRow(rows, scanDok)
	return &d, notFound(err)
}

type Versi struct {
	ID             int64      `json:"id"`
	Versi          int        `json:"versi"`
	NamaFile       string     `json:"nama_file"`
	Mime           string     `json:"mime"`
	Ukuran         int64      `json:"ukuran"`
	SHA256         string     `json:"sha256"`
	Path           string     `json:"-"`
	Catatan        string     `json:"catatan"`
	NamaPengunggah *string    `json:"nama_pengunggah"`
	DiunggahPada   time.Time  `json:"diunggah_pada"`
	KodeVerifikasi *string    `json:"kode_verifikasi"`
	DisahkanPada   *time.Time `json:"disahkan_pada"`
	PathSah        *string    `json:"-"`
	SHA256Sah      *string    `json:"sha256_sah"`
	UkuranSah      *int64     `json:"ukuran_sah"`
}

const versiCols = `v.id, v.versi, v.nama_file, v.mime, v.ukuran, v.sha256, v.path, v.catatan, p.nama, v.diunggah_pada,
	v.kode_verifikasi, v.disahkan_pada, v.path_sah, v.sha256_sah, v.ukuran_sah`

// FileBaru = berkas yang sudah tersimpan di disk, siap dicatat sebagai versi.
type FileBaru struct {
	NamaFile, Mime, SHA256, Path, Catatan string
	Ukuran                                int64
}

type DokumenBaru struct {
	FolderID                   *int
	Judul, Deskripsi, Kategori string
	Tags                       []string
}

func (s *Store) CreateDokumen(ctx context.Context, d DokumenBaru, f FileBaru, uid int) (int64, error) {
	var id int64
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO dokumen (folder_id, judul, deskripsi, kategori, tags, dibuat_oleh)
			VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`, d.FolderID, d.Judul, d.Deskripsi, d.Kategori, d.Tags, uid).Scan(&id); err != nil {
			return err
		}
		return insertVersi(ctx, tx, id, 1, f, uid)
	})
	return id, err
}

func insertVersi(ctx context.Context, tx pgx.Tx, dokID int64, versi int, f FileBaru, uid int) error {
	_, err := tx.Exec(ctx, `INSERT INTO dokumen_versi (dokumen_id, versi, nama_file, mime, ukuran, sha256, path, catatan, diunggah_oleh)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, dokID, versi, f.NamaFile, f.Mime, f.Ukuran, f.SHA256, f.Path, f.Catatan, uid)
	return err
}

// lockDok mengunci baris dokumen dalam transaksi dan mengembalikan status & versi terkini.
func lockDok(ctx context.Context, tx pgx.Tx, id int64) (status string, versi int, err error) {
	err = tx.QueryRow(ctx, `SELECT status, versi_terkini FROM dokumen WHERE id=$1 AND dihapus_pada IS NULL FOR UPDATE`, id).
		Scan(&status, &versi)
	return status, versi, notFound(err)
}

// AddVersi menambah versi baru. Dokumen yang sedang direview tidak boleh diubah;
// dokumen yang sudah disetujui/ditolak kembali menjadi draf.
func (s *Store) AddVersi(ctx context.Context, dokID int64, f FileBaru, uid int) (int, error) {
	var baru int
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		status, versi, err := lockDok(ctx, tx, dokID)
		if err != nil {
			return err
		}
		if status == "review" {
			return ErrStatus
		}
		baru = versi + 1
		if err := insertVersi(ctx, tx, dokID, baru, f, uid); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE dokumen SET versi_terkini=$2, status='draf', diperbarui_pada=now() WHERE id=$1`, dokID, baru)
		return err
	})
	return baru, err
}

func (s *Store) ListVersi(ctx context.Context, dokID int64) ([]Versi, error) {
	rows, err := s.DB.Query(ctx, `SELECT `+versiCols+`
		FROM dokumen_versi v LEFT JOIN pengguna p ON p.id=v.diunggah_oleh WHERE v.dokumen_id=$1 ORDER BY v.versi DESC`, dokID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Versi])
}

func (s *Store) GetVersi(ctx context.Context, dokID int64, versi int) (*Versi, error) {
	rows, err := s.DB.Query(ctx, `SELECT `+versiCols+`
		FROM dokumen_versi v JOIN dokumen d ON d.id=v.dokumen_id AND d.dihapus_pada IS NULL
		LEFT JOIN pengguna p ON p.id=v.diunggah_oleh WHERE v.dokumen_id=$1 AND v.versi=$2`, dokID, versi)
	if err != nil {
		return nil, err
	}
	v, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Versi])
	return &v, notFound(err)
}

// UpdateMeta mengubah metadata. Tidak boleh saat dokumen sedang direview.
func (s *Store) UpdateMeta(ctx context.Context, id int64, d DokumenBaru) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		status, _, err := lockDok(ctx, tx, id)
		if err != nil {
			return err
		}
		if status == "review" {
			return ErrStatus
		}
		_, err = tx.Exec(ctx, `UPDATE dokumen SET folder_id=$2, judul=$3, deskripsi=$4, kategori=$5, tags=$6, diperbarui_pada=now() WHERE id=$1`,
			id, d.FolderID, d.Judul, d.Deskripsi, d.Kategori, d.Tags)
		return err
	})
}

// HapusDokumen = soft delete; file tetap ada untuk keperluan audit/pemulihan.
func (s *Store) HapusDokumen(ctx context.Context, id int64) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, _, err := lockDok(ctx, tx, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE persetujuan_tahap SET status='dibatalkan' WHERE status='menunggu'
			AND persetujuan_id IN (SELECT id FROM persetujuan WHERE dokumen_id=$1 AND status='menunggu')`, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE persetujuan SET status='dibatalkan', diputuskan_pada=now() WHERE dokumen_id=$1 AND status='menunggu'`, id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE dokumen SET dihapus_pada=now() WHERE id=$1`, id)
		return err
	})
}

func (s *Store) ListKategori(ctx context.Context) ([]string, error) {
	rows, err := s.DB.Query(ctx, `SELECT DISTINCT kategori FROM dokumen WHERE kategori<>'' AND dihapus_pada IS NULL ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (s *Store) ListTag(ctx context.Context) ([]string, error) {
	rows, err := s.DB.Query(ctx, `SELECT DISTINCT unnest(tags) t FROM dokumen WHERE dihapus_pada IS NULL ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// ---------- Ringkasan dashboard ----------

type Ringkasan struct {
	Total      int            `json:"total"`
	PerStatus  map[string]int `json:"per_status"`
	Menunggu   int            `json:"menunggu_review"`
	UkuranByte int64          `json:"ukuran_byte"`
	Folder     int            `json:"folder"`
}

func (s *Store) Ringkasan(ctx context.Context) (*Ringkasan, error) {
	r := &Ringkasan{PerStatus: map[string]int{"draf": 0, "review": 0, "disetujui": 0, "ditolak": 0}}
	rows, err := s.DB.Query(ctx, `SELECT status, count(*) FROM dokumen WHERE dihapus_pada IS NULL GROUP BY status`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			return nil, err
		}
		r.PerStatus[st] = n
		r.Total += n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	err = s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM persetujuan WHERE status='menunggu'),
		(SELECT COALESCE(sum(v.ukuran),0) FROM dokumen_versi v JOIN dokumen d ON d.id=v.dokumen_id WHERE d.dihapus_pada IS NULL),
		(SELECT count(*) FROM folder)`).Scan(&r.Menunggu, &r.UkuranByte, &r.Folder)
	return r, err
}
