package main

import (
	"fmt"
	"net/http"
)

func headersHandler(w http.ResponseWriter, r *http.Request) {
	customToken := r.Header.Get("X-Custom-Token")
	if customToken == "" {
		http.Error(w, "X-Custom-Token header is missing", http.StatusBadRequest)
		return
	}
	contentType := r.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "Content-Type not provided"
	}
	fmt.Fprintf(w, "Token received: %s\n", customToken)
	fmt.Fprintf(w, "Content-Type: %s\n", contentType)
}
