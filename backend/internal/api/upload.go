package api

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"dms/backend/internal/store"
)

var errUpload = errors.New("upload tidak valid")

// bacaUpload membaca request multipart dengan bagian "data" (JSON) dan "file".
// File langsung di-stream ke disk sambil dihitung SHA-256-nya, tanpa ditampung di memori.
// Pemanggil wajib memanggil hapusFile(f.Path) bila penyimpanan ke database gagal.
func (s *Server) bacaUpload(w http.ResponseWriter, r *http.Request) (data []byte, f store.FileBaru, err error) {
	r.Body = http.MaxBytesReader(w, r.Body, s.MaxUpload+(1<<20))
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, f, fmt.Errorf("%w: harus multipart/form-data", errUpload)
	}
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			s.hapusFile(f.Path)
			return nil, store.FileBaru{}, fmt.Errorf("%w: %v", errUpload, err)
		}
		switch part.FormName() {
		case "data":
			data, err = io.ReadAll(io.LimitReader(part, 1<<20))
			if err != nil {
				s.hapusFile(f.Path)
				return nil, store.FileBaru{}, err
			}
		case "file":
			if f.Path != "" {
				s.hapusFile(f.Path)
				return nil, store.FileBaru{}, fmt.Errorf("%w: hanya satu file per unggahan", errUpload)
			}
			f, err = s.simpanFile(part)
			if err != nil {
				return nil, store.FileBaru{}, err
			}
		}
		part.Close()
	}
	if f.Path == "" {
		return nil, f, fmt.Errorf("%w: file wajib dipilih", errUpload)
	}
	return data, f, nil
}

func (s *Server) simpanFile(part io.Reader) (store.FileBaru, error) {
	p, _ := part.(interface{ FileName() string })
	nama := ""
	if p != nil {
		nama = bersihkanNamaFile(p.FileName())
	}
	if nama == "" {
		return store.FileBaru{}, fmt.Errorf("%w: nama file kosong", errUpload)
	}
	rel := filepath.Join(time.Now().Format("2006/01"), uuid.NewString())
	full := filepath.Join(s.StorageDir, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		return store.FileBaru{}, err
	}
	out, err := os.OpenFile(full, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return store.FileBaru{}, err
	}
	h := sha256.New()
	head := &sniffer{}
	n, err := io.Copy(io.MultiWriter(out, h, head), io.LimitReader(part, s.MaxUpload+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > s.MaxUpload {
		err = fmt.Errorf("%w: ukuran file melebihi batas %d MB", errUpload, s.MaxUpload>>20)
	}
	if err == nil && n == 0 {
		err = fmt.Errorf("%w: file kosong", errUpload)
	}
	if err != nil {
		os.Remove(full)
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			err = fmt.Errorf("%w: ukuran file melebihi batas %d MB", errUpload, s.MaxUpload>>20)
		}
		return store.FileBaru{}, err
	}
	return store.FileBaru{NamaFile: nama, Mime: tebakMime(nama, head.buf), Ukuran: n,
		SHA256: hex.EncodeToString(h.Sum(nil)), Path: filepath.ToSlash(rel)}, nil
}

func (s *Server) hapusFile(rel string) {
	if rel != "" {
		os.Remove(s.pathFile(rel))
	}
}

// pathFile mengubah path relatif di database menjadi path di disk, tanpa bisa keluar dari StorageDir.
func (s *Server) pathFile(rel string) string {
	return filepath.Join(s.StorageDir, filepath.Clean("/"+rel))
}

// sniffer menyimpan 512 byte pertama untuk deteksi tipe konten.
type sniffer struct{ buf []byte }

func (s *sniffer) Write(p []byte) (int, error) {
	if sisa := 512 - len(s.buf); sisa > 0 {
		s.buf = append(s.buf, p[:min(sisa, len(p))]...)
	}
	return len(p), nil
}

func tebakMime(nama string, head []byte) string {
	if m := mime.TypeByExtension(strings.ToLower(filepath.Ext(nama))); m != "" {
		m, _, _ = strings.Cut(m, ";")
		return m
	}
	m, _, _ := strings.Cut(http.DetectContentType(head), ";")
	return m
}

func bersihkanNamaFile(n string) string {
	n = filepath.Base(strings.ReplaceAll(n, "\\", "/"))
	n = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 || r == '"' {
			return -1
		}
		return r
	}, n)
	n = strings.TrimSpace(n)
	if n == "." || n == ".." || n == "/" {
		return ""
	}
	for len(n) > 200 {
		_, size := utf8.DecodeLastRuneInString(n)
		n = n[:len(n)-size]
	}
	return n
}

// mimeInline: tipe yang aman ditampilkan langsung di browser (pratinjau).
var mimeInline = map[string]bool{
	"application/pdf": true, "image/png": true, "image/jpeg": true, "image/gif": true, "image/webp": true,
	"text/plain": true, "text/csv": true, "text/markdown": true,
}

func bisaPratinjau(m string) bool { return mimeInline[m] }
