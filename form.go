package main

import (
	"fmt"
	"net/http"
)

func formHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	contentType := r.Header.Get("Content-Type")
	if contentType != "application/x-www-form-urlencoded" {
		http.Error(w, "Unsupported Media Type", http.StatusUnsupportedMediaType)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request: Unable to parse form data", http.StatusBadRequest)
		return
	}
	username := r.FormValue("username")
	language := r.FormValue("language")
	if username == "" {
		http.Error(w, "username is required", http.StatusBadRequest)
		return
	}
	if language == "" {
		http.Error(w, "language is required", http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "Hello %s, you are coding in %s!\n", username, language)
}
