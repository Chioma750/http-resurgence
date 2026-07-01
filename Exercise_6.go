package main

import (
	"fmt"
	"net/http"
)

func pingHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "pong")
}
func greetHandler(w http.ResponseWriter, r *http.Request) {
	Read := r.URL.Query().Get("name")
	if Read == "" {
		fmt.Fprintf(w, "Greetings, Stranger!")
	}
	fmt.Fprintf(w, "Greetings, %v!", Read)
}

