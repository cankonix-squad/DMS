-- Skema awal Document Management System (DMS)

CREATE TABLE IF NOT EXISTS pengguna (
    id            SERIAL PRIMARY KEY,
    username      TEXT NOT NULL UNIQUE,
    nama          TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    peran         TEXT NOT NULL CHECK (peran IN ('admin','reviewer','editor','viewer')),
    aktif         BOOLEAN NOT NULL DEFAULT TRUE,
    token_versi   INT NOT NULL DEFAULT 0,
    dibuat_pada   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Folder bertingkat. parent_id NULL = folder akar.
CREATE TABLE IF NOT EXISTS folder (
    id          SERIAL PRIMARY KEY,
    parent_id   INT REFERENCES folder(id),
    nama        TEXT NOT NULL,
    dibuat_oleh INT REFERENCES pengguna(id),
    dibuat_pada TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_folder_nama ON folder (COALESCE(parent_id, 0), lower(nama));

-- Dokumen = metadata; isi file ada di dokumen_versi.
CREATE TABLE IF NOT EXISTS dokumen (
    id              BIGSERIAL PRIMARY KEY,
    folder_id       INT REFERENCES folder(id),
    judul           TEXT NOT NULL,
    deskripsi       TEXT NOT NULL DEFAULT '',
    kategori        TEXT NOT NULL DEFAULT '',
    tags            TEXT[] NOT NULL DEFAULT '{}',
    status          TEXT NOT NULL DEFAULT 'draf' CHECK (status IN ('draf','review','disetujui','ditolak')),
    versi_terkini   INT NOT NULL DEFAULT 1,
    dibuat_oleh     INT REFERENCES pengguna(id),
    dibuat_pada     TIMESTAMPTZ NOT NULL DEFAULT now(),
    diperbarui_pada TIMESTAMPTZ NOT NULL DEFAULT now(),
    dihapus_pada    TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_dokumen_folder ON dokumen(folder_id) WHERE dihapus_pada IS NULL;
CREATE INDEX IF NOT EXISTS idx_dokumen_status ON dokumen(status) WHERE dihapus_pada IS NULL;
CREATE INDEX IF NOT EXISTS idx_dokumen_tags ON dokumen USING GIN (tags);

CREATE TABLE IF NOT EXISTS dokumen_versi (
    id            BIGSERIAL PRIMARY KEY,
    dokumen_id    BIGINT NOT NULL REFERENCES dokumen(id) ON DELETE CASCADE,
    versi         INT NOT NULL,
    nama_file     TEXT NOT NULL,
    mime          TEXT NOT NULL,
    ukuran        BIGINT NOT NULL,
    sha256        TEXT NOT NULL,
    path          TEXT NOT NULL,
    catatan       TEXT NOT NULL DEFAULT '',
    diunggah_oleh INT REFERENCES pengguna(id),
    diunggah_pada TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (dokumen_id, versi)
);

-- Alur persetujuan: editor mengajukan satu versi, reviewer/admin memutuskan.
CREATE TABLE IF NOT EXISTS persetujuan (
    id               BIGSERIAL PRIMARY KEY,
    dokumen_id       BIGINT NOT NULL REFERENCES dokumen(id) ON DELETE CASCADE,
    versi            INT NOT NULL,
    pengaju_id       INT NOT NULL REFERENCES pengguna(id),
    reviewer_id      INT REFERENCES pengguna(id),
    status           TEXT NOT NULL DEFAULT 'menunggu' CHECK (status IN ('menunggu','disetujui','ditolak','dibatalkan')),
    catatan_pengaju  TEXT NOT NULL DEFAULT '',
    catatan_reviewer TEXT NOT NULL DEFAULT '',
    diajukan_pada    TIMESTAMPTZ NOT NULL DEFAULT now(),
    diputuskan_pada  TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_persetujuan_status ON persetujuan(status);
-- Hanya boleh ada satu pengajuan menunggu per dokumen.
CREATE UNIQUE INDEX IF NOT EXISTS uq_persetujuan_menunggu ON persetujuan(dokumen_id) WHERE status = 'menunggu';

CREATE TABLE IF NOT EXISTS audit_log (
    id          BIGSERIAL PRIMARY KEY,
    pengguna_id INT REFERENCES pengguna(id),
    aksi        TEXT NOT NULL,
    objek       TEXT,
    objek_id    TEXT,
    keterangan  TEXT,
    ip          TEXT,
    waktu       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_waktu ON audit_log(waktu);
