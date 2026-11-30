// Package store berisi akses database untuk pengguna, folder, dokumen, persetujuan, dan audit.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("data tidak ditemukan")
	ErrConflict = errors.New("data bentrok")
)

type Store struct {
	DB *pgxpool.Pool
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// isUnique mendeteksi pelanggaran unique constraint (23505).
func isUnique(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

// ---------- Pengguna ----------

type Pengguna struct {
	ID           int       `json:"id"`
	Username     string    `json:"username"`
	Nama         string    `json:"nama"`
	PasswordHash string    `json:"-"`
	Peran        string    `json:"peran"`
	Jabatan      string    `json:"jabatan"`
	Aktif        bool      `json:"aktif"`
	TokenVersi   int       `json:"-"`
	DibuatPada   time.Time `json:"dibuat_pada"`
}

func (s *Store) CountPengguna(ctx context.Context) (int, error) {
	var n int
	err := s.DB.QueryRow(ctx, `SELECT count(*) FROM pengguna`).Scan(&n)
	return n, err
}

func (s *Store) CreatePengguna(ctx context.Context, username, nama, hash, peran string, jabatan ...string) error {
	jab := ""
	if len(jabatan) > 0 {
		jab = jabatan[0]
	}
	_, err := s.DB.Exec(ctx, `INSERT INTO pengguna (username, nama, password_hash, peran, jabatan) VALUES ($1,$2,$3,$4,$5)`,
		username, nama, hash, peran, jab)
	if isUnique(err) {
		return ErrConflict
	}
	return err
}

func (s *Store) PenggunaByUsername(ctx context.Context, username string) (*Pengguna, error) {
	p := &Pengguna{}
	err := s.DB.QueryRow(ctx, `SELECT id, username, nama, password_hash, peran, jabatan, aktif, token_versi, dibuat_pada
		FROM pengguna WHERE lower(username)=lower($1) AND aktif`, username).
		Scan(&p.ID, &p.Username, &p.Nama, &p.PasswordHash, &p.Peran, &p.Jabatan, &p.Aktif, &p.TokenVersi, &p.DibuatPada)
	return p, notFound(err)
}

func (s *Store) ListPengguna(ctx context.Context) ([]Pengguna, error) {
	rows, err := s.DB.Query(ctx, `SELECT id, username, nama, peran, jabatan, aktif, dibuat_pada FROM pengguna ORDER BY username`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Pengguna, error) {
		var p Pengguna
		err := r.Scan(&p.ID, &p.Username, &p.Nama, &p.Peran, &p.Jabatan, &p.Aktif, &p.DibuatPada)
		return p, err
	})
}

// UpdatePengguna mengubah nama/peran/status. Token dicabut agar perubahan langsung berlaku.
func (s *Store) UpdatePengguna(ctx context.Context, id int, nama, jabatan, peran string, aktif bool) error {
	tag, err := s.DB.Exec(ctx, `UPDATE pengguna SET nama=$2, peran=$3, aktif=$4, jabatan=$5,
		token_versi = token_versi + CASE WHEN aktif <> $4 OR peran <> $3 THEN 1 ELSE 0 END WHERE id=$1`, id, nama, peran, aktif, jabatan)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Store) SetPassword(ctx context.Context, id int, hash string) error {
	tag, err := s.DB.Exec(ctx, `UPDATE pengguna SET password_hash=$2, token_versi=token_versi+1 WHERE id=$1`, id, hash)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Store) CabutSesi(ctx context.Context, id int) error {
	_, err := s.DB.Exec(ctx, `UPDATE pengguna SET token_versi=token_versi+1 WHERE id=$1`, id)
	return err
}

// SesiPengguna mengembalikan peran dan versi token pengguna aktif.
func (s *Store) SesiPengguna(ctx context.Context, id int) (string, int, error) {
	var peran string
	var tv int
	err := s.DB.QueryRow(ctx, `SELECT peran, token_versi FROM pengguna WHERE id=$1 AND aktif`, id).Scan(&peran, &tv)
	return peran, tv, notFound(err)
}

// CountAdminAktif dipakai untuk mencegah admin terakhir dinonaktifkan.
func (s *Store) CountAdminAktif(ctx context.Context, kecuali int) (int, error) {
	var n int
	err := s.DB.QueryRow(ctx, `SELECT count(*) FROM pengguna WHERE peran='admin' AND aktif AND id<>$1`, kecuali).Scan(&n)
	return n, err
}

// ---------- Audit ----------

type Audit struct {
	ID         int64     `json:"id"`
	PenggunaID *int      `json:"pengguna_id"`
	Username   *string   `json:"username"`
	Aksi       string    `json:"aksi"`
	Objek      *string   `json:"objek"`
	ObjekID    *string   `json:"objek_id"`
	Keterangan *string   `json:"keterangan"`
	IP         *string   `json:"ip"`
	Waktu      time.Time `json:"waktu"`
}

// Audit mencatat aksi; kegagalan mencatat tidak menggagalkan request.
func (s *Store) Audit(ctx context.Context, uid int, aksi, objek, objekID, ket, ip string) {
	var u any
	if uid > 0 {
		u = uid
	}
	_, _ = s.DB.Exec(ctx, `INSERT INTO audit_log (pengguna_id, aksi, objek, objek_id, keterangan, ip) VALUES ($1,$2,$3,$4,$5,$6)`,
		u, aksi, objek, objekID, ket, ip)
}

type FilterAudit struct {
	Dari, Sampai *time.Time
	Aksi         string
	ObjekID      string
	Limit        int
	Offset       int
}

func (s *Store) ListAudit(ctx context.Context, f FilterAudit) ([]Audit, int, error) {
	where := `WHERE ($1::timestamptz IS NULL OR a.waktu >= $1) AND ($2::timestamptz IS NULL OR a.waktu < $2)
		AND ($3 = '' OR a.aksi = $3) AND ($4 = '' OR a.objek_id = $4)`
	args := []any{f.Dari, f.Sampai, f.Aksi, f.ObjekID}
	var total int
	if err := s.DB.QueryRow(ctx, `SELECT count(*) FROM audit_log a `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.DB.Query(ctx, `SELECT a.id, a.pengguna_id, p.username, a.aksi, a.objek, a.objek_id, a.keterangan, a.ip, a.waktu
		FROM audit_log a LEFT JOIN pengguna p ON p.id=a.pengguna_id `+where+` ORDER BY a.waktu DESC LIMIT $5 OFFSET $6`,
		append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Audit, error) {
		var a Audit
		err := r.Scan(&a.ID, &a.PenggunaID, &a.Username, &a.Aksi, &a.Objek, &a.ObjekID, &a.Keterangan, &a.IP, &a.Waktu)
		return a, err
	})
	return out, total, err
}

func (s *Store) ListAksiAudit(ctx context.Context) ([]string, error) {
	rows, err := s.DB.Query(ctx, `SELECT DISTINCT aksi FROM audit_log ORDER BY aksi`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
