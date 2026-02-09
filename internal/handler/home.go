package handler

import (
	"fmt"
	"log"
	"net/http"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		errMsg := fmt.Sprintf("the resource at %v that you are trying to access is not found", r.URL.Path)
		ErrorHandler(w, r, http.StatusNotFound, errMsg)
		return
	}

	if r.Method != http.MethodGet {
		ErrorHandler(w, r, http.StatusMethodNotAllowed)
		return
	}

	err := indexPageTemplate.Execute(w, nil)
	if err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
		log.Printf("template error: %v", err)
		return
	}
}
