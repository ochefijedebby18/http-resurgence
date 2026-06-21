package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func statusHandler(w http.ResponseWriter, r *http.Request) {
	codeStr := r.URL.Query().Get("code")
	if codeStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, "code parameter is required")
		return
	}
	code, err := strconv.Atoi(codeStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, "code must be a valid integer")
		return
	}
	if code < 100 || code > 599 {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, "code must be a valid HTTP status code (100–599)")
		return
	}
	w.WriteHeader(code)
	fmt.Fprintf(w, "Responding with status %d %s", code, http.StatusText(code))
}
