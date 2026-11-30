package api

import (
	"fmt"
	"net"
	"net/http"
	"strings"
)

// ParseTrustedProxies membaca daftar CIDR/IP dipisah koma, mis. "127.0.0.1,172.16.0.0/12".
func ParseTrustedProxies(s string) ([]*net.IPNet, error) {
	var out []*net.IPNet
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !strings.Contains(part, "/") {
			if ip := net.ParseIP(part); ip != nil && ip.To4() != nil {
				part += "/32"
			} else {
				part += "/128"
			}
		}
		_, n, err := net.ParseCIDR(part)
		if err != nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES: %q bukan IP/CIDR yang valid", part)
		}
		out = append(out, n)
	}
	return out, nil
}

func (s *Server) trusted(ip net.IP) bool {
	for _, n := range s.TrustedProxies {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// clientIP mengembalikan IP asli klien. X-Forwarded-For hanya dipercaya bila
// koneksi datang dari proxy tepercaya; daftar dibaca dari kanan dan IP pertama
// yang bukan proxy tepercaya dianggap IP klien, sehingga nilai palsu yang
// disisipkan klien di sebelah kiri diabaikan.
func (s *Server) clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	remote := net.ParseIP(host)
	if remote == nil || !s.trusted(remote) {
		return host
	}
	hops := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	for i := len(hops) - 1; i >= 0; i-- {
		ip := net.ParseIP(strings.TrimSpace(hops[i]))
		if ip == nil {
			break
		}
		if !s.trusted(ip) {
			return ip.String()
		}
		host = ip.String()
	}
	return host
}
