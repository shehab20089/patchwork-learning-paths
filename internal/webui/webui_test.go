package webui_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/shehab20089/patchwork-learning-paths/internal/webui"
)

// built is a small stand-in for web/dist after "npm run build".
var built = fstest.MapFS{
	"index.html":         {Data: []byte("<!doctype html><title>Patchwork</title>")},
	"assets/app-1a2b.js": {Data: []byte("console.log('patchwork')")},
}

func TestBuilt(t *testing.T) {
	if !webui.Built(built) {
		t.Error("Built = false for a folder with index.html, want true")
	}
	if webui.Built(fstest.MapFS{}) {
		t.Error("Built = true for an empty folder, want false")
	}
	if webui.Built(fstest.MapFS{"index.html/readme.txt": {}}) {
		t.Error("Built = true when index.html is a folder, want false")
	}
}

func TestHandler(t *testing.T) {
	const page, script = "<title>Patchwork</title>", "console.log"
	tests := []struct {
		name   string
		method string
		path   string
		status int
		body   string // text the answer must hold; "" for no check
	}{
		{"the start page", "GET", "/", http.StatusOK, page},
		{"a screen of the app", "GET", "/profile", http.StatusOK, page},
		{"a screen further down", "GET", "/setup/step/2", http.StatusOK, page},
		{"a file", "GET", "/assets/app-1a2b.js", http.StatusOK, script},
		{"a file, headers only", "HEAD", "/assets/app-1a2b.js", http.StatusOK, ""},
		{"a missing file", "GET", "/assets/gone.js", http.StatusNotFound, ""},
		{"a folder is not listed", "GET", "/assets/", http.StatusOK, page},
		{"a path out of the folder", "GET", "/../go.mod", http.StatusNotFound, ""},
		{"a write", "POST", "/", http.StatusMethodNotAllowed, ""},
	}
	h := webui.Handler(built)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
			if rec.Code != tt.status {
				t.Fatalf("%s %s = %d, want %d\nbody: %s", tt.method, tt.path, rec.Code, tt.status, rec.Body)
			}
			if !strings.Contains(rec.Body.String(), tt.body) {
				t.Errorf("%s %s: the answer does not hold %q\nbody: %s", tt.method, tt.path, tt.body, rec.Body)
			}
			if tt.body == page {
				if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
					t.Errorf("Content-Type = %q, want text/html", got)
				}
				if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
					t.Errorf("Cache-Control = %q, want no-cache: the page names the files of the current build", got)
				}
			}
		})
	}
}

func TestNotBuilt(t *testing.T) {
	h := webui.NotBuilt("web/dist")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/profile", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /profile = %d, want 404", rec.Code)
	}
	for _, want := range []string{`"web/dist"`, "npm run build", "/api/health"} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("the answer does not hold %q\nbody: %s", want, rec.Body)
		}
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("DELETE", "/", nil))
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("DELETE / = %d with Allow %q, want 405 with GET, HEAD", rec.Code, rec.Header().Get("Allow"))
	}
}
