# DMS — Document Management System

Aplikasi pengelolaan dokumen berbasis web: folder, unggah/unduh, riwayat versi, metadata & pencarian,
alur persetujuan (ajukan → review → setujui/tolak), dan log audit.

- **Backend**: Go (net/http), PostgreSQL (pgx)
- **Frontend**: React + Vite
- Struktur dan pola kode mengikuti proyek Buku Tamu.

## Peran pengguna

| Peran | Hak akses |
|---|---|
| `admin` | Semua akses: kelola pengguna, log audit, ubah/hapus folder, hapus dokumen apa pun, memutuskan persetujuan |
| `reviewer` | Seperti editor, ditambah menyetujui/menolak pengajuan (bukan pengajuannya sendiri) |
| `editor` | Membuat folder, mengunggah dokumen, mengubah dokumen miliknya, mengajukan review |
| `viewer` | Hanya melihat & mengunduh dokumen berstatus **disetujui** (versi terkini) |

## Alur dokumen

```
draf ──ajukan──▶ review ──setujui──▶ disetujui
  ▲                │  └──tolak────▶ ditolak ──ajukan ulang──▶ review
  └──tarik/batal───┘
disetujui / ditolak ──unggah versi baru──▶ draf
```

- Saat **review**, dokumen terkunci: metadata tidak bisa diubah dan versi baru tidak bisa diunggah.
- Penolakan wajib disertai alasan. Seluruh riwayat pengajuan tersimpan di tabel `persetujuan`.
- Setiap versi menyimpan SHA-256 file sehingga keaslian file bisa dicek.

## Menjalankan dengan Docker

```bash
cp .env.example .env
# isi JWT_SECRET (openssl rand -hex 32) dan ADMIN_PASSWORD
docker compose up -d --build
```

Buka http://localhost:8000 dan login dengan `admin` / ADMIN_PASSWORD.

## Menjalankan untuk pengembangan

Butuh Go 1.26+, Node.js 20+, dan PostgreSQL 14+.

```bash
# database (atau: docker compose up -d db)
createuser -P dms       # password: dms
createdb -O dms dms

# backend
cd backend
set -a; source ../.env; set +a
go run ./cmd/server     # http://localhost:8080, migrasi berjalan otomatis

# frontend (terminal lain)
cd frontend
npm install
npm run dev             # http://localhost:5173, /api diteruskan ke :8080
```

## Struktur

```
backend/
  cmd/server/              entry point, pembuatan admin awal
  internal/api/            handler REST (pengguna, folder, dokumen, upload, persetujuan)
  internal/auth/           JWT + bcrypt, pembatasan per peran, pencabutan token
  internal/db/             koneksi + migrasi SQL (migrations/*.sql)
  internal/store/          query database
frontend/
  src/pages/               Login, Dashboard, Dokumen, DetailDokumen, Persetujuan, Admin
  src/components/ui.jsx    Modal, badge status, ikon file
```

## API ringkas

| Metode | Path | Peran |
|---|---|---|
| POST | /api/auth/login | publik |
| POST | /api/auth/logout, GET /api/me | semua |
| GET | /api/ringkasan, /api/kategori, /api/tag | semua |
| GET | /api/folder?parent_id= | semua |
| POST | /api/folder | admin, reviewer, editor |
| PUT, DELETE | /api/folder/{id} | admin |
| GET | /api/dokumen?folder_id=&q=&status=&kategori=&tag=&global=1 | semua (viewer: hanya disetujui) |
| POST | /api/dokumen (multipart: `data` JSON lalu `file`) | admin, reviewer, editor |
| GET | /api/dokumen/{id} | semua |
| PUT | /api/dokumen/{id} | pemilik, reviewer, admin |
| DELETE | /api/dokumen/{id} | admin; pemilik saat draf/ditolak |
| POST | /api/dokumen/{id}/versi (multipart) | pemilik, reviewer, admin |
| GET | /api/dokumen/{id}/versi/{v}/file?inline=1 | semua |
| POST | /api/dokumen/{id}/ajukan | pemilik, reviewer, admin |
| GET | /api/persetujuan?status= | admin, reviewer (semua); editor (miliknya) |
| POST | /api/persetujuan/{id}/putuskan `{keputusan, catatan}` | admin, reviewer |
| POST | /api/persetujuan/{id}/batal | pengaju, admin |
| GET/POST/PUT | /api/pengguna, /api/pengguna/{id}, /api/pengguna/{id}/password | admin |
| GET | /api/audit, /api/audit/aksi | admin |

## Keamanan

- File disimpan di disk server (`STORAGE_DIR`) dengan nama acak (UUID), bukan nama asli; path tidak bisa keluar dari folder penyimpanan.
- Pratinjau inline hanya untuk PDF, gambar raster, dan teks. Tipe lain (termasuk HTML/SVG) selalu diunduh sebagai `application/octet-stream`, dengan header CSP `sandbox`.
- Batas ukuran unggahan `MAX_UPLOAD_MB` (default 50 MB); file di-stream ke disk, tidak ditampung di memori.
- Hapus dokumen bersifat *soft delete*; file tetap ada untuk audit/pemulihan.
- Login dibatasi (5 gagal per username / 20 per IP dalam 15 menit). Logout, reset password, perubahan peran, atau penonaktifan langsung mencabut token.
- Setiap login, lihat, unduh, unggah, ubah, ajukan, putuskan, dan hapus dicatat di `audit_log`.

## Rencana berikutnya

- Pencarian isi dokumen (full-text / OCR)
- Notifikasi email ke reviewer saat ada pengajuan
- Tempat sampah & pemulihan dokumen terhapus
- Hak akses per folder
- Persetujuan bertingkat (multi-level)
