/*
Пакет static раздаёт собранный фронтенд (результат `vite build`) из каталога
и передаёт запросы к /api/… настоящему API календаря. Он подключается только
в production-образе, где задан STATIC_DIR; dev-стек раздаёт фронтенд Vite.
*/
package static

import (
	"fmt"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// pages — адреса страниц без расширения и соответствующие им файлы сборки.
var pages = map[string]string{
	"/":         "index.html",
	"/meetings": "meetings.html",
	"/owner":    "owner.html",
	"/booking":  "booking.html",
}

/*
contentTypes закрепляют типы файлов сборки, чтобы системный mime.types
хоста или образа на них не влиял.
*/
var contentTypes = map[string]string{
	".html":  "text/html",
	".css":   "text/css",
	".js":    "text/javascript",
	".mjs":   "text/javascript",
	".json":  "application/json",
	".svg":   "image/svg+xml",
	".png":   "image/png",
	".ico":   "image/x-icon",
	".woff":  "font/woff",
	".woff2": "font/woff2",
}

type site struct {
	dir string
	api http.Handler
}

/*
New возвращает обработчик, который отдаёт собранный фронтенд из dir, а запросы
с путём /api/… передаёт api: маршруты API имеют приоритет над файлами каталога.
Ошибка — если dir не существует или это не каталог.
*/
func New(dir string, api http.Handler) (http.Handler, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("каталог статики %s: %w", dir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("каталог статики %s — не каталог", dir)
	}
	for extension, contentType := range contentTypes {
		if err := mime.AddExtensionType(extension, contentType); err != nil {
			return nil, err
		}
	}
	return &site{dir: dir, api: api}, nil
}

func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		s.api.ServeHTTP(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if file, ok := pages[r.URL.Path]; ok {
		w.Header().Set("Cache-Control", "no-cache")
		s.serveFile(w, r, file)
		return
	}
	/*
		path.Clean убирает «..», поэтому выйти за пределы /assets/ нельзя.
		Имена файлов содержат хеш содержимого — их можно кэшировать навсегда.
	*/
	if asset := path.Clean("/" + r.URL.Path); strings.HasPrefix(asset, "/assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		s.serveFile(w, r, strings.TrimPrefix(asset, "/"))
		return
	}
	http.NotFound(w, r)
}

// serveFile отдаёт файл сборки; каталоги и отсутствующие файлы — 404 без листинга.
func (s *site) serveFile(w http.ResponseWriter, r *http.Request, name string) {
	file, err := os.Open(filepath.Join(s.dir, filepath.FromSlash(name)))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	http.ServeContent(w, r, name, info.ModTime(), file)
}
