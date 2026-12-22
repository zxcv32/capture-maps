package service

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPrintHandlerRejectsBadRequests(t *testing.T) {
	tests := []struct {
		name, method, body string
		want               int
	}{
		{"malformed JSON", http.MethodPost, "{", http.StatusBadRequest},
		{"radius over the cap", http.MethodPost, `{"radius":6,"mapTypeId":"hybrid"}`, http.StatusBadRequest},
		{"GET", http.MethodGet, "", http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			PrintHandler("test-key")(rec, httptest.NewRequest(tt.method, "/print", strings.NewReader(tt.body)))
			if rec.Code != tt.want {
				t.Fatalf("got %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestPrintHandlerBusy(t *testing.T) {
	for i := 0; i < maxConcurrentCaptures; i++ {
		captureSlots <- struct{}{}
	}
	defer func() {
		for i := 0; i < maxConcurrentCaptures; i++ {
			<-captureSlots
		}
	}()
	rec := httptest.NewRecorder()
	body := strings.NewReader(`{"zoom":1,"radius":1,"mapTypeId":"hybrid"}`)
	PrintHandler("test-key")(rec, httptest.NewRequest(http.MethodPost, "/print", body))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d, want 503", rec.Code)
	}
}

func TestEffectiveRowRadius(t *testing.T) {
	tests := []struct {
		name                       string
		centreTileY, scale, radius int
		want                       int
	}{
		{"plenty of room keeps radius unchanged", 500, 1024, 5, 5},
		{"near top edge clamps to available rows", 1, 1024, 5, 2},
		{"near bottom edge clamps to available rows", 1022, 1024, 5, 2},
		{"single-tile world always returns at least 1", 0, 1, 5, 1},
		{"centre tile exactly on the edge still returns 1", 0, 1024, 5, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := effectiveRowRadius(tt.centreTileY, tt.scale, tt.radius)
			if got != tt.want {
				t.Fatalf("effectiveRowRadius(%d, %d, %d) = %d, want %d",
					tt.centreTileY, tt.scale, tt.radius, got, tt.want)
			}
			if got < 1 {
				t.Fatalf("effectiveRowRadius returned %d, must be >= 1", got)
			}
		})
	}
}
