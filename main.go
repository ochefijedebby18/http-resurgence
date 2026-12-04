package main

import (
	"log"
	"net/http"
)

func main() {
	log.Println("HTTP Resurgence server is running on :8080")

	mux := http.NewServeMux()

	mux.HandleFunc("/method-inspector", methodInspector)
	mux.HandleFunc("/echo", echoHandler)
	mux.HandleFunc("/headers", headersHandler)
	mux.HandleFunc("/form", formHandler)
	mux.HandleFunc("/status", statusHandler)
	mux.HandleFunc("/render", renderHandler)

	registerAPIRoutes(mux)

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal("Server failed: ", err)
	}
}
