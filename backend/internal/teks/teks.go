// Package teks mengekstrak teks dari dokumen (PDF, DOCX, XLSX, PPTX, teks) untuk pencarian isi.
package teks

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/ledongthuc/pdf"
)

// MaksTeks membatasi teks yang disimpan per versi (cukup untuk pencarian).
const MaksTeks = 1 << 20

var ErrTidakDidukung = errors.New("tipe file tidak didukung untuk ekstraksi teks")

// Ekstrak mengembalikan teks polos dari file. r harus bisa dibaca acak (file di disk).
func Ekstrak(mime string, r io.ReaderAt, size int64) (s string, err error) {
	defer func() { // pustaka PDF bisa panic pada file rusak
		if p := recover(); p != nil {
			err = fmt.Errorf("ekstraksi gagal: %v", p)
		}
	}()
	switch {
	case mime == "application/pdf":
		s, err = dariPDF(r, size)
	case strings.HasPrefix(mime, "text/"):
		var b []byte
		b, err = io.ReadAll(io.LimitReader(io.NewSectionReader(r, 0, size), MaksTeks))
		s = string(b)
	case strings.Contains(mime, "wordprocessingml"):
		s, err = dariZip(r, size, func(n string) bool { return n == "word/document.xml" })
	case strings.Contains(mime, "spreadsheetml"):
		s, err = dariZip(r, size, func(n string) bool { return n == "xl/sharedStrings.xml" })
	case strings.Contains(mime, "presentationml"):
		s, err = dariZip(r, size, func(n string) bool { return strings.HasPrefix(n, "ppt/slides/slide") && strings.HasSuffix(n, ".xml") })
	default:
		return "", ErrTidakDidukung
	}
	return rapikan(s), err
}

func dariPDF(r io.ReaderAt, size int64) (string, error) {
	f, err := pdf.NewReader(r, size)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for i := 1; i <= f.NumPage() && b.Len() < MaksTeks; i++ {
		p := f.Page(i)
		if p.V.IsNull() {
			continue
		}
		// Susun ulang teks dari posisi glyph: ganti baris bila Y berubah, beri spasi bila ada jarak X.
		var lastY, lastEnd float64
		for i, t := range p.Content().Text {
			if i > 0 {
				fs := math.Max(t.FontSize, 1)
				if math.Abs(t.Y-lastY) > fs*0.5 {
					b.WriteByte('\n')
				} else if t.X-lastEnd > fs*0.15 {
					b.WriteByte(' ')
				}
			}
			b.WriteString(t.S)
			lastY, lastEnd = t.Y, t.X+t.W
		}
		b.WriteByte('\n')
	}
	return b.String(), nil
}

// dariZip membaca XML Office Open di dalam arsip zip dan mengambil semua teksnya.
func dariZip(r io.ReaderAt, size int64, pilih func(string) bool) (string, error) {
	z, err := zip.NewReader(r, size)
	if err != nil {
		return "", err
	}
	var files []*zip.File
	for _, f := range z.File {
		if pilih(f.Name) {
			files = append(files, f)
		}
	}
	sort.Slice(files, func(i, j int) bool { return alami(files[i].Name) < alami(files[j].Name) })
	var b strings.Builder
	for _, f := range files {
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		d := xml.NewDecoder(io.LimitReader(rc, 20<<20))
		for b.Len() < MaksTeks {
			tok, err := d.Token()
			if err != nil {
				break
			}
			switch t := tok.(type) {
			case xml.CharData:
				b.Write(t)
			case xml.EndElement:
				if t.Name.Local == "p" || t.Name.Local == "si" {
					b.WriteByte('\n')
				}
			}
		}
		rc.Close()
	}
	return b.String(), nil
}

var angka = regexp.MustCompile(`\d+`)

// alami mengurutkan slide2 sebelum slide10.
func alami(s string) string {
	return angka.ReplaceAllStringFunc(s, func(n string) string { return fmt.Sprintf("%08s", n) })
}

var spasi = regexp.MustCompile(`[ \t\r\f\v]+`)
var barisKosong = regexp.MustCompile(`\n{3,}`)

func rapikan(s string) string {
	s = strings.ToValidUTF8(s, "")
	s = strings.ReplaceAll(s, "\x00", "")
	s = spasi.ReplaceAllString(s, " ")
	s = barisKosong.ReplaceAllString(s, "\n\n")
	s = strings.TrimSpace(s)
	if len(s) > MaksTeks {
		s = s[:MaksTeks]
		for !utf8.ValidString(s) {
			s = s[:len(s)-1]
		}
	}
	return s
}

// Cocok dipakai di tes: membungkus []byte menjadi ReaderAt.
func Bytes(b []byte) (io.ReaderAt, int64) { return bytes.NewReader(b), int64(len(b)) }
