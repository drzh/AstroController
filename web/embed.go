package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed *.html *.css *.js *.svg
var Files embed.FS

//go:embed inspect
var Inspect embed.FS

//go:embed jog
var Jog embed.FS

//go:embed stopcheck
var StopCheck embed.FS

// Render the build number before JavaScript or the local session starts.
// The version comes from the same compile-time constant as the API.
func Handler(files fs.FS, version string) (http.Handler, error) {
	home, err := fs.ReadFile(files, "index.html")
	if err != nil {
		return nil, err
	}
	page := strings.ReplaceAll(string(home), "{{version}}", version)
	assets := http.FileServerFS(files)
	shared := http.FileServerFS(Files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(page))
			return
		}
		if r.URL.Path == "/icon.svg" || r.URL.Path == "/screen.js" || r.URL.Path == "/screen.css" {
			shared.ServeHTTP(w, r)
			return
		}
		assets.ServeHTTP(w, r)
	}), nil
}
