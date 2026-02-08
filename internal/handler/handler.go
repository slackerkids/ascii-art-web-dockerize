package handler

import (
	"html/template"
	"net/http"

	"01.tomorrow-school.ai/git/bsagidan/ascii-art-web-stylize.git/web/static"
	"01.tomorrow-school.ai/git/bsagidan/ascii-art-web-stylize.git/web/templates"
)

const (
	baseTemplate  = "base.html"
	errorTemplate = "error.html"
)

var (
	basePageTemplate  = template.Must(template.ParseFS(templates.TemplatesFS, baseTemplate))
	errorPageTemplate = template.Must(template.ParseFS(templates.TemplatesFS, errorTemplate))
)

type Page struct {
	Data any
}

func New() *http.ServeMux {
	mux := http.NewServeMux()

	staticFS := http.FileServer(http.FS(static.StaticFS))
	mux.Handle("/static/", http.StripPrefix("/static/", staticFS))
	mux.HandleFunc("GET /{$}", HomeHandler)
	mux.HandleFunc("POST /ascii-art", AsciiHandler)

	return mux
}
