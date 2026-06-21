package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("program is running")
	http.HandleFunc("/method-inspector", methodInspector)
	http.HandleFunc("/echo", echoHandler)
	http.HandleFunc("/headers", headersHandler)
	http.HandleFunc("/form", formHandler)
	http.HandleFunc("/status", statusHandler)
	http.HandleFunc("/render", renderHandler)

	http.ListenAndServe(":8080", nil)
}
