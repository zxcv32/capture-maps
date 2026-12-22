package service

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestClientIP(t *testing.T) {
	trusted := []netip.Prefix{netip.MustParsePrefix("172.16.0.0/12")}
	tests := []struct {
		name, remoteAddr, forwarded string
		trusted                     []netip.Prefix
		want                        string
	}{
		{"direct client", "203.0.113.1:1234", "", trusted, "203.0.113.1"},
		{"untrusted peer cannot spoof", "203.0.113.1:1234", "198.51.100.9", trusted, "203.0.113.1"},
		{"no trusted proxies configured", "172.18.0.1:1234", "198.51.100.9", nil, "172.18.0.1"},
		{"trusted proxy", "172.18.0.1:1234", "198.51.100.9", trusted, "198.51.100.9"},
		{"spoofed entries before the proxy's are ignored", "172.18.0.1:1234", "1.1.1.1, 198.51.100.9", trusted, "198.51.100.9"},
		{"garbage falls back to peer", "172.18.0.1:1234", "nonsense", trusted, "172.18.0.1"},
		{"trusted proxy without header", "172.18.0.1:1234", "", trusted, "172.18.0.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/print", nil)
			req.RemoteAddr = tt.remoteAddr
			if tt.forwarded != "" {
				req.Header.Set("X-Forwarded-For", tt.forwarded)
			}
			if got := clientIP(req, tt.trusted); got != tt.want {
				t.Fatalf("clientIP = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseTrustedProxies(t *testing.T) {
	got, err := ParseTrustedProxies(" 127.0.0.1/32, 172.16.0.0/12 ,")
	if err != nil || len(got) != 2 {
		t.Fatalf("got %v, %v; want 2 prefixes", got, err)
	}
	if got, err := ParseTrustedProxies(""); err != nil || len(got) != 0 {
		t.Fatalf("empty list: got %v, %v", got, err)
	}
	if _, err := ParseTrustedProxies("not-a-cidr"); err == nil {
		t.Fatal("want error for invalid CIDR")
	}
}

func TestRateLimit(t *testing.T) {
	calls := 0
	handler := RateLimit(nil, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusOK)
	})

	newRequest := func() *http.Request {
		req := httptest.NewRequest(http.MethodPost, "/print", nil)
		req.RemoteAddr = "203.0.113.1:54321"
		return req
	}

	for i := 0; i < rateLimitBurst; i++ {
		rec := httptest.NewRecorder()
		handler(rec, newRequest())
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d within burst: want 200, got %d", i, rec.Code)
		}
	}

	rec := httptest.NewRecorder()
	handler(rec, newRequest())
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("request past burst: want 429, got %d", rec.Code)
	}

	if calls != rateLimitBurst {
		t.Fatalf("want handler invoked %d times, got %d", rateLimitBurst, calls)
	}

	otherIP := httptest.NewRequest(http.MethodPost, "/print", nil)
	otherIP.RemoteAddr = "203.0.113.2:54321"
	rec = httptest.NewRecorder()
	handler(rec, otherIP)
	if rec.Code != http.StatusOK {
		t.Fatalf("different IP should have its own bucket: want 200, got %d", rec.Code)
	}
}
