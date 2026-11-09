package webdist

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed all:dist
var distFS embed.FS

// GetFS returns the embedded http.FileSystem and fs.FS of the web distribution
func GetFS() (http.FileSystem, fs.FS, bool) {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		return nil, nil, false
	}
	// Verify index.html exists
	if _, err := sub.Open("index.html"); err != nil {
		return nil, nil, false
	}
	return http.FS(sub), sub, true
}
