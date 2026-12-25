package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestListenAddrPortWinsOverListenAddr(t *testing.T) {
	t.Setenv("PORT", "3000")
	t.Setenv("LISTEN_ADDR", "127.0.0.1:9000")

	addr, err := listenAddr()

	if err != nil {
		t.Fatalf("listenAddr() error = %v", err)
	}
	if addr != ":3000" {
		t.Errorf("listenAddr() = %q, want %q", addr, ":3000")
	}
}

func TestListenAddrWithoutPortUsesListenAddr(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("LISTEN_ADDR", "127.0.0.1:9000")

	addr, err := listenAddr()

	if err != nil {
		t.Fatalf("listenAddr() error = %v", err)
	}
	if addr != "127.0.0.1:9000" {
		t.Errorf("listenAddr() = %q, want %q", addr, "127.0.0.1:9000")
	}
}

func TestListenAddrDefaultIsLocal8080(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("LISTEN_ADDR", "")

	addr, err := listenAddr()

	if err != nil {
		t.Fatalf("listenAddr() error = %v", err)
	}
	if addr != "127.0.0.1:8080" {
		t.Errorf("listenAddr() = %q, want %q", addr, "127.0.0.1:8080")
	}
}

func TestListenAddrRejectsInvalidPort(t *testing.T) {
	for _, port := range []string{"abc", "0", "65536", "-1", "80 ", "8080:1"} {
		t.Setenv("PORT", port)

		_, err := listenAddr()

		if err == nil {
			t.Errorf("PORT=%q: listenAddr() error = nil, want error", port)
		}
	}
}

func TestNewHandlerWithoutStaticDirIsAPIOnly(t *testing.T) {
	handler, err := newHandler("")
	if err != nil {
		t.Fatalf("newHandler() error = %v", err)
	}

	for url, want := range map[string]int{"/": http.StatusNotFound, "/api/health": http.StatusOK} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, url, nil))
		if recorder.Code != want {
			t.Errorf("GET %s: status %d, want %d", url, recorder.Code, want)
		}
	}
}

func TestNewHandlerServesStaticDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>Главная</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	handler, err := newHandler(dir)
	if err != nil {
		t.Fatalf("newHandler() error = %v", err)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	if recorder.Code != http.StatusOK || recorder.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("unexpected response: %d %v", recorder.Code, recorder.Header())
	}
	if body := recorder.Body.String(); body != "<h1>Главная</h1>" {
		t.Errorf("body = %q, want index.html content", body)
	}
}

func TestNewHandlerFailsOnMissingStaticDir(t *testing.T) {
	if _, err := newHandler(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("newHandler(missing dir) error = nil, want error")
	}
}
