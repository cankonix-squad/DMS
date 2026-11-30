-- Ekstrak ulang teks PDF dengan penyusunan baris/spasi yang lebih baik.
UPDATE dokumen_versi SET teks = NULL WHERE mime = 'application/pdf';
