# DMS — Document Management System

Aplikasi pengelolaan dokumen berbasis web untuk instansi: folder, unggah/unduh, riwayat versi,
metadata & **pencarian isi dokumen**, **persetujuan bertingkat** (mis. Kasubag → Sekretaris → Kepala Dinas),
**notifikasi**, **pengesahan elektronik** (cap DISETUJUI + QR code verifikasi pada PDF), dashboard bergrafik, dan log audit.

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

## Persetujuan bertingkat

Admin membuat **alur persetujuan** di menu Admin → Alur persetujuan, misalnya *Surat Keluar*:
1. Verifikasi Kasubag → 2. Paraf Sekretaris → 3. Pengesahan Kepala Dinas.

Setiap tahap punya satu penyetuju (pengguna berperan reviewer/admin; isi kolom **Jabatan** agar tercetak di cap).
Pengaju memilih alur saat mengajukan; tahap disalin ke pengajuan sehingga perubahan alur tidak memengaruhi
pengajuan yang sedang berjalan. Tanpa alur, dokumen direview satu tahap oleh reviewer mana pun.

- Hanya penyetuju tahap yang sedang berjalan yang bisa memutuskan (admin selalu bisa).
- Penolakan di tahap mana pun menghentikan alur; dokumen kembali ke pengaju.
- Notifikasi (ikon lonceng) dikirim ke penyetuju tahap berikutnya dan ke pengaju pada setiap langkah.

## Pengesahan & verifikasi

Saat tahap terakhir disetujui:
- versi tersebut mendapat **kode verifikasi** acak 16 karakter;
- bila PDF, halaman terakhir diberi **cap "DISETUJUI SECARA ELEKTRONIK"** (nama & jabatan penyetuju akhir, waktu, kode)
  dan **QR code** menuju `PUBLIC_URL/v/<kode>`. File asli tetap disimpan (unduh dengan tombol *Asli*).

Halaman `/v/<kode>` bersifat **publik** (tanpa login): menampilkan judul, waktu pengesahan, dan rangkaian penyetuju,
serta bisa **mencocokkan file** yang dipegang pembaca dengan SHA-256 tercatat (dihitung di browser, file tidak diunggah).
Tebakan kode dibatasi 30 kali gagal per IP per 15 menit.

> Cap ini adalah pengesahan elektronik internal aplikasi, **bukan** Tanda Tangan Elektronik tersertifikasi (TTE BSrE/BSSN).
> Integrasi TTE tersertifikasi dapat ditambahkan kemudian.

## Pencarian isi

Teks diekstrak di latar belakang dari PDF (berbasis teks, belum OCR untuk hasil scan), DOCX, XLSX, PPTX, TXT, dan CSV,
lalu dicari dengan full-text search PostgreSQL. Hasil pencarian menampilkan cuplikan dengan kata yang disorot.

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

Cara cepat (database lokal embedded + backend + frontend sekaligus, berhenti dengan Ctrl+C):

```bash
./scripts/dev.sh    # http://localhost:5173, log di backend/data/logs/
```

Skrip memakai Postgres embedded di `scripts/devdb` (port 55433) dan port backend dari `ADDR` di `.env`.
Cara manual:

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

## Data demo

`scripts/demo/seed.mjs` mengisi contoh realistis (katering penerbangan Aerofood ACS): 7 akun dengan jabatan,
2 alur persetujuan, 7 folder, dan 16 dokumen PDF dalam berbagai status, dengan tanggal tersebar ±11 bulan.

```bash
cd scripts/demo && npm install
set -a; . ../../.env; set +a
DEMO_PASSWORD=... STORAGE_DIR=/path/ke/backend/data/files node seed.mjs --reset   # menghapus semua data kecuali admin
```

Restart backend sesudahnya agar PDF yang disetujui dicap ulang dengan tanggal persetujuannya.
Nama klien dan logo diatur di `frontend/src/brand.js` dan `frontend/src/components/LogoBrand.jsx`.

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
| POST | /api/dokumen/{id}/ajukan `{catatan, alur_id}` | pemilik, reviewer, admin |
| GET | /api/persetujuan?status=&perlu=1 | admin, reviewer (semua); editor (miliknya) |
| POST | /api/persetujuan/{id}/putuskan `{keputusan, catatan}` | penyetuju tahap berjalan, admin |
| GET | /api/alur | admin, reviewer, editor |
| POST, PUT | /api/alur, /api/alur/{id} | admin |
| GET | /api/notifikasi; POST /api/notifikasi/{id\|semua}/baca | semua |
| GET | /api/statistik | semua |
| GET | /api/verifikasi/{kode} | **publik** |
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
- OCR untuk dokumen hasil scan
- Integrasi TTE tersertifikasi (BSrE/BSSN)
