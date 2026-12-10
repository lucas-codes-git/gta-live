package web

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
)

//go:embed dist
var assets embed.FS

// Handler serves the frontend produced by npm run build.
func Handler() (http.Handler, error) {
	files, err := fs.Sub(assets, "dist")
	if err != nil {
		return nil, fmt.Errorf("opening frontend assets: %w", err)
	}
	return http.FileServer(http.FS(files)), nil
}
