package main

import (
	"fmt"
	"net/http"
)

func methodInspector(w http.ResponseWriter, r *http.Request) {
	msg := fmt.Sprintf("You made a %s request.", r.Method)
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(msg))
}
