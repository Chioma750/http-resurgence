package main

import (
	"fmt"
	"html/template"
	"net/http"
)

const tmplStr = `
<!DOCTYPE html>
<html>
<head><title>{{.Title}}</title></head>
<body>
  <h1>{{.Title}}</h1>
  <p>{{.Body}}</p>
</body>
</html>
`

type PageData struct {
	Title string
	Body  string
}

func Template(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	tmpl := template.Must(template.New("page").Parse(tmplStr))

	title := r.URL.Query().Get("title")
	body := r.URL.Query().Get("body")

	if title == "" || body == "" {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "title and body are required")
	}
	
	Execute := tmpl.Execute(w, PageData{Title: title, Body: body})
	if Execute != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "template execution failed")
	}
}
