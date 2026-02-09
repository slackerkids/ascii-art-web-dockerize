package handler

import (
	"fmt"
	"log"
	"net/http"
)

type ErrorPage struct {
	ErrorCode    int
	ErrorMessage string
}

func ErrorHandler(w http.ResponseWriter, r *http.Request, code int, msg ...string) {
	errMsg := errorMessage(code, msg, r.Method)

	w.WriteHeader(code)
	err := errorPageTemplate.Execute(w, ErrorPage{
		ErrorCode:    code,
		ErrorMessage: errMsg,
	})

	if err != nil {
		log.Println(err)
	}
}

func errorMessage(code int, msg []string, reqMethod string) string {
	var customMsg string
	if len(msg) > 0 {
		customMsg = msg[0]
	}

	var errorMessage string

	switch code {
	case http.StatusNotFound:
		if customMsg != "" {
			errorMessage = fmt.Sprintf("Not found: %v", customMsg)
		} else {
			errorMessage = "Not found"
		}
	case http.StatusMethodNotAllowed:
		errorMessage = fmt.Sprintf("Method %s is not allowed", reqMethod)
	case http.StatusBadRequest:
		errorMessage = fmt.Sprintf("Bad request: %v", customMsg)
	case http.StatusInternalServerError:
		errorMessage = "Internal server error"
	}

	return errorMessage
}
