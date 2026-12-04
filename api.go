package main

import (
	"fmt"
	"net/http"
)

func registerAPIRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/ping", pingAPIHandler)
	mux.HandleFunc("/api/v1/greet", greetAPIHandler)
}

func pingAPIHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprint(w, "pong")
}

func greetAPIHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := r.URL.Query().Get("name")

	w.Header().Set("Content-Type", "text/plain")

	if name == "" {
		fmt.Fprint(w, "Greetings, Stranger!")
		return
	}

	fmt.Fprintf(w, "Greetings, %s!", name)
}
