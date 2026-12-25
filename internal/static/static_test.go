package static_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/eddardlax6/ai-for-developers-project-387/internal/calendar"
	"github.com/eddardlax6/ai-for-developers-project-387/internal/static"
)

/*
writeSite создаёт каталог сборки с файлами вида "index.html" → содержимое;
имя с завершающим слэшем создаёт пустой каталог.
*/
func writeSite(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if strings.HasSuffix(name, "/") {
			if err := os.MkdirAll(path, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// newSite собирает обработчик из реального каталога и настоящего API календаря с пустым каталогом типов.
func newSite(t *testing.T, files map[string]string) http.Handler {
	t.Helper()
	api := calendar.NewHandler(calendar.NewStore(), func() time.Time {
		return time.Date(2026, time.January, 15, 9, 30, 0, 0, time.FixedZone("MSK", 3*60*60))
	})
	handler, err := static.New(writeSite(t, files), api)
	if err != nil {
		t.Fatalf("static.New() error = %v", err)
	}
	return handler
}

func request(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(method, path, strings.NewReader(body)))
	return recorder
}

func TestRootServesIndexPage(t *testing.T) {
	site := newSite(t, map[string]string{"index.html": "<h1>Календарь звонков</h1>"})

	response := request(t, site, http.MethodGet, "/", "")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q, want %q", contentType, "text/html; charset=utf-8")
	}
	if body := response.Body.String(); !strings.Contains(body, "<h1>Календарь звонков</h1>") {
		t.Errorf("body = %q, want index.html content", body)
	}
}

func TestHeadRootHasNoBody(t *testing.T) {
	site := newSite(t, map[string]string{"index.html": "<h1>Календарь звонков</h1>"})

	response := request(t, site, http.MethodHead, "/", "")

	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("unexpected response: %d %v", response.Code, response.Header())
	}
	if response.Body.Len() != 0 {
		t.Errorf("HEAD body = %q, want empty", response.Body.String())
	}
}

func TestPagesWithoutExtension(t *testing.T) {
	site := newSite(t, map[string]string{
		"index.html":    "<h1>Главная</h1>",
		"meetings.html": "<h1>Виды встреч</h1>",
		"owner.html":    "<h1>Страница владельца</h1>",
		"booking.html":  "<h1>Выбор времени</h1>",
	})
	pages := map[string]string{
		"/meetings":                   "Виды встреч",
		"/owner":                      "Страница владельца",
		"/booking?type=consultation":  "Выбор времени",
		"/booking?type=consultation&": "Выбор времени",
	}
	for url, want := range pages {
		response := request(t, site, http.MethodGet, url, "")
		if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "text/html; charset=utf-8" {
			t.Errorf("GET %s: status %d, headers %v", url, response.Code, response.Header())
			continue
		}
		if body := response.Body.String(); !strings.Contains(body, want) {
			t.Errorf("GET %s: body = %q, want %q", url, body, want)
		}
	}
}

func TestAssetsAreServedWithContentTypes(t *testing.T) {
	site := newSite(t, map[string]string{
		"assets/index-B1C2.js":      "console.log('приложение')",
		"assets/site-D3E4.css":      "body { color: green; }",
		"assets/logo-F5A6.svg":      "<svg xmlns='http://www.w3.org/2000/svg'/>",
		"assets/chunk/deep-G7H8.js": "export const deep = 1;",
	})
	assets := map[string]string{
		"/assets/index-B1C2.js":      "text/javascript; charset=utf-8",
		"/assets/site-D3E4.css":      "text/css; charset=utf-8",
		"/assets/logo-F5A6.svg":      "image/svg+xml",
		"/assets/chunk/deep-G7H8.js": "text/javascript; charset=utf-8",
	}
	for url, contentType := range assets {
		response := request(t, site, http.MethodGet, url, "")
		if response.Code != http.StatusOK {
			t.Errorf("GET %s: status %d, want 200", url, response.Code)
			continue
		}
		if got := response.Header().Get("Content-Type"); got != contentType {
			t.Errorf("GET %s: Content-Type = %q, want %q", url, got, contentType)
		}
		if got := response.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
			t.Errorf("GET %s: Cache-Control = %q, want immutable caching", url, got)
		}
	}
	if body := request(t, site, http.MethodGet, "/assets/index-B1C2.js", "").Body.String(); body != "console.log('приложение')" {
		t.Errorf("asset body = %q, want file content as is", body)
	}
}

