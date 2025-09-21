package static

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
)

//go:embed template/**/*
var staticFiles embed.FS

func Static() http.Handler {
	staticFS, err := fs.Sub(staticFiles, "template")

	if err != nil {
		log.Fatal(err)
	}
	return http.StripPrefix("/assets/", http.FileServer(http.FS(staticFS)))
}

//go:embed backend/**/*
var staticBackend embed.FS

func StaticBackend() http.Handler {
	staticFS, err := fs.Sub(staticBackend, "backend")

	if err != nil {
		log.Fatal(err)
	}
	return http.StripPrefix("/template/", http.FileServer(http.FS(staticFS)))
}
