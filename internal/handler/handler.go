package handler

import (
	"html/template"
	"net/http"
)

type Page struct {
	Data any
}

var tmpl = template.Must(template.ParseFiles("templates/base.html"))

func New() *http.ServeMux {
	mux := http.NewServeMux()
	
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("GET /{$}", HomeHandler)
	mux.HandleFunc("POST /ascii-art", AsciiHandler)

	return mux
}
