package file

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDownloadImage_ErrorDoesNotLeakURL(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	address := server.URL
	server.Close() // nothing is listening any more, so the request fails

	_, err := DownloadImage(address + "/?key=SECRET")
	if err == nil {
		t.Fatal("want an error from a closed server")
	}
	if strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("error leaks the request URL: %v", err)
	}
}

func TestDownloadImage_TruncatedBodyLeavesNoFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		w.Write([]byte("short"))
	}))
	defer server.Close()
	dir := t.TempDir()
	t.Chdir(dir)

	if _, err := DownloadImage(server.URL); err == nil {
		t.Fatal("want an error for a truncated body")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("partial file left behind: %v", entries)
	}
}
