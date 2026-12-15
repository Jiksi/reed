package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var distFS embed.FS

// DistFS returns the embedded production build of the shadcn/ui web app.
func DistFS() (fs.FS, error) {
	return fs.Sub(distFS, "dist")
}
