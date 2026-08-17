package web

import (
	"embed"
	"io/fs"
)

//go:embed all:build
var buildFS embed.FS

func Files() fs.FS {
	files, err := fs.Sub(buildFS, "build")
	if err != nil {
		panic(err)
	}
	return files
}
