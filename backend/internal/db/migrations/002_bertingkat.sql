-- Persetujuan bertingkat, notifikasi, pengesahan (cap + QR), dan pencarian isi dokumen.

ALTER TABLE pengguna ADD COLUMN IF NOT EXISTS jabatan TEXT NOT NULL DEFAULT '';

-- Template alur persetujuan, mis. "Surat Keluar": Kasubag -> Sekretaris -> Kepala Dinas.
CREATE TABLE IF NOT EXISTS alur (
    id          SERIAL PRIMARY KEY,
    nama        TEXT NOT NULL UNIQUE,
    deskripsi   TEXT NOT NULL DEFAULT '',
    aktif       BOOLEAN NOT NULL DEFAULT TRUE,
    dibuat_pada TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS alur_tahap (
    alur_id      INT NOT NULL REFERENCES alur(id) ON DELETE CASCADE,
    urutan       INT NOT NULL,
    nama         TEXT NOT NULL,
    penyetuju_id INT NOT NULL REFERENCES pengguna(id),
    PRIMARY KEY (alur_id, urutan)
);

-- Setiap pengajuan menyalin tahap dari alur (snapshot), sehingga perubahan template tidak
-- memengaruhi pengajuan yang sedang berjalan.
ALTER TABLE persetujuan ADD COLUMN IF NOT EXISTS alur_nama TEXT NOT NULL DEFAULT 'Review';
ALTER TABLE persetujuan ADD COLUMN IF NOT EXISTS tahap_kini INT NOT NULL DEFAULT 1;

CREATE TABLE IF NOT EXISTS persetujuan_tahap (
    persetujuan_id  BIGINT NOT NULL REFERENCES persetujuan(id) ON DELETE CASCADE,
    urutan          INT NOT NULL,
    nama            TEXT NOT NULL,
    penyetuju_id    INT REFERENCES pengguna(id), -- NULL = reviewer/admin mana pun
    status          TEXT NOT NULL DEFAULT 'menunggu' CHECK (status IN ('menunggu','disetujui','ditolak','dibatalkan')),
    catatan         TEXT NOT NULL DEFAULT '',
    diputuskan_oleh INT REFERENCES pengguna(id),
    diputuskan_pada TIMESTAMPTZ,
    PRIMARY KEY (persetujuan_id, urutan)
);
CREATE INDEX IF NOT EXISTS idx_tahap_penyetuju ON persetujuan_tahap(penyetuju_id) WHERE status = 'menunggu';

-- Pengajuan lama menjadi alur satu tahap.
INSERT INTO persetujuan_tahap (persetujuan_id, urutan, nama, penyetuju_id, status, catatan, diputuskan_oleh, diputuskan_pada)
SELECT id, 1, 'Review', CASE WHEN status = 'menunggu' THEN NULL ELSE reviewer_id END, status, catatan_reviewer,
       CASE WHEN status = 'menunggu' THEN NULL ELSE reviewer_id END, diputuskan_pada
FROM persetujuan
ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS notifikasi (
    id          BIGSERIAL PRIMARY KEY,
    pengguna_id INT NOT NULL REFERENCES pengguna(id) ON DELETE CASCADE,
    judul       TEXT NOT NULL,
    pesan       TEXT NOT NULL DEFAULT '',
    tautan      TEXT NOT NULL DEFAULT '',
    dibaca      BOOLEAN NOT NULL DEFAULT FALSE,
    dibuat_pada TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notifikasi_pengguna ON notifikasi(pengguna_id, dibuat_pada DESC);

-- Teks hasil ekstraksi (pencarian isi) dan data pengesahan per versi.
ALTER TABLE dokumen_versi ADD COLUMN IF NOT EXISTS teks TEXT;              -- NULL = belum diekstrak
ALTER TABLE dokumen_versi ADD COLUMN IF NOT EXISTS kode_verifikasi TEXT UNIQUE;
ALTER TABLE dokumen_versi ADD COLUMN IF NOT EXISTS disahkan_pada TIMESTAMPTZ;
ALTER TABLE dokumen_versi ADD COLUMN IF NOT EXISTS path_sah TEXT;          -- PDF bercap
ALTER TABLE dokumen_versi ADD COLUMN IF NOT EXISTS sha256_sah TEXT;
ALTER TABLE dokumen_versi ADD COLUMN IF NOT EXISTS ukuran_sah BIGINT;
CREATE INDEX IF NOT EXISTS idx_versi_teks ON dokumen_versi USING GIN (to_tsvector('simple', COALESCE(teks, '')));

-- Versi yang sudah disetujui sebelum fitur ini tetap mendapat kode verifikasi.
UPDATE dokumen_versi v SET kode_verifikasi = upper(substr(md5(random()::text || v.id::text), 1, 16)),
       disahkan_pada = p.diputuskan_pada
FROM persetujuan p
WHERE p.dokumen_id = v.dokumen_id AND p.versi = v.versi AND p.status = 'disetujui' AND v.kode_verifikasi IS NULL;
