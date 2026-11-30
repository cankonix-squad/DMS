package api

import (
	"sync"
	"time"
)

// loginLimiter membatasi percobaan login gagal per kunci (IP atau username).
// Setelah Max kegagalan dalam Window, kunci diblokir sampai Window berakhir.
// Disimpan di memori: cukup untuk satu instance backend.
type loginLimiter struct {
	mu     sync.Mutex
	Max    int
	Window time.Duration
	now    func() time.Time
	data   map[string]*percobaan
}

type percobaan struct {
	gagal int
	mulai time.Time
}

func newLoginLimiter(max int, window time.Duration) *loginLimiter {
	return &loginLimiter{Max: max, Window: window, now: time.Now, data: map[string]*percobaan{}}
}

// Blocked mengembalikan lama sisa blokir; 0 berarti boleh mencoba.
func (l *loginLimiter) Blocked(key string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	p := l.data[key]
	if p == nil {
		return 0
	}
	sisa := p.mulai.Add(l.Window).Sub(l.now())
	if sisa <= 0 {
		delete(l.data, key)
		return 0
	}
	if p.gagal >= l.Max {
		return sisa
	}
	return 0
}

func (l *loginLimiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.data) > 10000 {
		l.prune(now)
	}
	p := l.data[key]
	if p == nil || now.Sub(p.mulai) >= l.Window {
		p = &percobaan{mulai: now}
		l.data[key] = p
	}
	p.gagal++
}

func (l *loginLimiter) Reset(key string) {
	l.mu.Lock()
	delete(l.data, key)
	l.mu.Unlock()
}

func (l *loginLimiter) prune(now time.Time) {
	for k, p := range l.data {
		if now.Sub(p.mulai) >= l.Window {
			delete(l.data, k)
		}
	}
}
