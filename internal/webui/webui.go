// Package webui embute o front compilado (web/dist) no binário.
//
// O diretório existe sempre (contém .gitkeep), então o build funciona
// sem rodar o build do front antes. Sem arquivos, o handler devolve 404.
package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:dist
var distFS embed.FS

// Handler serve o front embutido, com fallback para o index (SPA).
func Handler() (http.Handler, bool) {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		return http.NotFoundHandler(), false
	}
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return http.NotFoundHandler(), false
	}
	fileServer := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Caminho desconhecido: devolve o index (SPA), exceto para /api.
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		if _, err := fs.Stat(sub, strings.TrimPrefix(r.URL.Path, "/")); err != nil && r.URL.Path != "/" {
			r = r.Clone(r.Context())
			r.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, r)
	}), true
}
