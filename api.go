package main

import (
	"fmt"
	"net/http"
)

func mai() {
	apiMux := http.NewServeMux()

	apiMux.HandleFunc("/v1/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("pong"))
	})

	apiMux.HandleFunc("/v1/greet", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name == "" {
			fmt.Fprint(w, "Greetings, Stranger!")
		} else {
			fmt.Fprintf(w, "Greetings, %s!", name)
		}
	})

	mainMux := http.NewServeMux()
	mainMux.Handle("/api/", http.StripPrefix("/api", apiMux))

	_ = http.ListenAndServe(":8080", mainMux)
}