func TestUnknownPathsAreNotFound(t *testing.T) {
	site := newSite(t, map[string]string{
		"index.html":     "<h1>Главная</h1>",
		"assets/app.js":  "",
		"assets/nested/": "",
		"src/main.tsx":   "исходник не входит в образ",
	})
	for _, url := range []string{
		"/nope",
		"/meetings.html",
		"/meetings/",
		"/assets",
		"/assets/",
		"/assets/missing.js",
		"/assets/nested",
		"/assets/nested/",
		"/src/main.tsx",
		"/assets/../../src/main.tsx",
		"/assets/../index.html",
	} {
		if response := request(t, site, http.MethodGet, url, ""); response.Code != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want 404", url, response.Code)
		}
	}
}

func TestAPIHasPriorityOverStaticFiles(t *testing.T) {
	// Файл с тем же путём, что и маршрут API, не должен перекрыть ответ API.
	site := newSite(t, map[string]string{"api/health": "это файл, а не ответ API"})

	response := request(t, site, http.MethodGet, "/api/health", "")

	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected response: %d %v", response.Code, response.Header())
	}
	if body := strings.TrimSpace(response.Body.String()); body != `{"status":"ok"}` {
		t.Errorf("body = %q, want API health response", body)
	}
}

func TestAPIAcceptsPostThroughStaticHandler(t *testing.T) {
	site := newSite(t, map[string]string{"index.html": "<h1>Главная</h1>"})

	// Каталог сервера стартует пустым: тип встречи создаём через тот же обработчик.
	created := request(t, site, http.MethodPost, "/api/event-types",
		`{"id":"consultation","title":"Консультация","description":"Разберём вопрос и наметим шаги","durationMinutes":60}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("create meeting type: %d %s", created.Code, created.Body.String())
	}

	// Пятница, 16 января 2026 года, 10:00 по Москве — «Консультация» длится 60 минут.
	body := `{"meetingTypeId":"consultation","startsAt":"2026-01-16T07:00:00Z","guestName":"Анна","guestEmail":"anna@example.com"}`
	response := request(t, site, http.MethodPost, "/api/bookings", body)

	if response.Code != http.StatusCreated || response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected response: %d %s %v", response.Code, response.Body.String(), response.Header())
	}
	if text := response.Body.String(); !strings.Contains(text, `"meetingTypeTitle":"Консультация"`) {
		t.Errorf("body = %q, want booking confirmation", text)
	}
}

func TestNonGetRequestsToPagesAreNotAllowed(t *testing.T) {
	site := newSite(t, map[string]string{"index.html": "<h1>Главная</h1>", "assets/app.js": ""})

	for _, url := range []string{"/", "/meetings", "/assets/app.js"} {
		response := request(t, site, http.MethodPost, url, "")
		if response.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST %s: status %d, want 405", url, response.Code)
		}
		if allow := response.Header().Get("Allow"); allow != "GET, HEAD" {
			t.Errorf("POST %s: Allow = %q, want %q", url, allow, "GET, HEAD")
		}
	}
}

func TestNewRejectsMissingDirectory(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "index.html")
	if err := os.WriteFile(file, []byte("<h1>Главная</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, invalid := range []string{
		filepath.Join(dir, "missing"),
		file,
	} {
		if _, err := static.New(invalid, http.NewServeMux()); err == nil {
			t.Errorf("static.New(%q) error = nil, want error", invalid)
		}
	}
}
