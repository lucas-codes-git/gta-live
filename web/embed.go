package web

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
)

//go:embed dist
var assets embed.FS

func Handler() (http.Handler, error) {
	files, err := fs.Sub(assets, "dist")
	if err != nil {
		return nil, fmt.Errorf("opening frontend assets: %w", err)
	}
	fileServer := http.FileServer(http.FS(files))
	app := http.StripPrefix("/gta-live", fileServer)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/gta-live" || r.URL.Path == "/gta-live/" {
			app.ServeHTTP(w, r)
			return
		}
		fileServer.ServeHTTP(w, r)
	}), nil
}
