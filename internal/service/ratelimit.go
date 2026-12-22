package service

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// A single /print request can fan out to dozens of outbound, billable Google
// Maps API calls, so each client IP gets its own token bucket: a small burst
// for normal use, then throttled to one request every rateLimitInterval.
const (
	rateLimitInterval = 5 * time.Second
	rateLimitBurst    = 3
)

var (
	limiterMu sync.Mutex
	limiters  = make(map[string]*rate.Limiter)
)

// ponytail: limiters never evicts entries, so it grows one key per unique
// client IP for the life of the process. Fine at hobby-project traffic; add
// a TTL sweep (e.g. delete entries idle >10m) if this sees real abuse volume.
func limiterFor(ip string) *rate.Limiter {
	limiterMu.Lock()
	defer limiterMu.Unlock()
	l, ok := limiters[ip]
	if !ok {
		l = rate.NewLimiter(rate.Every(rateLimitInterval), rateLimitBurst)
		limiters[ip] = l
	}
	return l
}

// ParseTrustedProxies parses a comma-separated list of CIDR ranges.
func ParseTrustedProxies(list string) ([]netip.Prefix, error) {
	var prefixes []netip.Prefix
	for _, entry := range strings.Split(list, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(entry)
		if err != nil {
			return nil, err
		}
		prefixes = append(prefixes, prefix)
	}
	return prefixes, nil
}

// clientIP returns the address to rate limit. X-Forwarded-For is only honoured
// when the direct peer is a trusted proxy, and only its last entry is used:
// that's the one the proxy appended, everything before it is client-supplied.
func clientIP(r *http.Request, trustedProxies []netip.Prefix) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	for _, prefix := range trustedProxies {
		if !prefix.Contains(peer.Unmap()) {
			continue
		}
		values := r.Header.Values("X-Forwarded-For")
		if len(values) == 0 {
			break
		}
		entries := strings.Split(values[len(values)-1], ",")
		client, err := netip.ParseAddr(strings.TrimSpace(entries[len(entries)-1]))
		if err != nil {
			break
		}
		return client.Unmap().String()
	}
	return host
}

// RateLimit throttles each client IP independently so a single caller can't
// run up the owner's Google Maps bill by hammering the handler it wraps.
// Preflight OPTIONS requests are let through unthrottled since they carry no
// print work and the handler already short-circuits them.
func RateLimit(trustedProxies []netip.Prefix, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			next(w, r)
			return
		}
		if !limiterFor(clientIP(r, trustedProxies)).Allow() {
			http.Error(w, "rate limit exceeded, try again shortly", http.StatusTooManyRequests)
			return
		}
		next(w, r)
	}
}
