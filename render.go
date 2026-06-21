package main

import (
	"html/template"
	"net/http"
)

const tmplStr = `<!DOCTYPE html>
<html>
<head><title>{{.Title}}</title></head>
<body>
  <h1>{{.Title}}</h1>
  <p>{{if eq .Style "bold"}}<strong>{{.Body}}</strong>{{else}}{{.Body}}{{end}}</p>
</body>
</html>`

type PageData struct {
	Title string
	Body  string
	Style string
}

func renderHandler(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Query().Get("title")
	body := r.URL.Query().Get("body")
	style := r.URL.Query().Get("style")

	if title == "" || body == "" {
		http.Error(w, "title and body are required", http.StatusBadRequest)
		return
	}

	tmpl, err := template.New("page").Parse(tmplStr)
	if err != nil {
		http.Error(w, "template parsing failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")

	err = tmpl.Execute(w, PageData{
		Title: title,
		Body:  body,
		Style: style,
	})

	if err != nil {
		http.Error(w, "template execution failed", http.StatusInternalServerError)
		return
	}
}
