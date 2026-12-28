// Package web embeds the built React frontend assets into the Go binary.
package web

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed all:dist
var distFS embed.FS

// DistFS returns the embedded frontend build directory (web/dist).
func DistFS() fs.FS {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic(fmt.Errorf("open embedded frontend dist: %w", err))
	}
	return sub
}
