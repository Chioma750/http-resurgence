package main

import (
	"fmt"
	"net/http"
)

func Header(w http.ResponseWriter, r *http.Request) {
	Read := r.Header.Get("X-Custom-Token")
	if Read == "" {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "X-Custom-Token header is missing")
	}
	fmt.Fprintf(w, "Token received: abc123")

	Reading := r.Header.Get(" Content-Type")
	if Reading == "" {
		fmt.Fprintf(w, "Content-Type not provided")
	}
}
