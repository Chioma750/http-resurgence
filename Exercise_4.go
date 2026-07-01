package main

import (
	"fmt"
	"net/http"
) 

func Parse(w http.ResponseWriter, r *http.Request) {
	//fmt.Fprintf(w, "Welcome to Go Web Server!")

	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
	}

	switch r.Method {
	case "POST":
		Read := r.Header.Get("Content-Type")
		if Read != "application/x-www-form-urlencoded" {
			w.WriteHeader(http.StatusUnsupportedMediaType)
			fmt.Fprintf(w, "Media is not supported")
		}
		r.ParseForm()

		username := r.FormValue("username")
		language := r.FormValue("language")

		if username == "" {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "username is required")
		}
		if language == "" {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "language is required")
		}
		fmt.Fprintf(w, "Hello %v, you are coding in %v!", username, language)
	}
}
