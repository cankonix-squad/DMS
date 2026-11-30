package pengesahan

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dms/backend/internal/teks"
)

// pdfMinimal membuat PDF satu halaman yang valid.
func pdfMinimal() []byte {
	isi := "BT /F1 18 Tf 60 780 Td (Dokumen Uji Pengesahan) Tj ET\n"
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		"<< /Length " + itoa(len(isi)) + " >>\nstream\n" + isi + "endstream",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	var offs []int
	for i, o := range objs {
		offs = append(offs, b.Len())
		b.WriteString(itoa(i+1) + " 0 obj\n" + o + "\nendobj\n")
	}
	x := b.Len()
	b.WriteString("xref\n0 6\n0000000000 65535 f \n")
	for _, o := range offs {
		s := itoa(o)
		for len(s) < 10 {
			s = "0" + s
		}
		b.WriteString(s + " 00000 n \n")
	}
	b.WriteString("trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n" + itoa(x) + "\n%%EOF\n")
	return b.Bytes()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

func TestCap(t *testing.T) {
	var out bytes.Buffer
	info := Info{Kode: KodeBaru(), URL: "http://localhost:5173/v/ABC", Penyetuju: "Dr. Budi, Kepala Dinas", Waktu: time.Now()}
	if err := Cap(context.Background(), bytes.NewReader(pdfMinimal()), &out, info); err != nil {
		t.Fatal(err)
	}
	if out.Len() == 0 {
		t.Fatal("hasil kosong")
	}
	if dir := os.Getenv("SIMPAN_CAP"); dir != "" { // untuk diperiksa manual
		_ = os.WriteFile(filepath.Join(dir, "cap.pdf"), out.Bytes(), 0o644)
	}
	// hasil harus tetap PDF yang bisa dibaca dan memuat teks aslinya
	txt, err := teks.Ekstrak("application/pdf", bytes.NewReader(out.Bytes()), int64(out.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains([]byte(txt), []byte("Pengesahan")) {
		t.Errorf("teks asli hilang setelah dicap: %q", txt)
	}
}

func TestKode(t *testing.T) {
	k := KodeBaru()
	if len(k) != 16 || FormatKode(k)[4] != '-' {
		t.Fatalf("kode tidak valid: %s", k)
	}
	if KodeBaru() == k {
		t.Fatal("kode harus acak")
	}
}
