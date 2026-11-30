package api

import (
	"testing"

	"dms/backend/internal/auth"
	"dms/backend/internal/store"
)

func TestBersihkanNamaFile(t *testing.T) {
	cases := map[string]string{
		"laporan.pdf":           "laporan.pdf",
		"../../etc/passwd":      "passwd",
		`C:\Users\a\surat.docx`: "surat.docx",
		"a\"b\x00c.txt":         "abc.txt",
		"  spasi.txt ":          "spasi.txt",
		"..":                    "",
		"":                      "",
	}
	for in, want := range cases {
		if got := bersihkanNamaFile(in); got != want {
			t.Errorf("bersihkanNamaFile(%q) = %q, mau %q", in, got, want)
		}
	}
}

func TestPathFileTidakKeluar(t *testing.T) {
	s := &Server{StorageDir: "/data/files"}
	if got := s.pathFile("../../etc/passwd"); got != "/data/files/etc/passwd" {
		t.Errorf("pathFile keluar dari StorageDir: %s", got)
	}
}

func TestAturanAkses(t *testing.T) {
	pemilik := 7
	d := &store.Dokumen{DibuatOleh: &pemilik, Status: "draf"}
	cek := []struct {
		c           auth.Claims
		ubah, lihat bool
	}{
		{auth.Claims{UserID: 1, Peran: Admin}, true, true},
		{auth.Claims{UserID: 2, Peran: Reviewer}, true, true},
		{auth.Claims{UserID: 7, Peran: Editor}, true, true},
		{auth.Claims{UserID: 8, Peran: Editor}, false, true},
		{auth.Claims{UserID: 9, Peran: Viewer}, false, false},
	}
	for _, x := range cek {
		if bolehUbah(&x.c, d) != x.ubah || bolehLihat(&x.c, d) != x.lihat {
			t.Errorf("peran %s uid %d: aturan akses salah", x.c.Peran, x.c.UserID)
		}
	}
	d.Status = "disetujui"
	if !bolehLihat(&auth.Claims{Peran: Viewer}, d) {
		t.Error("viewer harus bisa melihat dokumen disetujui")
	}
}

func TestPratinjauHanyaTipeAman(t *testing.T) {
	if bisaPratinjau("text/html") || bisaPratinjau("image/svg+xml") {
		t.Error("HTML/SVG tidak boleh ditampilkan inline")
	}
	if !bisaPratinjau("application/pdf") {
		t.Error("PDF harus bisa dipratinjau")
	}
}
