// Package pengesahan membubuhkan cap "DISETUJUI" dan QR code verifikasi pada PDF yang telah disetujui.
package pengesahan

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	qrcode "github.com/skip2/go-qrcode"
)

// Info = data yang dicetak pada cap pengesahan.
type Info struct {
	Kode      string    // kode verifikasi
	URL       string    // alamat halaman verifikasi (isi QR)
	Penyetuju string    // nama & jabatan penyetuju akhir
	Waktu     time.Time // waktu disetujui
}

// KodeBaru membuat kode verifikasi acak 16 karakter (80 bit), mudah dibaca: tanpa 0/O/1/I.
func KodeBaru() string {
	const huruf = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = huruf[int(b[i])%len(huruf)]
	}
	return string(b)
}

// FormatKode menampilkan kode dalam kelompok 4: ABCD-EFGH-JKLM-NPQR.
func FormatKode(k string) string {
	var parts []string
	for i := 0; i < len(k); i += 4 {
		parts = append(parts, k[i:min(i+4, len(k))])
	}
	return strings.Join(parts, "-")
}

// Cap membubuhkan cap pada halaman terakhir PDF di in, hasil ditulis ke out.
func Cap(ctx context.Context, in io.ReadSeeker, out io.Writer, info Info) error {
	conf := model.NewDefaultConfiguration()
	conf.ValidationMode = model.ValidationRelaxed

	n, err := api.PageCount(ctx, in, conf)
	if err != nil {
		return fmt.Errorf("baca PDF: %w", err)
	}
	if _, err := in.Seek(0, io.SeekStart); err != nil {
		return err
	}

	png, err := qrcode.Encode(info.URL, qrcode.Medium, 256)
	if err != nil {
		return err
	}
	qr, err := api.ImageWatermarkForReader(ctx, bytes.NewReader(png),
		"pos:br, off:-24 24, scale:.13 rel, rot:0, op:1", true, false, types.POINTS)
	if err != nil {
		return fmt.Errorf("QR: %w", err)
	}

	teks := fmt.Sprintf("DISETUJUI SECARA ELEKTRONIK\n%s\n%s WIB\nKode verifikasi: %s\nPindai QR untuk memeriksa keaslian",
		info.Penyetuju, info.Waktu.Format("02-01-2006 15:04"), FormatKode(info.Kode))
	cap, err := api.TextWatermark(ctx, teks,
		"fontname:Helvetica, points:8, pos:br, off:-112 28, scale:1 abs, rot:0, op:1, fillcolor:#0A4D8C, bgcolor:#FFFFFF, border:1 round #0A4D8C, margins:4, align:l",
		true, false, types.POINTS, conf)
	if err != nil {
		return fmt.Errorf("cap: %w", err)
	}
	return api.AddWatermarksSliceMap(ctx, in, out, map[int][]*model.Watermark{n: {cap, qr}}, conf)
}
