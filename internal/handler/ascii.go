package handler

import (
	"log"
	"net/http"
	"strings"

	"01.tomorrow-school.ai/git/bsagidan/ascii-art-web-stylize.git/internal/service"
)

type Page struct {
	Data any
}

func AsciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		ErrorHandler(w, r, http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		ErrorHandler(w, r, http.StatusBadRequest, "Malformed request")
		return
	}

	// Check for unexpected fields
	allowedFields := map[string]bool{
		"text":     true,
		"fontname": true,
	}

	for key := range r.Form {
		if !allowedFields[key] {
			ErrorHandler(w, r, http.StatusBadRequest, "Unexpected field: "+key)
			return
		}
	}

	text := r.Form.Get("text")
	if text == "" {
		ErrorHandler(w, r, http.StatusBadRequest, "Text is required")
		return
	}

	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	if err := service.IsASCII(text); err != nil {
		ErrorHandler(w, r, http.StatusBadRequest, err.Error())
		return
	}

	fontName := r.Form.Get("fontname")

	if fontName == "" {
		fontName = "standard"
	}

	font, err := service.GetFont(fontName)
	if err != nil {
		ErrorHandler(w, r, http.StatusInternalServerError)
		return
	}

	asciiText, err := font.AsciiString(text)
	if err != nil {
		ErrorHandler(w, r, http.StatusInternalServerError)
		return
	}

	err = indexPageTemplate.ExecuteTemplate(w, "base.html", Page{Data: asciiText})
	if err != nil {
		ErrorHandler(w, r, http.StatusInternalServerError)
		log.Printf("template error: %v", err)
		return
	}
}
